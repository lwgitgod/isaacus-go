// Package isaacus is a client for the Isaacus legal AI API. It is a translation of
// the official isaacus Python package, version 0.24.0.
package isaacus

import (
	"context"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// Version is the version of the Python package this one was translated from.
	Version = "0.24.0"

	// DefaultBaseURL is where requests go unless a base URL is set.
	DefaultBaseURL = "https://api.isaacus.com/v1"

	// DefaultMaxRetries is how many times a failed request is retried by default.
	DefaultMaxRetries = 2

	initialRetryDelay = 500 * time.Millisecond
	maxRetryDelay     = 8 * time.Second
)

// DefaultTimeout is 60 seconds for each phase of a request, and 5 to connect.
var DefaultTimeout = Timeout{Connect: 5 * time.Second, Read: time.Minute, Write: time.Minute, Pool: time.Minute}

// DefaultHTTPClient returns a new HTTP client with the settings this package uses
// unless it is given another: at most 100 connections, 20 of them idle, and up to
// 20 redirects. Proxies are taken from the environment.
func DefaultHTTPClient() *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxConnsPerHost = 100
	transport.MaxIdleConns = 20
	transport.MaxIdleConnsPerHost = 20
	transport.IdleConnTimeout = 5 * time.Second
	// The Timeout of each request sets these limits instead.
	transport.DialContext = nil
	transport.TLSHandshakeTimeout = 0
	return &http.Client{
		Transport: transport,
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) > 20 {
				return newError("Exceeded maximum allowed redirects.")
			}
			return nil
		},
	}
}

// ClientOptions configures a [Client]. Every field is optional.
type ClientOptions struct {
	// APIKey defaults to the environment variable ISAACUS_API_KEY.
	APIKey string
	// BaseURL defaults to the environment variable ISAACUS_BASE_URL, then to
	// [DefaultBaseURL].
	BaseURL string
	// Timeout defaults to [DefaultTimeout]. Null is no timeout.
	Timeout Opt[Timeout]
	// MaxRetries defaults to [DefaultMaxRetries].
	MaxRetries Opt[int]
	// DefaultHeaders are sent with every request. A value of [Omit] removes a
	// header. Headers in the environment variable ISAACUS_CUSTOM_HEADERS, one
	// "Name: value" a line, are sent too unless they are set here.
	DefaultHeaders map[string]string
	// DefaultQuery is added to the query of every request.
	DefaultQuery map[string]any
	// HTTPClient defaults to [DefaultHTTPClient].
	HTTPClient *http.Client
	// StrictResponseValidation makes a response with a missing required field, or
	// an unknown value where the API documents a fixed set, an
	// *APIResponseValidationError.
	StrictResponseValidation bool
	// Logger defaults to one that writes to standard error if the environment
	// variable ISAACUS_LOG is "info" or "debug", and to none otherwise. API keys
	// and document text are never logged.
	Logger *slog.Logger
}

// Client calls the Isaacus API. Make one with [NewClient]. It is safe for
// concurrent use as long as its fields are not changed at the same time.
type Client struct {
	// APIKey, MaxRetries and Timeout may be changed between requests.
	APIKey     string
	MaxRetries int
	Timeout    Timeout

	// Embeddings turns texts into vectors.
	Embeddings *EmbeddingsResource
	// Classifications classifies texts.
	Classifications *ClassificationsResource
	// Rerankings scores and ranks texts by their relevance to a query.
	Rerankings *RerankingsResource
	// Extractions extracts information from texts.
	Extractions *ExtractionsResource
	// Enrichments turns documents into structured legal document graphs.
	Enrichments *EnrichmentsResource

	// WithRawResponse has the same methods, returning the whole HTTP response.
	WithRawResponse *ClientWithRawResponse
	// WithStreamingResponse has the same methods, returning the HTTP response
	// before its body is read.
	WithStreamingResponse *ClientWithStreamingResponse

	baseURL    *url.URL
	headers    map[string]string
	query      map[string]any
	httpClient *http.Client
	closed     *atomic.Bool // shared by the clients that share httpClient
	strict     bool
	log        *slog.Logger
	err        error // from WithOptions, returned by every request
}

// NewClient returns a client. It fails if there is no API key or an option is
// invalid.
func NewClient(opts ClientOptions) (*Client, error) {
	c := &Client{
		APIKey:     opts.APIKey,
		MaxRetries: DefaultMaxRetries,
		Timeout:    DefaultTimeout,
		headers:    customHeadersFromEnv(),
		query:      maps.Clone(opts.DefaultQuery),
		httpClient: opts.HTTPClient,
		closed:     new(atomic.Bool),
		strict:     opts.StrictResponseValidation,
		log:        opts.Logger,
	}
	if c.APIKey == "" {
		c.APIKey = os.Getenv("ISAACUS_API_KEY")
	}
	if c.APIKey == "" {
		return nil, newError("The APIKey client option must be set either by passing APIKey to the client or by setting the ISAACUS_API_KEY environment variable")
	}

	baseURL := opts.BaseURL
	if baseURL == "" {
		baseURL = os.Getenv("ISAACUS_BASE_URL")
	}
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if err := c.SetBaseURL(baseURL); err != nil {
		return nil, err
	}

	if t, ok := opts.Timeout.Get(); ok {
		c.Timeout = t
	} else if opts.Timeout.IsNull() {
		c.Timeout = Timeout{}
	} else if opts.HTTPClient != nil && opts.HTTPClient.Timeout > 0 {
		c.Timeout = NewTimeout(opts.HTTPClient.Timeout)
	}
	if opts.MaxRetries.IsNull() {
		return nil, newError("MaxRetries cannot be null. If you want to disable retries, pass 0; if you want the default behavior, leave it out.")
	}
	if n, ok := opts.MaxRetries.Get(); ok {
		if n < 0 {
			return nil, newError("MaxRetries cannot be negative.")
		}
		c.MaxRetries = n
	}

	mergeHeaders(c.headers, opts.DefaultHeaders)
	if c.httpClient == nil {
		c.httpClient = DefaultHTTPClient()
	}
	if c.log == nil {
		c.log = loggerFromEnv()
	}
	c.addResources()
	return c, nil
}

func customHeadersFromEnv() map[string]string {
	headers := map[string]string{}
	for line := range strings.SplitSeq(os.Getenv("ISAACUS_CUSTOM_HEADERS"), "\n") {
		if name, value, ok := strings.Cut(line, ":"); ok {
			mergeHeaders(headers, map[string]string{strings.TrimSpace(name): strings.TrimSpace(value)})
		}
	}
	return headers
}

// mergeHeaders keeps names in their canonical form, as HTTP ignores their case.
func mergeHeaders(dst, src map[string]string) {
	for name, value := range src {
		dst[http.CanonicalHeaderKey(name)] = value
	}
}

func loggerFromEnv() *slog.Logger {
	var level slog.Level
	switch os.Getenv("ISAACUS_LOG") {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	default:
		return slog.New(slog.DiscardHandler)
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}

// BaseURL returns the URL that request paths are added to. It ends in a slash.
func (c *Client) BaseURL() string { return c.baseURL.String() }

// SetBaseURL changes the base URL. Do not call it while requests are being made.
func (c *Client) SetBaseURL(baseURL string) error {
	u, err := url.Parse(baseURL)
	if err != nil {
		return newError("Invalid base URL: %v", err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return newError("Invalid base URL %q: it must start with http:// or https://.", baseURL)
	}
	if !strings.HasSuffix(u.Path, "/") {
		if u.RawPath != "" {
			u.RawPath += "/"
		}
		u.Path += "/"
	}
	c.baseURL = u
	return nil
}

// CopyOptions says how a copy of a client differs from it. Fields not given keep
// the client's settings.
type CopyOptions struct {
	APIKey     string
	BaseURL    string
	Timeout    Opt[Timeout]
	MaxRetries Opt[int]
	HTTPClient *http.Client
	// DefaultHeaders are added to the client's default headers.
	DefaultHeaders map[string]string
	// SetDefaultHeaders, if not nil, replaces the client's default headers.
	SetDefaultHeaders map[string]string
	// DefaultQuery is added to the client's default query.
	DefaultQuery map[string]any
	// SetDefaultQuery, if not nil, replaces the client's default query.
	SetDefaultQuery map[string]any
}

// Copy returns a new client with the same settings except for those given. It
// shares the client's connections unless HTTPClient is given.
func (c *Client) Copy(opts CopyOptions) (*Client, error) {
	if c.err != nil {
		return nil, c.err
	}
	if opts.DefaultHeaders != nil && opts.SetDefaultHeaders != nil {
		return nil, newError("The DefaultHeaders and SetDefaultHeaders options are mutually exclusive")
	}
	if opts.DefaultQuery != nil && opts.SetDefaultQuery != nil {
		return nil, newError("The DefaultQuery and SetDefaultQuery options are mutually exclusive")
	}

	next := ClientOptions{
		APIKey:                   opts.APIKey,
		BaseURL:                  opts.BaseURL,
		Timeout:                  opts.Timeout,
		MaxRetries:               opts.MaxRetries,
		HTTPClient:               opts.HTTPClient,
		StrictResponseValidation: c.strict,
		Logger:                   c.log,
	}
	if next.APIKey == "" {
		next.APIKey = c.APIKey
	}
	if next.BaseURL == "" {
		next.BaseURL = c.BaseURL()
	}
	if next.Timeout.IsZero() {
		next.Timeout = Some(c.Timeout)
	}
	if next.MaxRetries.IsZero() {
		next.MaxRetries = Some(c.MaxRetries)
	}
	if next.HTTPClient == nil {
		next.HTTPClient = c.httpClient
	}

	next.DefaultHeaders = opts.SetDefaultHeaders
	if opts.SetDefaultHeaders == nil {
		next.DefaultHeaders = maps.Clone(c.headers)
		mergeHeaders(next.DefaultHeaders, opts.DefaultHeaders)
	}
	next.DefaultQuery = opts.SetDefaultQuery
	if opts.SetDefaultQuery == nil {
		next.DefaultQuery = map[string]any{}
		maps.Copy(next.DefaultQuery, c.query)
		maps.Copy(next.DefaultQuery, opts.DefaultQuery)
	}

	copied, err := NewClient(next)
	if err != nil {
		return nil, err
	}
	if copied.httpClient == c.httpClient {
		copied.closed = c.closed
	}
	return copied, nil
}

// WithOptions is [Client.Copy] for use in a chain:
//
//	client.WithOptions(isaacus.CopyOptions{MaxRetries: isaacus.Some(5)}).Embeddings.Create(ctx, params)
//
// If the options are invalid, the requests of the returned client return the error.
func (c *Client) WithOptions(opts CopyOptions) *Client {
	copied, err := c.Copy(opts)
	if err != nil {
		broken := *c
		broken.err = err
		broken.addResources()
		return &broken
	}
	return copied
}

// Close closes idle connections. The client, and any copy that shares its
// connections, cannot be used after.
func (c *Client) Close() {
	c.closed.Store(true)
	c.httpClient.CloseIdleConnections()
}

// IsClosed reports whether the client was closed.
func (c *Client) IsClosed() bool { return c.closed.Load() }

// Get makes a GET request to a path under the base URL, or to a full URL. It is for
// endpoints this package has no method for.
//
// The response is decoded into result, which may be a pointer to anything JSON
// decodes into, a *string or *[]byte for the body as it is, a **http.Response for
// the response itself, or nil to ignore it.
func (c *Client) Get(ctx context.Context, path string, result any, opts ...RequestOption) error {
	return c.call(ctx, http.MethodGet, path, nil, result, opts)
}

// Post makes a POST request, with a response as for [Client.Get]. The body is sent
// as JSON unless it is a []byte or an [io.Reader], which are sent as they are, or
// nil for no body.
func (c *Client) Post(ctx context.Context, path string, body, result any, opts ...RequestOption) error {
	return c.call(ctx, http.MethodPost, path, body, result, opts)
}

// Patch makes a PATCH request. See [Client.Post].
func (c *Client) Patch(ctx context.Context, path string, body, result any, opts ...RequestOption) error {
	return c.call(ctx, http.MethodPatch, path, body, result, opts)
}

// Put makes a PUT request. See [Client.Post].
func (c *Client) Put(ctx context.Context, path string, body, result any, opts ...RequestOption) error {
	return c.call(ctx, http.MethodPut, path, body, result, opts)
}

// Delete makes a DELETE request. See [Client.Post].
func (c *Client) Delete(ctx context.Context, path string, body, result any, opts ...RequestOption) error {
	return c.call(ctx, http.MethodDelete, path, body, result, opts)
}

func (c *Client) call(ctx context.Context, method, path string, body, result any, opts []RequestOption) error {
	resp, err := c.send(ctx, method, path, body, opts, modeParsed)
	if err != nil || result == nil {
		return err
	}
	_, err = resp.decodeInto(result)
	return err
}

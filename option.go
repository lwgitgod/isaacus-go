package isaacus

import (
	"maps"
	"time"
)

// RequestOption changes a single request. Options take precedence over the
// client's settings and over the method's own parameters.
type RequestOption func(*requestConfig)

type requestConfig struct {
	headers         map[string]string
	query           map[string]any
	body            map[string]any
	files           []File
	timeout         Opt[Timeout]
	maxRetries      Opt[int]
	followRedirects Opt[bool]
}

func newRequestConfig(opts []RequestOption) *requestConfig {
	cfg := &requestConfig{headers: map[string]string{}, query: map[string]any{}, body: map[string]any{}}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// WithExtraHeaders sends extra headers. A value of [Omit] removes a header.
func WithExtraHeaders(headers map[string]string) RequestOption {
	return func(c *requestConfig) { maps.Copy(c.headers, headers) }
}

// WithExtraQuery adds query parameters. A list is sent comma-separated and a map
// as name[key]=value.
func WithExtraQuery(query map[string]any) RequestOption {
	return func(c *requestConfig) { maps.Copy(c.query, query) }
}

// WithExtraBody adds properties to the JSON body, replacing any of the same name.
// A nil value is sent as null.
func WithExtraBody(body map[string]any) RequestOption {
	return func(c *requestConfig) { maps.Copy(c.body, body) }
}

// WithTimeout sets every limit of the request's [Timeout] to d, or removes the
// limits if d is 0.
func WithTimeout(d time.Duration) RequestOption { return WithTimeouts(NewTimeout(d)) }

// WithTimeouts sets the limit of each phase of the request.
func WithTimeouts(t Timeout) RequestOption {
	return func(c *requestConfig) { c.timeout = Some(t) }
}

// WithMaxRetries sets how many times the request is retried.
func WithMaxRetries(n int) RequestOption {
	return func(c *requestConfig) { c.maxRetries = Some(n) }
}

// WithFollowRedirects sets whether redirects are followed. A redirect that is not
// followed is returned as an *APIStatusError.
func WithFollowRedirects(follow bool) RequestOption {
	return func(c *requestConfig) { c.followRedirects = Some(follow) }
}

// WithFiles sends the request as multipart/form-data with the given files. The
// properties of the body become form fields.
func WithFiles(files ...File) RequestOption {
	return func(c *requestConfig) { c.files = append(c.files, files...) }
}

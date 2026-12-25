package isaacus

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"math"
	"math/rand/v2"
	"net/http"
	"net/http/httptrace"
	"net/mail"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// responseMode is the value of the X-Isaacus-Raw-Response header, as the Python
// package sends it.
type responseMode string

const (
	modeParsed responseMode = ""
	modeRaw    responseMode = "raw"
	modeStream responseMode = "stream"
)

// send makes a request, retrying it as needed. Unless the mode is modeStream, the
// body of the response has been read when it returns.
func (c *Client) send(ctx context.Context, method, path string, body any, opts []RequestOption, mode responseMode) (*BaseAPIResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	if c.IsClosed() {
		return nil, newError("Cannot send a request, as the client has been closed.")
	}
	cfg := newRequestConfig(opts)
	target, err := c.requestURL(path, cfg.query)
	if err != nil {
		return nil, err
	}
	headers := c.buildHeaders(cfg)
	if mode != modeParsed {
		headers.Set("X-Isaacus-Raw-Response", string(mode))
	}
	data, contentType, err := encodeBody(method, body, cfg, headers.Get("Content-Type"))
	if err != nil {
		return nil, err
	}
	if contentType == "" {
		headers.Del("Content-Type")
	} else {
		headers.Set("Content-Type", contentType)
	}

	limits := c.Timeout
	if t, ok := cfg.timeout.Get(); ok {
		limits = t
	}
	setUnlessCustom := func(name, value string) {
		for custom := range cfg.headers {
			if strings.EqualFold(custom, name) {
				return
			}
		}
		headers.Set(name, value)
	}
	if limits.Read > 0 {
		setUnlessCustom("X-Isaacus-Read-Timeout", strconv.FormatFloat(limits.Read.Seconds(), 'f', -1, 64))
	}

	maxRetries := c.MaxRetries
	if n, ok := cfg.maxRetries.Get(); ok {
		maxRetries = n
	}
	maxRetries = max(maxRetries, 0)

	for retries := 0; ; retries++ {
		setUnlessCustom("X-Isaacus-Retry-Count", strconv.Itoa(retries))
		c.log.Debug("Sending HTTP request", "method", method, "url", target.String())
		resp, err := c.attempt(ctx, method, target, headers.Clone(), data, limits, cfg, mode == modeStream)
		if err != nil {
			c.log.Debug("Request failed", "error", err)
			// Once the caller's context has ended, a retry could only fail too.
			if retries >= maxRetries || ctx.Err() != nil {
				return nil, err
			}
			if waitErr := c.waitToRetry(ctx, retries, maxRetries, target, nil); waitErr != nil {
				return nil, err
			}
			continue
		}
		resp.RetriesTaken = retries
		resp.strict = c.strict
		c.log.Debug("HTTP response", "method", method, "url", target.String(), "status", resp.StatusCode(), "headers", resp.Headers())

		if code := resp.StatusCode(); code >= 200 && code < 300 {
			return resp, nil
		}
		if retries < maxRetries && c.shouldRetry(resp.HTTPResponse) {
			resp.Close()
			if waitErr := c.waitToRetry(ctx, retries, maxRetries, target, resp.Headers()); waitErr != nil {
				return nil, connectionError(resp.HTTPRequest(), waitErr)
			}
			continue
		}
		raw, _ := resp.Read() // the status matters more than a body cut short
		return nil, newStatusError(resp.HTTPResponse, raw)
	}
}

func (c *Client) attempt(ctx context.Context, method string, target *url.URL, headers http.Header, data []byte, limits Timeout, cfg *requestConfig, stream bool) (*BaseAPIResponse, error) {
	reqCtx, cancel := context.WithCancelCause(ctx)
	timer := &phaseTimer{limits: limits, cancel: cancel}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(reqCtx, timer.trace()), method, target.String(), nil)
	if err != nil {
		cancel(nil)
		return nil, err
	}
	if data != nil {
		req.ContentLength = int64(len(data))
		req.GetBody = func() (io.ReadCloser, error) {
			if len(data) == 0 {
				return http.NoBody, nil
			}
			return &requestBody{bytes.NewReader(data), timer}, nil
		}
		req.Body, _ = req.GetBody()
	}
	if host := headers.Get("Host"); host != "" {
		req.Host = host
		headers.Del("Host")
	}
	if _, ok := headers["User-Agent"]; !ok {
		headers["User-Agent"] = []string{""} // stops net/http from adding its own
	}
	req.Header = headers

	httpClient := c.httpClient
	if follow, ok := cfg.followRedirects.Get(); ok {
		redirecting := *httpClient
		if !follow {
			redirecting.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		}
		httpClient = &redirecting
	}

	start := time.Now()
	// Covers a custom transport that does not report its progress.
	timer.enter(phaseRead)
	resp, err := httpClient.Do(req)
	timer.enter(phaseIdle)
	if err != nil {
		err = requestError(reqCtx, req, err)
		cancel(nil)
		return nil, err
	}
	body := &responseBody{ReadCloser: resp.Body, ctx: reqCtx, cancel: cancel, timer: timer, req: resp.Request, start: start}
	resp.Body = body
	out := &BaseAPIResponse{HTTPResponse: resp, body: body}
	if !stream {
		if _, err := out.Read(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// requestError turns a transport error into an *APITimeoutError or an
// *APIConnectionError.
func requestError(ctx context.Context, req *http.Request, err error) error {
	if cause := context.Cause(ctx); cause != nil && !errors.Is(err, cause) {
		err = cause
	}
	return connectionError(req, err)
}

func connectionError(req *http.Request, err error) error {
	base := &APIConnectionError{APIError: newAPIError("Connection error.", req, nil), Cause: err}
	var timeout interface{ Timeout() bool }
	if errors.Is(err, errPhaseTimeout) || errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeout) && timeout.Timeout()) {
		base.Message = "Request timed out."
		return &APITimeoutError{base}
	}
	return base
}

func (c *Client) requestURL(path string, query map[string]any) (*url.URL, error) {
	target, err := url.Parse(path)
	if err != nil {
		return nil, newError("Invalid request path: %v", err)
	}
	if target.Scheme == "" && target.Host == "" {
		joined := *c.baseURL
		escaped := joined.EscapedPath() + strings.TrimLeft(target.EscapedPath(), "/")
		if joined.Path, err = url.PathUnescape(escaped); err != nil {
			return nil, newError("Invalid request path: %v", err)
		}
		joined.RawPath = escaped
		joined.RawQuery = target.RawQuery
		target = &joined
	}
	params := maps.Clone(c.query)
	if params == nil {
		params = map[string]any{}
	}
	maps.Copy(params, query)
	if len(params) > 0 {
		if target.RawQuery, err = mergeQuery(target.RawQuery, params); err != nil {
			return nil, err
		}
	}
	return target, nil
}

func (c *Client) buildHeaders(cfg *requestConfig) http.Header {
	headers := http.Header{}
	for _, layer := range []map[string]string{
		{
			"Accept":                    "application/json",
			"Content-Type":              "application/json",
			"User-Agent":                "Isaacus/Go " + Version,
			"X-Isaacus-Lang":            "go",
			"X-Isaacus-Package-Version": Version,
			"X-Isaacus-OS":              platformOS(runtime.GOOS),
			"X-Isaacus-Arch":            platformArch(runtime.GOARCH),
			"X-Isaacus-Runtime":         "go",
			"X-Isaacus-Runtime-Version": runtime.Version(),
			"X-Isaacus-Async":           "false",
			"Authorization":             "Bearer " + c.APIKey,
		},
		c.headers,
		cfg.headers,
	} {
		for name, value := range layer {
			if value == Omit {
				headers.Del(name)
			} else {
				headers.Set(name, value)
			}
		}
	}
	return headers
}

func platformOS(goos string) string {
	switch goos {
	case "darwin":
		return "MacOS"
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	case "freebsd":
		return "FreeBSD"
	case "openbsd":
		return "OpenBSD"
	case "ios":
		return "iOS"
	case "android":
		return "Android"
	}
	return "Other:" + goos
}

func platformArch(goarch string) string {
	switch goarch {
	case "amd64":
		return "x64"
	case "386":
		return "x32"
	case "arm", "arm64":
		return goarch
	}
	return "other:" + goarch
}

func (c *Client) shouldRetry(resp *http.Response) bool {
	// The API's own word on it comes first.
	switch resp.Header.Get("X-Should-Retry") {
	case "true":
		return true
	case "false":
		return false
	}
	switch code := resp.StatusCode; code {
	case http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests:
		return true
	default:
		return code >= 500
	}
}

func (c *Client) waitToRetry(ctx context.Context, retries, maxRetries int, target *url.URL, headers http.Header) error {
	delay := retryDelay(retries, headers, time.Now())
	c.log.Info("Retrying request", "url", target.String(), "delay", delay, "retries_left", maxRetries-retries)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// retryDelay is how long the API asked to wait, if that is at most a minute, or
// else a delay that doubles with each retry.
func retryDelay(retries int, headers http.Header, now time.Time) time.Duration {
	if seconds, ok := retryAfter(headers, now); ok && seconds > 0 && seconds <= 60 {
		return time.Duration(seconds * float64(time.Second))
	}
	delay := min(initialRetryDelay.Seconds()*math.Pow(2, float64(min(retries, 1000))), maxRetryDelay.Seconds())
	return time.Duration(delay * (1 - 0.25*rand.Float64()) * float64(time.Second))
}

func retryAfter(headers http.Header, now time.Time) (seconds float64, ok bool) {
	if ms, err := strconv.ParseFloat(strings.TrimSpace(headers.Get("Retry-After-Ms")), 64); err == nil {
		return ms / 1000, true
	}
	value := strings.TrimSpace(headers.Get("Retry-After"))
	if s, err := strconv.ParseFloat(value, 64); err == nil {
		return s, true
	}
	if at, err := http.ParseTime(value); err == nil {
		return at.Sub(now).Seconds(), true
	}
	if at, err := mail.ParseDate(value); err == nil {
		return at.Sub(now).Seconds(), true
	}
	return 0, false
}

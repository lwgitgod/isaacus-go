package isaacus

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// ErrStreamConsumed is returned when a streaming response is read a second time.
var ErrStreamConsumed = errors.New("attempted to read or stream some content, but the content has already been streamed; this could be due to attempting to stream the response content more than once")

// responseBody applies the read limit to each read, and frees the request's
// resources at the end.
type responseBody struct {
	io.ReadCloser
	ctx     context.Context
	cancel  context.CancelCauseFunc
	timer   *phaseTimer
	req     *http.Request
	start   time.Time
	elapsed atomic.Int64
	closed  atomic.Bool
	end     error // what ended the body, returned again by any later read
}

func (b *responseBody) Read(p []byte) (int, error) {
	if b.end != nil {
		return 0, b.end
	}
	b.timer.enter(phaseRead)
	n, err := b.ReadCloser.Read(p)
	b.timer.enter(phaseIdle)
	if err != nil {
		if err != io.EOF {
			err = requestError(b.ctx, b.req, err)
		}
		b.end = err
		b.Close()
	}
	return n, err
}

func (b *responseBody) Close() error {
	if b.closed.Swap(true) {
		return nil
	}
	b.elapsed.Store(int64(time.Since(b.start)))
	err := b.ReadCloser.Close()
	b.cancel(nil)
	return err
}

// BaseAPIResponse is an HTTP response from the API.
type BaseAPIResponse struct {
	// HTTPResponse is the underlying response.
	HTTPResponse *http.Response
	// RetriesTaken is how many times the request was retried.
	RetriesTaken int

	body     *responseBody
	data     []byte
	read     bool
	streamed bool
	strict   bool
}

// Headers returns the response headers.
func (r *BaseAPIResponse) Headers() http.Header { return r.HTTPResponse.Header }

// StatusCode returns the HTTP status code.
func (r *BaseAPIResponse) StatusCode() int { return r.HTTPResponse.StatusCode }

// HTTPRequest returns the request this is the response to. After a redirect that
// is the last request made.
func (r *BaseAPIResponse) HTTPRequest() *http.Request { return r.HTTPResponse.Request }

// URL returns the URL the request was made to.
func (r *BaseAPIResponse) URL() *url.URL { return r.HTTPRequest().URL }

// Method returns the HTTP method of the request.
func (r *BaseAPIResponse) Method() string { return r.HTTPRequest().Method }

// HTTPVersion returns the protocol of the response, such as "HTTP/1.1".
func (r *BaseAPIResponse) HTTPVersion() string { return r.HTTPResponse.Proto }

// Elapsed returns the time from sending the request to closing the response, or to
// now if it is still open.
func (r *BaseAPIResponse) Elapsed() time.Duration {
	if r.IsClosed() {
		return time.Duration(r.body.elapsed.Load())
	}
	return time.Since(r.body.start)
}

// IsClosed reports whether the body was read to its end or closed.
func (r *BaseAPIResponse) IsClosed() bool { return r.body.closed.Load() }

// Close frees the connection. A streaming response must be closed; closing one
// twice is harmless.
func (r *BaseAPIResponse) Close() error { return r.body.Close() }

func (r *BaseAPIResponse) String() string {
	return fmt.Sprintf("<APIResponse [%s]>", r.HTTPResponse.Status)
}

// Read returns the whole body. It may be called again.
func (r *BaseAPIResponse) Read() ([]byte, error) {
	if r.read {
		return r.data, nil
	}
	if r.streamed || r.IsClosed() {
		return nil, ErrStreamConsumed
	}
	r.streamed = true
	data, err := io.ReadAll(r.body)
	r.body.Close()
	r.HTTPResponse.Body = io.NopCloser(bytes.NewReader(data))
	if err != nil {
		return data, err
	}
	r.data, r.read = data, true
	return data, nil
}

// Text returns the whole body as a string.
func (r *BaseAPIResponse) Text() (string, error) {
	data, err := r.Read()
	return string(data), err
}

// JSON returns the whole body decoded into maps, slices and plain values.
func (r *BaseAPIResponse) JSON() (any, error) {
	data, err := r.Read()
	if err != nil {
		return nil, err
	}
	var out any
	return out, json.Unmarshal(data, &out)
}

// WriteToFile writes the body to a file, replacing the file if it exists.
func (r *BaseAPIResponse) WriteToFile(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	for chunk, err := range r.IterBytes(0) {
		if err == nil {
			_, err = f.Write(chunk)
		}
		if err != nil {
			f.Close()
			return err
		}
	}
	return f.Close()
}

func (r *BaseAPIResponse) stream() (io.Reader, error) {
	if r.read {
		return bytes.NewReader(r.data), nil
	}
	if r.streamed || r.IsClosed() {
		return nil, ErrStreamConsumed
	}
	r.streamed = true
	return r.body, nil
}

// IterBytes iterates over the body in chunks of chunkSize bytes, the last of which
// may be shorter. With a chunkSize of 0, chunks come in whatever size they arrive.
// An error ends the iteration. Each chunk is valid only until the next.
func (r *BaseAPIResponse) IterBytes(chunkSize int) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		body, err := r.stream()
		if err != nil {
			yield(nil, err)
			return
		}
		read := body.Read
		size := chunkSize
		if size <= 0 {
			size = 32 * 1024
		} else {
			read = func(p []byte) (int, error) {
				n, err := io.ReadFull(body, p)
				if err == io.ErrUnexpectedEOF {
					err = io.EOF
				}
				return n, err
			}
		}
		buf := make([]byte, size)
		for {
			n, err := read(buf)
			if n > 0 && !yield(buf[:n], nil) {
				return
			}
			if err == io.EOF {
				return
			}
			if err != nil {
				yield(nil, err)
				return
			}
		}
	}
}

// IterText iterates over the body as UTF-8 text. A character is never split
// between two chunks.
func (r *BaseAPIResponse) IterText() iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		var pending []byte
		for chunk, err := range r.IterBytes(0) {
			if err != nil {
				yield("", err)
				return
			}
			pending = append(pending, chunk...)
			end := len(pending)
			for i := 1; i < utf8.UTFMax && i <= len(pending); i++ {
				if utf8.RuneStart(pending[len(pending)-i]) {
					if !utf8.FullRune(pending[len(pending)-i:]) {
						end = len(pending) - i
					}
					break
				}
			}
			if end > 0 && !yield(string(pending[:end]), nil) {
				return
			}
			pending = append(pending[:0], pending[end:]...)
		}
		if len(pending) > 0 {
			yield(string(pending), nil)
		}
	}
}

// IterLines iterates over the lines of the body, without their line endings.
func (r *BaseAPIResponse) IterLines() iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		body, err := r.stream()
		if err != nil {
			yield("", err)
			return
		}
		lines := lineReader{r: bufio.NewReader(body)}
		for {
			line, err := lines.next()
			if err == io.EOF {
				return
			}
			if !yield(line, err) || err != nil {
				return
			}
		}
	}
}

// lineReader splits text at \n, \r and \r\n.
type lineReader struct {
	r *bufio.Reader
	// skipLF is set after a \r, as a \n that follows belongs to it. Looking ahead
	// for the \n instead could block on a live stream.
	skipLF bool
}

func (l *lineReader) next() (string, error) {
	var line []byte
	for {
		b, err := l.r.ReadByte()
		if err != nil {
			if err == io.EOF && len(line) > 0 {
				return string(line), nil
			}
			return "", err
		}
		skip := l.skipLF
		l.skipLF = false
		switch b {
		case '\n':
			if skip {
				continue
			}
			return string(line), nil
		case '\r':
			l.skipLF = true
			return string(line), nil
		}
		line = append(line, b)
	}
}

// decodeInto decodes the body into target, a non-nil pointer. It reports false if
// the response has no value, being a 204 or 205.
func (r *BaseAPIResponse) decodeInto(target any) (bool, error) {
	data, err := r.Read()
	if err != nil {
		return false, err
	}
	if t, ok := target.(**http.Response); ok {
		*t = r.HTTPResponse
		return true, nil
	}
	if code := r.StatusCode(); code == http.StatusNoContent || code == http.StatusResetContent {
		return false, nil
	}
	if len(data) == 0 {
		return false, newValidationError(r.HTTPResponse, nil, "Expected a response body, as the API declares one, but received none.", nil)
	}

	contentType := r.Headers().Get("Content-Type")
	isJSON := isJSONMedia(contentType)
	switch t := target.(type) {
	case *[]byte:
		*t = data
		return true, nil
	case *string:
		if !isJSON {
			*t = string(data)
			return true, nil
		}
	case *bool:
		if !isJSON {
			*t = strings.EqualFold(string(data), "true")
			return true, nil
		}
	}

	if err := json.Unmarshal(data, target); err != nil {
		if !isJSON {
			return false, newValidationError(r.HTTPResponse, string(data), "Expected Content-Type response header to be `application/json` but received "+strconv.Quote(mediaType(contentType))+" instead.", nil)
		}
		return false, newValidationError(r.HTTPResponse, looseJSON(data), "Data returned by API invalid for expected schema.", err)
	}
	if r.strict {
		body := looseJSON(data)
		if err := validateModel(body, reflect.TypeOf(target).Elem(), "response"); err != nil {
			return false, newValidationError(r.HTTPResponse, body, "Data returned by API invalid for expected schema.", err)
		}
	}
	return true, nil
}

// looseJSON decodes data, or returns it as text if it is not JSON.
func looseJSON(data []byte) any {
	var out any
	if json.Unmarshal(data, &out) != nil {
		return string(data)
	}
	return out
}

// ParseAs reads the whole body and decodes it into a type of your choice. The
// result is nil if the API sent no content (204 or 205).
func ParseAs[T any](r *BaseAPIResponse) (*T, error) {
	out := new(T)
	ok, err := r.decodeInto(out)
	if err != nil || !ok {
		return nil, err
	}
	return out, nil
}

// APIResponse is an HTTP response whose body holds a T.
type APIResponse[T any] struct {
	*BaseAPIResponse
	parsed *T
}

// Parse reads the whole body and returns what the method without raw or streaming
// response would have. Use [ParseAs] for another type.
func (r *APIResponse[T]) Parse() (*T, error) {
	if r.parsed != nil {
		return r.parsed, nil
	}
	parsed, err := ParseAs[T](r.BaseAPIResponse)
	if err != nil {
		return nil, err
	}
	r.parsed = parsed
	return parsed, nil
}

// RawRequest makes a request to an endpoint this package has no method for, and
// returns the response with its body read. Path and body are as for [Client.Post].
func RawRequest[T any](ctx context.Context, c *Client, method, path string, body any, opts ...RequestOption) (*APIResponse[T], error) {
	return request[T](ctx, c, method, path, body, opts, modeRaw)
}

// StreamingRequest is [RawRequest] without reading the body. The response must be
// closed.
func StreamingRequest[T any](ctx context.Context, c *Client, method, path string, body any, opts ...RequestOption) (*APIResponse[T], error) {
	return request[T](ctx, c, method, path, body, opts, modeStream)
}

func request[T any](ctx context.Context, c *Client, method, path string, body any, opts []RequestOption, mode responseMode) (*APIResponse[T], error) {
	resp, err := c.send(ctx, strings.ToUpper(method), path, body, opts, mode)
	if err != nil {
		return nil, err
	}
	return &APIResponse[T]{BaseAPIResponse: resp}, nil
}

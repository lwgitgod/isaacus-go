package isaacus

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var ctx = context.Background()

const embeddingJSON = `{"embeddings":[{"index":0,"embedding":[0.5,-1]}],"usage":{"input_tokens":3}}`

var embeddingParams = EmbeddingCreateParams{Model: EmbeddingModelKanon25Embedder, Texts: Text("hi")}

// serve starts a server and returns a client for it.
func serve(t *testing.T, h http.HandlerFunc, change ...func(*ClientOptions)) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return newClient(t, srv.URL, change...)
}

func newClient(t *testing.T, baseURL string, change ...func(*ClientOptions)) *Client {
	t.Helper()
	opts := ClientOptions{APIKey: "key", BaseURL: baseURL}
	for _, f := range change {
		f(&opts)
	}
	c, err := NewClient(opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	return c
}

func reply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Retry-After-Ms", "1") // keeps the tests fast
	w.WriteHeader(status)
	io.WriteString(w, body)
}

func equal[T comparable](t *testing.T, what string, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestStatusErrors(t *testing.T) {
	t.Parallel()
	is := func(target any) func(error) bool { return func(err error) bool { return errors.As(err, target) } }
	for status, matches := range map[int]func(error) bool{
		400: is(new(*BadRequestError)),
		401: is(new(*AuthenticationError)),
		403: is(new(*PermissionDeniedError)),
		404: is(new(*NotFoundError)),
		409: is(new(*ConflictError)),
		422: is(new(*UnprocessableEntityError)),
		429: is(new(*RateLimitError)),
		500: is(new(*InternalServerError)),
		503: is(new(*InternalServerError)),
		418: is(new(*APIStatusError)),
	} {
		c := serve(t, func(w http.ResponseWriter, r *http.Request) { reply(w, status, `{"detail":"no"}`) })
		_, err := c.Embeddings.Create(ctx, embeddingParams, WithMaxRetries(0))
		if !matches(err) {
			t.Errorf("status %d gave %T", status, err)
		}
		var statusErr *APIStatusError
		var apiErr *APIError
		var base *IsaacusError
		if !errors.As(err, &statusErr) || !errors.As(err, &apiErr) || !errors.As(err, &base) {
			t.Fatalf("status %d: %T does not match its base errors", status, err)
		}
		equal(t, "StatusCode", statusErr.StatusCode, status)
		equal(t, "Body", statusErr.Body.(map[string]any)["detail"].(string), "no")
		if raw, _ := io.ReadAll(statusErr.Response.Body); string(raw) != `{"detail":"no"}` {
			t.Errorf("response body = %q", raw)
		}
		if !strings.HasPrefix(err.Error(), "Error code: ") {
			t.Errorf("message = %q", err)
		}
		var rate *RateLimitError
		equal(t, "is a RateLimitError", errors.As(err, &rate), status == 429)
	}
}

func TestRetries(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		status, failures int
		shouldRetry      string
		requests         int32
		ok               bool
	}{
		{408, 1, "", 2, true}, {409, 1, "", 2, true}, {429, 2, "", 3, true}, {500, 2, "", 3, true},
		{500, 9, "", 3, false}, {400, 1, "", 1, false}, {500, 1, "false", 1, false}, {400, 1, "true", 2, true},
	} {
		var n atomic.Int32
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			i := n.Add(1)
			equal(t, "retry count header", r.Header.Get("X-Isaacus-Retry-Count"), string(rune('0'+i-1)))
			if body, _ := io.ReadAll(r.Body); string(body) != `{"model":"kanon-2.5-embedder","texts":"hi"}` {
				t.Errorf("request %d body = %s", i, body)
			}
			if int(i) <= tc.failures {
				if tc.shouldRetry != "" {
					w.Header().Set("X-Should-Retry", tc.shouldRetry)
				}
				reply(w, tc.status, `{}`)
				return
			}
			reply(w, 200, embeddingJSON)
		})
		resp, err := c.Embeddings.WithRawResponse.Create(ctx, embeddingParams)
		equal(t, "success", err == nil, tc.ok)
		equal(t, "requests", n.Load(), tc.requests)
		if err == nil {
			equal(t, "RetriesTaken", resp.RetriesTaken, int(tc.requests-1))
		}
	}
}

func TestRetryDelay(t *testing.T) {
	t.Parallel()
	now := time.Unix(1696004797, 0) // Fri, 29 Sep 2023 16:26:37 GMT
	for _, tc := range []struct {
		retries int
		header  string
		want    float64
	}{
		{0, "20", 20}, {0, "0", 0.5}, {0, "-10", 0.5}, {0, "60", 60}, {0, "61", 0.5},
		{0, "Fri, 29 Sep 2023 16:26:57 GMT", 20}, {0, "Fri, 29 Sep 2023 16:26:37 GMT", 0.5},
		{0, "Fri, 29 Sep 2023 16:26:27 GMT", 0.5}, {0, "Fri, 29 Sep 2023 16:27:37 GMT", 60},
		{0, "Fri, 29 Sep 2023 16:27:38 GMT", 0.5}, {0, "99999999999999999999999999999999999", 0.5},
		{0, "Zun, 29 Sep 2023 16:26:27 GMT", 0.5}, {0, "nan", 0.5}, {0, "", 0.5}, {1, "", 1}, {2, "", 2}, {1103, "", 8},
	} {
		got := retryDelay(tc.retries, http.Header{"Retry-After": {tc.header}}, now).Seconds()
		if got > tc.want || got < tc.want*0.75 {
			t.Errorf("retries %d, Retry-After %q: %v, want %v", tc.retries, tc.header, got, tc.want)
		}
	}
	ms := retryDelay(0, http.Header{"Retry-After-Ms": {"1500"}, "Retry-After": {"20"}}, now)
	equal(t, "retry-after-ms", ms, 1500*time.Millisecond)
}

func TestTimeouts(t *testing.T) {
	t.Parallel()
	expectTimeout := func(t *testing.T, err error) {
		t.Helper()
		var timeout *APITimeoutError
		var conn *APIConnectionError
		if !errors.As(err, &timeout) || !errors.As(err, &conn) {
			t.Fatalf("got %T (%v), want *APITimeoutError", err, err)
		}
	}

	t.Run("waiting for a response, retried", func(t *testing.T) {
		t.Parallel()
		var n atomic.Int32
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			io.Copy(io.Discard, r.Body)
			if n.Add(1) == 1 {
				<-r.Context().Done()
				return
			}
			reply(w, 200, embeddingJSON)
		})
		if _, err := c.Embeddings.Create(ctx, embeddingParams, WithTimeout(200*time.Millisecond)); err != nil {
			t.Fatal(err)
		}
		equal(t, "requests", n.Load(), 2)
	})
	t.Run("in the middle of the body", func(t *testing.T) {
		t.Parallel()
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			io.Copy(io.Discard, r.Body)
			io.WriteString(w, `{"embed`)
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		})
		_, err := c.Embeddings.Create(ctx, embeddingParams, WithTimeout(200*time.Millisecond), WithMaxRetries(0))
		expectTimeout(t, err)
	})
	t.Run("a slow body that keeps arriving is not cut off", func(t *testing.T) {
		t.Parallel()
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			io.Copy(io.Discard, r.Body)
			for _, b := range embeddingJSON[:16] {
				w.Write([]byte(string(b)))
				w.(http.Flusher).Flush()
				time.Sleep(50 * time.Millisecond)
			}
			io.WriteString(w, embeddingJSON[16:])
		})
		if _, err := c.Embeddings.Create(ctx, embeddingParams, WithTimeout(500*time.Millisecond), WithMaxRetries(0)); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("connecting", func(t *testing.T) {
		t.Parallel()
		transport := http.DefaultTransport.(*http.Transport).Clone()
		// Accepts TCP but never answers the TLS handshake.
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ln.Close() })
		c := newClient(t, "https://"+ln.Addr().String(), func(o *ClientOptions) {
			o.HTTPClient = &http.Client{Transport: transport}
			o.Timeout = Some(Timeout{Connect: 200 * time.Millisecond})
			o.MaxRetries = Some(0)
		})
		_, err = c.Embeddings.Create(ctx, embeddingParams)
		expectTimeout(t, err)
	})
	t.Run("the caller's deadline is not retried", func(t *testing.T) {
		t.Parallel()
		var n atomic.Int32
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			n.Add(1)
			io.Copy(io.Discard, r.Body)
			<-r.Context().Done()
		})
		short, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
		defer cancel()
		_, err := c.Embeddings.Create(short, embeddingParams)
		expectTimeout(t, err)
		equal(t, "is DeadlineExceeded", errors.Is(err, context.DeadlineExceeded), true)
		equal(t, "requests", n.Load(), 1)
	})
	t.Run("the caller's cancellation", func(t *testing.T) {
		t.Parallel()
		c := serve(t, func(w http.ResponseWriter, r *http.Request) { reply(w, 200, embeddingJSON) })
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := c.Embeddings.Create(canceled, embeddingParams)
		equal(t, "is Canceled", errors.Is(err, context.Canceled), true)
	})
}

func TestConnectionErrorIsRetried(t *testing.T) {
	t.Parallel()
	var n atomic.Int32
	c := newClient(t, "http://unused.invalid", func(o *ClientOptions) {
		o.MaxRetries = Some(1)
		o.HTTPClient = &http.Client{Transport: roundTrip(func(*http.Request) (*http.Response, error) {
			n.Add(1)
			return nil, io.ErrUnexpectedEOF
		})}
	})
	_, err := c.Embeddings.Create(ctx, embeddingParams)
	var conn *APIConnectionError
	var timeout *APITimeoutError
	if !errors.As(err, &conn) || errors.As(err, &timeout) || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %T (%v)", err, err)
	}
	equal(t, "requests", n.Load(), 2)
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestHeadersAndCopy(t *testing.T) {
	t.Parallel()
	seen := make(chan *http.Request, 1)
	c := serve(t, func(w http.ResponseWriter, r *http.Request) { seen <- r; reply(w, 200, embeddingJSON) },
		func(o *ClientOptions) {
			o.DefaultHeaders = map[string]string{"X-Foo": "default", "x-bar": "bar"}
			o.DefaultQuery = map[string]any{"a": 1, "b": "x"}
		})
	send := func(c *Client, opts ...RequestOption) *http.Request {
		t.Helper()
		if _, err := c.Embeddings.Create(ctx, embeddingParams, opts...); err != nil {
			t.Fatal(err)
		}
		return <-seen
	}

	r := send(c)
	equal(t, "X-Foo", r.Header.Get("X-Foo"), "default")
	equal(t, "Authorization", r.Header.Get("Authorization"), "Bearer key")
	equal(t, "X-Isaacus-Lang", r.Header.Get("X-Isaacus-Lang"), "go")
	equal(t, "X-Isaacus-Read-Timeout", r.Header.Get("X-Isaacus-Read-Timeout"), "60")
	equal(t, "query", r.URL.RawQuery, "a=1&b=x")

	r = send(c, WithExtraHeaders(map[string]string{"x-foo": "mine", "x-bar": Omit, "user-agent": Omit, "x-isaacus-retry-count": Omit}),
		WithExtraQuery(map[string]any{"a": Omit, "list": []string{"p,q", "r"}}), WithTimeout(0))
	equal(t, "X-Foo", r.Header.Get("X-Foo"), "mine")
	for _, name := range []string{"X-Bar", "User-Agent", "X-Isaacus-Retry-Count", "X-Isaacus-Read-Timeout"} {
		if v, ok := r.Header[name]; ok {
			t.Errorf("%s was sent: %q", name, v)
		}
	}
	equal(t, "query", r.URL.RawQuery, "b=x&list=p%2Cq,r")

	r = send(c.WithOptions(CopyOptions{APIKey: "other", DefaultHeaders: map[string]string{"X-New": "new"}, SetDefaultQuery: map[string]any{}}))
	equal(t, "Authorization", r.Header.Get("Authorization"), "Bearer other")
	equal(t, "X-Foo", r.Header.Get("X-Foo"), "default")
	equal(t, "X-New", r.Header.Get("X-New"), "new")
	equal(t, "query", r.URL.RawQuery, "")

	r = send(c.WithOptions(CopyOptions{SetDefaultHeaders: map[string]string{}}))
	equal(t, "X-Foo", r.Header.Get("X-Foo"), "")

	bad := c.WithOptions(CopyOptions{DefaultHeaders: map[string]string{}, SetDefaultHeaders: map[string]string{}})
	if _, err := bad.Embeddings.Create(ctx, embeddingParams); err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("err = %v", err)
	}

	copied, err := c.Copy(CopyOptions{MaxRetries: Some(7), Timeout: Null[Timeout]()})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "copied MaxRetries", copied.MaxRetries, 7)
	equal(t, "copied Timeout", copied.Timeout, Timeout{})
	equal(t, "original MaxRetries", c.MaxRetries, 2)
	copied.Close()
	equal(t, "original is closed too", c.IsClosed(), true)
	if _, err := c.Embeddings.Create(ctx, embeddingParams); err == nil {
		t.Error("a closed client made a request")
	}
}

func TestEnvironment(t *testing.T) {
	t.Setenv("ISAACUS_API_KEY", "")
	if _, err := NewClient(ClientOptions{}); err == nil {
		t.Error("no error without an API key")
	}
	t.Setenv("ISAACUS_API_KEY", "from-env")
	t.Setenv("ISAACUS_BASE_URL", "http://localhost:5000/from/env")
	t.Setenv("ISAACUS_CUSTOM_HEADERS", "X-One: 1\nx-two: a:b\nnonsense")
	c, err := NewClient(ClientOptions{DefaultHeaders: map[string]string{"x-one": "mine"}})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "BaseURL", c.BaseURL(), "http://localhost:5000/from/env/")
	h := c.buildHeaders(newRequestConfig(nil))
	equal(t, "Authorization", h.Get("Authorization"), "Bearer from-env")
	equal(t, "X-One", h.Get("X-One"), "mine")
	equal(t, "X-Two", h.Get("X-Two"), "a:b")
}

func TestInvalidOptions(t *testing.T) {
	t.Parallel()
	for name, opts := range map[string]ClientOptions{
		"base URL":         {APIKey: "k", BaseURL: "api.isaacus.com/v1"},
		"negative retries": {APIKey: "k", BaseURL: "http://x", MaxRetries: Some(-1)},
		"null retries":     {APIKey: "k", BaseURL: "http://x", MaxRetries: Null[int]()},
	} {
		if _, err := NewClient(opts); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	c := newClient(t, "http://localhost:1")
	if _, err := c.Enrichments.Create(ctx, EnrichmentCreateParams{Model: EnrichmentModelKanon2Enricher}); err == nil || err.Error() != "Missing required argument: Texts" {
		t.Errorf("err = %v", err)
	}
	if _, err := c.Extractions.QA.Create(ctx, QACreateParams{Texts: []string{"a"}}); err == nil || err.Error() != "Missing required argument: Model" {
		t.Errorf("err = %v", err)
	}
}

func TestRequestURL(t *testing.T) {
	t.Parallel()
	for _, base := range []string{"http://localhost:5000/custom/path", "http://localhost:5000/custom/path/"} {
		c := newClient(t, base)
		for path, want := range map[string]string{
			"/foo":                  "http://localhost:5000/custom/path/foo",
			"foo/a%2Fb":             "http://localhost:5000/custom/path/foo/a%2Fb",
			"https://myapi.com/foo": "https://myapi.com/foo",
			"/foo?beta=true&p=1":    "http://localhost:5000/custom/path/foo?beta=true&p=1",
		} {
			got, err := c.requestURL(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			equal(t, path, got.String(), want)
		}
		got, _ := c.requestURL("/foo?beta=true&p=1", map[string]any{"p": 2})
		equal(t, "merged query", got.RawQuery, "beta=true&p=2")
	}
}

func TestRedirects(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/embeddings" {
			http.Redirect(w, r, "/moved", http.StatusTemporaryRedirect)
			return
		}
		body, _ := io.ReadAll(r.Body)
		equal(t, "redirected body", string(body), `{"model":"kanon-2.5-embedder","texts":"hi"}`)
		reply(w, 200, embeddingJSON)
	})
	if _, err := c.Embeddings.Create(ctx, embeddingParams); err != nil {
		t.Fatal(err)
	}
	_, err := c.Embeddings.Create(ctx, embeddingParams, WithFollowRedirects(false))
	var status *APIStatusError
	if !errors.As(err, &status) || status.StatusCode != 307 || status.Response.Header.Get("Location") != "/moved" {
		t.Errorf("err = %v", err)
	}
}

func TestVerbsAndResultTypes(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Content-Type", r.Header.Get("Content-Type"))
		if r.URL.Path == "/text" {
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, "plain")
			return
		}
		data, _ := json.Marshal(r.Method + " " + string(body))
		reply(w, 200, string(data))
	})
	body := map[string]any{"a": "<&>"}
	var got string
	for method, call := range map[string]func() error{
		`GET `:               func() error { return c.Get(ctx, "/x", &got) },
		`POST {"a":"<&>"}`:   func() error { return c.Post(ctx, "/x", body, &got) },
		`PUT {"a":"<&>"}`:    func() error { return c.Put(ctx, "/x", body, &got) },
		`PATCH {"a":"<&>"}`:  func() error { return c.Patch(ctx, "/x", body, &got) },
		`DELETE {"a":"<&>"}`: func() error { return c.Delete(ctx, "/x", body, &got) },
		`POST `:              func() error { return c.Post(ctx, "/x", nil, &got) },
		`POST raw`:           func() error { return c.Post(ctx, "/x", strings.NewReader("raw"), &got) },
		`POST {"a":1,"b":null}`: func() error {
			return c.Post(ctx, "/x", map[string]any{"a": 2, "gone": 1}, &got, WithExtraBody(map[string]any{"a": 1, "b": nil, "gone": Omit}))
		},
		`POST a=1&a=2&b=x+y`: func() error {
			return c.Post(ctx, "/x", map[string]any{"a": []int{1, 2}, "b": "x y"}, &got, WithExtraHeaders(map[string]string{"Content-Type": "application/x-www-form-urlencoded"}))
		},
	} {
		if err := call(); err != nil {
			t.Errorf("%s: %v", method, err)
		}
		equal(t, "echo", got, method)
	}

	var resp *http.Response
	if err := c.Post(ctx, "/text", nil, &resp); err != nil {
		t.Fatal(err)
	}
	equal(t, "Content-Type of a request without a body", resp.Header.Get("X-Content-Type"), "")
	raw, _ := io.ReadAll(resp.Body)
	equal(t, "body", string(raw), "plain")
	if err := c.Get(ctx, "/text", &got); err != nil || got != "plain" {
		t.Errorf("text = %q, %v", got, err)
	}
	if err := c.Get(ctx, "/text", nil); err != nil {
		t.Error(err)
	}
}

func TestMultipart(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		equal(t, "array[]", strings.Join(r.MultipartForm.Value["array[]"], ","), "foo,bar")
		equal(t, "o[k]", r.FormValue("o[k]"), "1")
		file, header, err := r.FormFile("doc")
		if err != nil {
			t.Error(err)
			return
		}
		content, _ := io.ReadAll(file)
		equal(t, "file", header.Filename+":"+string(content), `a%22b.txt:data`)
		reply(w, 200, `true`)
	})
	var ok bool
	err := c.Post(ctx, "/upload", map[string]any{"array": []string{"foo", "bar"}, "o": map[string]int{"k": 1}}, &ok,
		WithFiles(File{Field: "doc", Name: `a"b.txt`, Content: []byte("data")}))
	if err != nil || !ok {
		t.Errorf("ok = %v, err = %v", ok, err)
	}
}

func TestQuery(t *testing.T) {
	t.Parallel()
	for want, params := range map[string]map[string]any{
		"":                       {"a": nil, "b": map[string]any{}},
		"a=1.23456":              {"a": 1.23456},
		"a=true":                 {"a": true},
		"a%5Bb%5D%5Bc%5D=d+e":    {"a": map[string]any{"b": map[string]any{"c": "d e"}}},
		"a%5Bb%5D=true,false":    {"a": map[string]any{"b": []any{true, nil, false}}},
		"a=x%26y":                {"a": "x&y"},
		"model=kanon-2-embedder": {"model": EmbeddingModelKanon2Embedder},
	} {
		got, err := mergeQuery("", params)
		if err != nil {
			t.Error(err)
		}
		equal(t, "query", got, want)
	}
	if _, err := mergeQuery("", map[string]any{"in": []any{"foo", map[string]any{"b": "c"}}}); err == nil {
		t.Error("a map inside a comma-separated list was accepted")
	}
	if _, err := encodeJSON(math.NaN()); err == nil {
		t.Error("NaN was accepted")
	}
}

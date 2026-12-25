package isaacus

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestOptionalParams(t *testing.T) {
	t.Parallel()
	for want, params := range map[string]any{
		`{"model":"kanon-2-enricher","texts":["a"]}`:                         EnrichmentCreateParams{Model: "kanon-2-enricher", Texts: Texts("a")},
		`{"model":"kanon-2-enricher","texts":"a","overflow_strategy":null}`:  EnrichmentCreateParams{Model: "kanon-2-enricher", Texts: Text("a"), OverflowStrategy: Null[EnrichmentOverflowStrategy]()},
		`{"model":"kanon-2-enricher","texts":[],"overflow_strategy":"auto"}`: EnrichmentCreateParams{Model: "kanon-2-enricher", Texts: Texts(), OverflowStrategy: Some(EnrichmentOverflowStrategyAuto)},
		`{"model":"","query":"","texts":["a"],"is_iql":false,"chunking_options":{"size":512,"overlap_tokens":null}}`: UniversalCreateParams{
			Texts: []string{"a"}, IsIQL: Some(false), ChunkingOptions: Some(ChunkingOptions{Size: Some(512), OverlapTokens: Null[int]()}),
		},
	} {
		got, err := encodeJSON(params)
		if err != nil {
			t.Error(err)
		}
		equal(t, "params", string(got), want)
	}
}

func TestRawResponse(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-My-Header", "yes")
		time.Sleep(50 * time.Millisecond)
		reply(w, 200, embeddingJSON)
	})
	for _, create := range []*EmbeddingsResourceWithRawResponse{c.Embeddings.WithRawResponse, c.WithRawResponse.Embeddings} {
		resp, err := create.Create(ctx, embeddingParams)
		if err != nil {
			t.Fatal(err)
		}
		equal(t, "IsClosed", resp.IsClosed(), true)
		equal(t, "header", resp.Headers().Get("X-My-Header"), "yes")
		equal(t, "Method", resp.Method(), "POST")
		equal(t, "path", resp.URL().Path, "/embeddings")
		equal(t, "elapsed is at least the delay", resp.Elapsed() >= 40*time.Millisecond, true)
		parsed, err := resp.Parse()
		if err != nil {
			t.Fatal(err)
		}
		equal(t, "embedding", parsed.Embeddings[0].Embedding[1], -1)
		text, _ := resp.Text()
		equal(t, "text", text, embeddingJSON)
		other, err := ParseAs[map[string]json.RawMessage](resp.BaseAPIResponse)
		if err != nil || string((*other)["usage"]) != `{"input_tokens":3}` {
			t.Errorf("ParseAs = %v, %v", other, err)
		}
	}
}

func TestStreamingResponse(t *testing.T) {
	t.Parallel()
	release := make(chan struct{})
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "one\r\ntwo\r")
		w.(http.Flusher).Flush()
		<-release
		io.WriteString(w, "\nпять\n\nend")
	})
	resp, err := c.Embeddings.WithStreamingResponse.Create(ctx, embeddingParams)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Close()
	equal(t, "IsClosed", resp.IsClosed(), false)
	var lines []string
	for line, err := range resp.IterLines() {
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
		if line == "two" { // must arrive before the server sends more
			close(release)
		}
	}
	equal(t, "lines", strings.Join(lines, "|"), "one|two|пять||end")
	equal(t, "IsClosed", resp.IsClosed(), true)
	if _, err := resp.Read(); !errors.Is(err, ErrStreamConsumed) {
		t.Errorf("err = %v", err)
	}

	c = serve(t, func(w http.ResponseWriter, r *http.Request) { reply(w, 200, embeddingJSON) })
	resp, err = c.Embeddings.WithStreamingResponse.Create(ctx, embeddingParams)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Close()
	if parsed, err := resp.Parse(); err != nil || parsed.Usage.InputTokens != 3 {
		t.Errorf("Parse = %v, %v", parsed, err)
	}
	var sizes []int
	for chunk, err := range resp.IterBytes(30) { // from the body already read
		if err != nil {
			t.Fatal(err)
		}
		sizes = append(sizes, len(chunk))
	}
	if !reflect.DeepEqual(sizes, []int{30, 30, len(embeddingJSON) - 60}) {
		t.Errorf("chunk sizes = %v", sizes)
	}
}

func TestIterTextKeepsCharactersWhole(t *testing.T) {
	t.Parallel()
	c := serve(t, func(w http.ResponseWriter, r *http.Request) {
		for _, b := range []byte("известни 🎄!") {
			w.Write([]byte{b})
			w.(http.Flusher).Flush()
		}
	})
	resp, err := c.Embeddings.WithStreamingResponse.Create(ctx, embeddingParams)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Close()
	var all string
	for text, err := range resp.IterText() {
		if err != nil {
			t.Fatal(err)
		}
		if strings.ToValidUTF8(text, "") != text {
			t.Errorf("split character in %q", text)
		}
		all += text
	}
	equal(t, "text", all, "известни 🎄!")
}

func TestResponseValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, contentType, body string
		loose, strict           bool // whether it is accepted
	}{
		{"valid", "application/json", embeddingJSON, true, true},
		{"unknown field", "application/json", `{"embeddings":[],"usage":{"input_tokens":1,"new":1}}`, true, true},
		{"missing field", "application/json", `{"embeddings":[]}`, true, false},
		{"null field", "application/json", `{"embeddings":null,"usage":{"input_tokens":1}}`, true, false},
		{"wrong type", "application/json", `{"embeddings":"x","usage":{"input_tokens":1}}`, false, false},
		{"JSON with another content type", "application/octet-stream", embeddingJSON, true, true},
		{"text", "text/plain", "my-custom-format", false, false},
		{"empty", "application/json", "", false, false},
	} {
		for _, strict := range []bool{false, true} {
			c := serve(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				io.WriteString(w, tc.body)
			}, func(o *ClientOptions) { o.StrictResponseValidation = strict })
			_, err := c.Embeddings.Create(ctx, embeddingParams)
			want := tc.loose
			if strict {
				want = tc.strict
			}
			equal(t, tc.name+": accepted", err == nil, want)
			var invalid *APIResponseValidationError
			if err != nil && (!errors.As(err, &invalid) || invalid.StatusCode != 200) {
				t.Errorf("%s: %T", tc.name, err)
			}
		}
	}
	c := serve(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	if got, err := c.Embeddings.Create(ctx, embeddingParams); got != nil || err != nil {
		t.Errorf("204 gave %v, %v", got, err)
	}
}

func TestStrictUnknownConstant(t *testing.T) {
	t.Parallel()
	const date = `{"value":"2024-01-01","type":%,"mentions":[]}`
	for value, ok := range map[string]bool{`"birth"`: true, `"brunch"`: false} {
		var data any
		if err := json.Unmarshal([]byte(strings.Replace(date, "%", value, 1)), &data); err != nil {
			t.Fatal(err)
		}
		equal(t, value, validateModel(data, reflect.TypeFor[Date](), "date") == nil, ok)
	}
}

func TestModelFields(t *testing.T) {
	t.Parallel()
	var d Date
	if err := json.Unmarshal([]byte(`{"value":"2024-01-01","type":"birth","person":null,"mentions":[{"start":1,"end":2}],"new":{"x":1}}`), &d); err != nil {
		t.Fatal(err)
	}
	equal(t, "Person is nil", d.Person == nil, true)
	equal(t, "HasField(person)", d.HasField("person"), true)
	equal(t, "Extra", string(d.Extra()["new"]), `{"x":1}`)
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "round trip", string(out), `{"value":"2024-01-01","type":"birth","person":null,"mentions":[{"start":1,"end":2}],"new":{"x":1}}`)

	var missing Date
	if err := json.Unmarshal([]byte(`{"value":"2024-01-01","type":"birth","mentions":[]}`), &missing); err != nil {
		t.Fatal(err)
	}
	equal(t, "HasField(person)", missing.HasField("person"), false)
	out, _ = json.Marshal(missing)
	equal(t, "round trip", string(out), `{"value":"2024-01-01","type":"birth","mentions":[]}`)

	var a, b Span
	json.Unmarshal([]byte(`{"start":1,"end":2}`), &a)
	json.Unmarshal([]byte(`{"end":2,"start":1}`), &b)
	equal(t, "equal spans", a == b, true)
}

func TestSpanDecode(t *testing.T) {
	t.Parallel()
	const text = "§ 206 — 🎄 Act"
	for want, span := range map[string]Span{
		"§ 206": {Start: 0, End: 5}, "🎄": {Start: 8, End: 9}, "Act": {Start: 10, End: 99}, "": {Start: 50, End: 60},
	} {
		equal(t, "span", span.Decode(text), want)
	}
}

func TestStream(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, body, want string }{
		{"basic", "event: completion\ndata: {\"foo\":true}\n\n", `{"foo":true}`},
		{"no event name", "data: {\"foo\":true}\n\n", `{"foo":true}`},
		{"no data", "event: ping\n\ndata: 1\n\n", `1`},
		{"several", "data: 1\n\nevent: x\ndata: 2\n\n", `1|2`},
		{"data on many lines", "event: ping\ndata: {\ndata: \"foo\":\ndata: \ndata:\ndata: true}\n\n\n", `{"foo":true}`},
		{"escaped newlines", "data: {\"foo\": \"my long\\n\\ncontent\"}\n\n", `{"foo":"my long\n\ncontent"}`},
		{"carriage returns", "data: 1\r\rdata: 2\r\n\r\n", `1|2`},
		{"byte order mark and comment", "\ufeff: hello\ndata: 1\n\n", `1`},
		{"line separator", "data: {\"c\":\" \u2028\"}\n\n", `{"c":" \u2028"}`},
		{"cut short", "data: 1\n\ndata: 2", `1`},
	} {
		c := serve(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, b := range []byte(tc.body) {
				w.Write([]byte{b})
			}
		})
		stream, err := StreamRequest[any](ctx, c, "POST", "/events", nil)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for v, err := range stream.All() {
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			data, _ := encodeJSON(v)
			got = append(got, string(data))
		}
		equal(t, tc.name, strings.Join(got, "|"), tc.want)
		equal(t, "closed", stream.Response.IsClosed(), true)
	}
	c := serve(t, func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "data: {oops\n\n") })
	stream, err := StreamRequest[any](ctx, c, "GET", "/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "Next", stream.Next(), false)
	equal(t, "has error", stream.Err() != nil, true)
}

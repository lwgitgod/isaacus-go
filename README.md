# Isaacus Go client

A Go translation of the official [`isaacus`](https://pypi.org/project/isaacus/) Python
package, version 0.24.0. It covers every API method of that package and uses only the Go
standard library. It is unofficial: Isaacus did not write it and does not support it.

Needs Go 1.24 or later.

## Installation

```sh
go get github.com/lwgitgod/isaacus-go
```

## Usage

```go
import "github.com/lwgitgod/isaacus-go" // package isaacus
```

```go
client, err := isaacus.NewClient(isaacus.ClientOptions{}) // reads ISAACUS_API_KEY
if err != nil {
	log.Fatal(err)
}
defer client.Close()

response, err := client.Enrichments.Create(ctx, isaacus.EnrichmentCreateParams{
	Model:            isaacus.EnrichmentModelKanon2Enricher,
	Texts:            isaacus.Text("1. Definitions\nIn this Act, ..."),
	OverflowStrategy: isaacus.Some(isaacus.EnrichmentOverflowStrategyAuto),
})
if err != nil {
	log.Fatal(err)
}
document := response.Results[0].Document
for _, person := range document.Persons {
	fmt.Println(person.Role, person.Name.Decode(document.Text))
}
```

More examples are in `example_test.go`.

## Methods

| Endpoint | Python | Go |
| --- | --- | --- |
| `POST /embeddings` | `client.embeddings.create` | `client.Embeddings.Create` |
| `POST /classifications/universal` | `client.classifications.universal.create` | `client.Classifications.Universal.Create` |
| `POST /rerankings` | `client.rerankings.create` | `client.Rerankings.Create` |
| `POST /extractions/qa` | `client.extractions.qa.create` | `client.Extractions.QA.Create` |
| `POST /enrichments` | `client.enrichments.create` | `client.Enrichments.Create` |

## From Python to Go

| Python | Go |
| --- | --- |
| argument left out | field left out |
| argument set to `None` | `isaacus.Null[T]()` |
| optional argument set to a value | `isaacus.Some(value)` |
| `texts="one"` / `texts=["a", "b"]` (embeddings, enrichments) | `isaacus.Text("one")` / `isaacus.Texts("a", "b")` |
| `with_raw_response` / `with_streaming_response` | `WithRawResponse` / `WithStreamingResponse` |
| `client.with_options(max_retries=5)` | `client.WithOptions(isaacus.CopyOptions{MaxRetries: isaacus.Some(5)})` |
| `extra_headers`, `extra_query`, `extra_body`, `timeout` | `WithExtraHeaders`, `WithExtraQuery`, `WithExtraBody`, `WithTimeout`, given after the parameters |
| `omit` as a header or property value | `isaacus.Omit` |
| `except isaacus.RateLimitError` | `errors.As(err, &rateLimitError)` |
| `client.post("/foo", cast_to=..., body=...)` | `client.Post(ctx, "/foo", body, &result)` |
| `client.post(..., stream=True)` | `isaacus.StreamRequest[T](ctx, client, "POST", "/foo", body)` |
| `response.parse(to=T)` | `isaacus.ParseAs[T](response.BaseAPIResponse)` |
| `span.decode(text)` | `span.Decode(text)` |
| `"x" in model.model_fields_set`, `model.model_extra` | `model.HasField("x")`, `model.Extra()` |
| `model.to_json()`, `model.to_dict()` | `isaacus.ToJSON(model)`, `isaacus.ToMap(model)` |

`start` and `end` in responses count Unicode code points, while Go strings are indexed by
byte. Use `Decode` rather than `text[start:end]`.

Settings are the same: up to 2 retries with backoff, 60 second timeouts (5 to connect), and
the environment variables `ISAACUS_API_KEY`, `ISAACUS_BASE_URL`, `ISAACUS_CUSTOM_HEADERS`
and `ISAACUS_LOG`. A timeout limits how long a request may go without progress. To limit a
whole call, retries included, use a context with a deadline.

## What differs

- There is no `AsyncIsaacus`. The client is safe for concurrent use, so call it from goroutines.
- The client names itself in its headers as Go, not Python.
- Data of the wrong JSON type is an `*APIResponseValidationError`. Python keeps such data as
  it is, which a typed Go field cannot do.
- A missing `Model` or `Texts` is an error before any request is made.
- Debug logs leave out request bodies, so that document text does not end up in logs.
- `get_api_list` is left out, as no endpoint has pages.

## License

Apache 2.0, as the original. See `LICENSE`.

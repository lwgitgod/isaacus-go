package isaacus

import (
	"context"
	"net/http"
)

const (
	pathEmbeddings  = "/embeddings"
	pathUniversal   = "/classifications/universal"
	pathRerankings  = "/rerankings"
	pathQA          = "/extractions/qa"
	pathEnrichments = "/enrichments"
)

// createParams is a request type whose required arguments can be checked.
type createParams interface{ missing() string }

func (p EmbeddingCreateParams) missing() string {
	return firstMissing(p.Model == "", p.Texts.isMissing())
}
func (p EnrichmentCreateParams) missing() string {
	return firstMissing(p.Model == "", p.Texts.isMissing())
}
func (p RerankingCreateParams) missing() string { return firstMissing(p.Model == "", p.Texts == nil) }
func (p UniversalCreateParams) missing() string { return firstMissing(p.Model == "", p.Texts == nil) }
func (p QACreateParams) missing() string        { return firstMissing(p.Model == "", p.Texts == nil) }

func firstMissing(model, texts bool) string {
	switch {
	case model:
		return "Model"
	case texts:
		return "Texts"
	}
	return ""
}

func create[R any, P createParams](ctx context.Context, c *Client, path string, params P, opts []RequestOption, mode responseMode) (*APIResponse[R], error) {
	if name := params.missing(); name != "" {
		return nil, newError("Missing required argument: %s", name)
	}
	return request[R](ctx, c, http.MethodPost, path, params, opts, mode)
}

func createParsed[R any, P createParams](ctx context.Context, c *Client, path string, params P, opts []RequestOption) (*R, error) {
	resp, err := create[R](ctx, c, path, params, opts, modeParsed)
	if err != nil {
		return nil, err
	}
	return resp.Parse()
}

// RawCreate makes the same request as the Create method it belongs to, and returns
// the HTTP response, already read. Call Parse on it for the usual result.
type RawCreate[P createParams, R any] struct {
	client *Client
	path   string
}

// Create makes the request.
func (r *RawCreate[P, R]) Create(ctx context.Context, params P, opts ...RequestOption) (*APIResponse[R], error) {
	return create[R](ctx, r.client, r.path, params, opts, modeRaw)
}

// StreamingCreate makes the same request as the Create method it belongs to, and
// returns the HTTP response before its body is read. The response must be closed.
type StreamingCreate[P createParams, R any] struct {
	client *Client
	path   string
}

// Create makes the request.
func (r *StreamingCreate[P, R]) Create(ctx context.Context, params P, opts ...RequestOption) (*APIResponse[R], error) {
	return create[R](ctx, r.client, r.path, params, opts, modeStream)
}

// The raw and streaming forms of each resource.
type (
	EmbeddingsResourceWithRawResponse       = RawCreate[EmbeddingCreateParams, EmbeddingResponse]
	EmbeddingsResourceWithStreamingResponse = StreamingCreate[EmbeddingCreateParams, EmbeddingResponse]

	UniversalResourceWithRawResponse       = RawCreate[UniversalCreateParams, UniversalClassificationResponse]
	UniversalResourceWithStreamingResponse = StreamingCreate[UniversalCreateParams, UniversalClassificationResponse]

	RerankingsResourceWithRawResponse       = RawCreate[RerankingCreateParams, RerankingResponse]
	RerankingsResourceWithStreamingResponse = StreamingCreate[RerankingCreateParams, RerankingResponse]

	QAResourceWithRawResponse       = RawCreate[QACreateParams, AnswerExtractionResponse]
	QAResourceWithStreamingResponse = StreamingCreate[QACreateParams, AnswerExtractionResponse]

	EnrichmentsResourceWithRawResponse       = RawCreate[EnrichmentCreateParams, EnrichmentResponse]
	EnrichmentsResourceWithStreamingResponse = StreamingCreate[EnrichmentCreateParams, EnrichmentResponse]
)

// EmbeddingsResource vectorizes content with an Isaacus embedding model.
type EmbeddingsResource struct {
	client                *Client
	WithRawResponse       *EmbeddingsResourceWithRawResponse
	WithStreamingResponse *EmbeddingsResourceWithStreamingResponse
}

// Create vectorizes content with an Isaacus embedding model (POST /embeddings).
func (r *EmbeddingsResource) Create(ctx context.Context, params EmbeddingCreateParams, opts ...RequestOption) (*EmbeddingResponse, error) {
	return createParsed[EmbeddingResponse](ctx, r.client, pathEmbeddings, params, opts)
}

// ClassificationsResource holds the classification resources.
type ClassificationsResource struct {
	// Universal classifies documents with an Isaacus universal classification model.
	Universal             *UniversalResource
	WithRawResponse       *ClassificationsResourceWithRawResponse
	WithStreamingResponse *ClassificationsResourceWithStreamingResponse
}

// ClassificationsResourceWithRawResponse is ClassificationsResource with raw responses.
type ClassificationsResourceWithRawResponse struct {
	Universal *UniversalResourceWithRawResponse
}

// ClassificationsResourceWithStreamingResponse is ClassificationsResource with
// streaming responses.
type ClassificationsResourceWithStreamingResponse struct {
	Universal *UniversalResourceWithStreamingResponse
}

// UniversalResource classifies documents with an Isaacus universal classification
// model.
type UniversalResource struct {
	client                *Client
	WithRawResponse       *UniversalResourceWithRawResponse
	WithStreamingResponse *UniversalResourceWithStreamingResponse
}

// Create classifies documents with an Isaacus universal classification model
// (POST /classifications/universal).
func (r *UniversalResource) Create(ctx context.Context, params UniversalCreateParams, opts ...RequestOption) (*UniversalClassificationResponse, error) {
	return createParsed[UniversalClassificationResponse](ctx, r.client, pathUniversal, params, opts)
}

// RerankingsResource scores and ranks documents by their relevance to queries with
// an Isaacus reranker.
type RerankingsResource struct {
	client                *Client
	WithRawResponse       *RerankingsResourceWithRawResponse
	WithStreamingResponse *RerankingsResourceWithStreamingResponse
}

// Create scores and ranks documents by their relevance to queries with an Isaacus
// reranker (POST /rerankings).
func (r *RerankingsResource) Create(ctx context.Context, params RerankingCreateParams, opts ...RequestOption) (*RerankingResponse, error) {
	return createParsed[RerankingResponse](ctx, r.client, pathRerankings, params, opts)
}

// ExtractionsResource holds the extraction resources.
type ExtractionsResource struct {
	// QA extracts answers to questions from documents.
	QA                    *QAResource
	WithRawResponse       *ExtractionsResourceWithRawResponse
	WithStreamingResponse *ExtractionsResourceWithStreamingResponse
}

// ExtractionsResourceWithRawResponse is ExtractionsResource with raw responses.
type ExtractionsResourceWithRawResponse struct {
	QA *QAResourceWithRawResponse
}

// ExtractionsResourceWithStreamingResponse is ExtractionsResource with streaming
// responses.
type ExtractionsResourceWithStreamingResponse struct {
	QA *QAResourceWithStreamingResponse
}

// QAResource extracts information from documents with an Isaacus extractive question
// answering model.
type QAResource struct {
	client                *Client
	WithRawResponse       *QAResourceWithRawResponse
	WithStreamingResponse *QAResourceWithStreamingResponse
}

// Create extracts information from documents with an Isaacus extractive question
// answering model (POST /extractions/qa).
func (r *QAResource) Create(ctx context.Context, params QACreateParams, opts ...RequestOption) (*AnswerExtractionResponse, error) {
	return createParsed[AnswerExtractionResponse](ctx, r.client, pathQA, params, opts)
}

// EnrichmentsResource enriches documents with an Isaacus enrichment model.
type EnrichmentsResource struct {
	client                *Client
	WithRawResponse       *EnrichmentsResourceWithRawResponse
	WithStreamingResponse *EnrichmentsResourceWithStreamingResponse
}

// Create enriches documents with an Isaacus enrichment model (POST /enrichments).
func (r *EnrichmentsResource) Create(ctx context.Context, params EnrichmentCreateParams, opts ...RequestOption) (*EnrichmentResponse, error) {
	return createParsed[EnrichmentResponse](ctx, r.client, pathEnrichments, params, opts)
}

// ClientWithRawResponse holds every resource with raw responses.
type ClientWithRawResponse struct {
	Embeddings      *EmbeddingsResourceWithRawResponse
	Classifications *ClassificationsResourceWithRawResponse
	Rerankings      *RerankingsResourceWithRawResponse
	Extractions     *ExtractionsResourceWithRawResponse
	Enrichments     *EnrichmentsResourceWithRawResponse
}

// ClientWithStreamingResponse holds every resource with streaming responses.
type ClientWithStreamingResponse struct {
	Embeddings      *EmbeddingsResourceWithStreamingResponse
	Classifications *ClassificationsResourceWithStreamingResponse
	Rerankings      *RerankingsResourceWithStreamingResponse
	Extractions     *ExtractionsResourceWithStreamingResponse
	Enrichments     *EnrichmentsResourceWithStreamingResponse
}

func (c *Client) addResources() {
	raw := &ClientWithRawResponse{
		Embeddings:      &EmbeddingsResourceWithRawResponse{c, pathEmbeddings},
		Classifications: &ClassificationsResourceWithRawResponse{&UniversalResourceWithRawResponse{c, pathUniversal}},
		Rerankings:      &RerankingsResourceWithRawResponse{c, pathRerankings},
		Extractions:     &ExtractionsResourceWithRawResponse{&QAResourceWithRawResponse{c, pathQA}},
		Enrichments:     &EnrichmentsResourceWithRawResponse{c, pathEnrichments},
	}
	streaming := &ClientWithStreamingResponse{
		Embeddings:      &EmbeddingsResourceWithStreamingResponse{c, pathEmbeddings},
		Classifications: &ClassificationsResourceWithStreamingResponse{&UniversalResourceWithStreamingResponse{c, pathUniversal}},
		Rerankings:      &RerankingsResourceWithStreamingResponse{c, pathRerankings},
		Extractions:     &ExtractionsResourceWithStreamingResponse{&QAResourceWithStreamingResponse{c, pathQA}},
		Enrichments:     &EnrichmentsResourceWithStreamingResponse{c, pathEnrichments},
	}
	c.WithRawResponse, c.WithStreamingResponse = raw, streaming
	c.Embeddings = &EmbeddingsResource{c, raw.Embeddings, streaming.Embeddings}
	c.Classifications = &ClassificationsResource{
		Universal:             &UniversalResource{c, raw.Classifications.Universal, streaming.Classifications.Universal},
		WithRawResponse:       raw.Classifications,
		WithStreamingResponse: streaming.Classifications,
	}
	c.Rerankings = &RerankingsResource{c, raw.Rerankings, streaming.Rerankings}
	c.Extractions = &ExtractionsResource{
		QA:                    &QAResource{c, raw.Extractions.QA, streaming.Extractions.QA},
		WithRawResponse:       raw.Extractions,
		WithStreamingResponse: streaming.Extractions,
	}
	c.Enrichments = &EnrichmentsResource{c, raw.Enrichments, streaming.Enrichments}
}

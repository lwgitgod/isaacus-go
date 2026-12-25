// Types translated from the isaacus Python package, version 0.24.0.

package isaacus

// RerankingCreateParams holds the parameters of a request.
type RerankingCreateParams struct {
	// The ID of the model to use for reranking, being either a
	// reranking model (https://docs.isaacus.com/models/introduction#reranking) or
	// universal classification model (https://docs.isaacus.com/models/introduction#universal-classification).
	//
	// Required.
	Model RerankingModel `json:"model"`

	// The query to evaluate the relevance of the texts to.
	//
	// The query must contain at least one non-whitespace character.
	//
	// Unlike the texts being reranked, the query cannot be so long that it exceeds the
	// maximum input length of the reranker.
	//
	// Required.
	Query string `json:"query"`

	// The texts to rerank.
	//
	// There must be at least one text.
	//
	// Each text must contain at least one non-whitespace character.
	//
	// Required.
	Texts []string `json:"texts"`

	// A whole number greater than or equal to 1.
	TopN Opt[int] `json:"top_n,omitzero"`

	// Whether the query should be interpreted as an
	// Isaacus Query Language (IQL) (https://docs.isaacus.com/iql) query, which is not
	// the case by default.
	//
	// If you allow untrusted users to construct their own queries, think carefully
	// before enabling IQL since queries can be crafted to consume an excessively large
	// amount of tokens.
	IsIQL Opt[bool] `json:"is_iql,omitzero"`

	// The method to use for producing an overall relevance score for a text that
	// exceeds the model's local context window and has, therefore, been split into
	// multiple chunks.
	//
	// `auto` is the default scoring method and is recommended for most use cases.
	// Currently, it is equivalent to `chunk_max`. In the future, it will automatically
	// select the best method based on the model and inputs.
	//
	// `chunk_max` uses the highest relevance score of all of a text's chunks.
	//
	// `chunk_avg` averages the relevance scores of all of a text's chunks.
	//
	// `chunk_min` uses the lowest relevance score of all of a text's chunks.
	ScoringMethod Opt[ScoringMethod] `json:"scoring_method,omitzero"`

	// Options for how to split text into smaller chunks.
	ChunkingOptions Opt[ChunkingOptions] `json:"chunking_options,omitzero"`
}

// ChunkingOptions: Options for how to split text into smaller chunks.
type ChunkingOptions struct {
	// A whole number greater than or equal to 1.
	Size Opt[int] `json:"size,omitzero"`

	// A number greater than or equal to 0 and less than 1.
	OverlapRatio Opt[float64] `json:"overlap_ratio,omitzero"`

	// A whole number greater than or equal to 0.
	OverlapTokens Opt[int] `json:"overlap_tokens,omitzero"`
}

// RerankingResult is part of an API response.
type RerankingResult struct {
	BaseModel

	// The index of the text in the input array of texts, starting from `0` (and,
	// therefore, ending at the number of texts minus `1`).
	Index int `json:"index"`

	// A score between `0` and `1`, inclusive, representing the relevance of the text
	// to the query.
	Score float64 `json:"score"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *RerankingResult) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m RerankingResult) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// RerankingUsage: Statistics about the usage of resources in the process of reranking the texts.
type RerankingUsage struct {
	BaseModel

	// The number of tokens inputted to the model.
	InputTokens int `json:"input_tokens"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *RerankingUsage) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m RerankingUsage) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// RerankingResponse is part of an API response.
type RerankingResponse struct {
	BaseModel

	// The texts reranked by relevance to the query, in order from highest to lowest
	// relevance score.
	Results []RerankingResult `json:"results"`

	// Statistics about the usage of resources in the process of reranking the texts.
	Usage RerankingUsage `json:"usage"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *RerankingResponse) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m RerankingResponse) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// RerankingModel holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type RerankingModel string

const (
	RerankingModelKanon2Reranker           RerankingModel = "kanon-2-reranker"
	RerankingModelKanonUniversalClassifier RerankingModel = "kanon-universal-classifier"
)

// IsKnown reports whether the value is one of the RerankingModel constants.
func (v RerankingModel) IsKnown() bool {
	switch v {
	case RerankingModelKanon2Reranker,
		RerankingModelKanonUniversalClassifier:
		return true
	}
	return false
}

// ScoringMethod holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type ScoringMethod string

const (
	ScoringMethodAuto     ScoringMethod = "auto"
	ScoringMethodChunkMax ScoringMethod = "chunk_max"
	ScoringMethodChunkAvg ScoringMethod = "chunk_avg"
	ScoringMethodChunkMin ScoringMethod = "chunk_min"
)

// IsKnown reports whether the value is one of the ScoringMethod constants.
func (v ScoringMethod) IsKnown() bool {
	switch v {
	case ScoringMethodAuto,
		ScoringMethodChunkMax,
		ScoringMethodChunkAvg,
		ScoringMethodChunkMin:
		return true
	}
	return false
}

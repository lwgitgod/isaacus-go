// Types translated from the isaacus Python package, version 0.24.0.

package isaacus

// EmbeddingCreateParams holds the parameters of a request.
type EmbeddingCreateParams struct {
	// The ID of the model (https://docs.isaacus.com/models#embedding) to use for
	// embedding.
	//
	// Required.
	Model EmbeddingModel `json:"model"`

	// The text or array of texts to embed.
	//
	// Each text must contain at least one non-whitespace character.
	//
	// No more than 128 texts can be embedded in a single request.
	//
	// Required.
	Texts TextInput `json:"texts"`

	// The task the embeddings will be used for.
	//
	// `retrieval/query` is meant for queries and statements, and `retrieval/document`
	// is meant for anything to be retrieved using query embeddings.
	//
	// If `null`, which is the default setting, embeddings will not be optimized for
	// any particular task.
	Task Opt[EmbeddingTask] `json:"task,omitzero"`

	// The strategy to employ when content exceeds the model's maximum input length.
	//
	// `drop_end`, which is the default setting, drops tokens from the end of the
	// content exceeding the limit.
	//
	// If `null`, an error will be raised if any content exceeds the model's maximum
	// input length.
	OverflowStrategy Opt[EmbeddingOverflowStrategy] `json:"overflow_strategy,omitzero"`

	// A whole number greater than or equal to 1.
	Dimensions Opt[int] `json:"dimensions,omitzero"`
}

// Embedding is part of an API response.
type Embedding struct {
	BaseModel

	// The position of the content in the input array of contents, starting from `0`
	// (and, therefore, ending at the number of contents minus `1`).
	Index int `json:"index"`

	// The embedding of the content represented as an array of floating point numbers.
	Embedding []float64 `json:"embedding"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Embedding) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Embedding) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// EmbeddingUsage: Statistics about the usage of resources in the process of embedding the inputs.
type EmbeddingUsage struct {
	BaseModel

	// The number of tokens inputted to the model.
	InputTokens int `json:"input_tokens"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *EmbeddingUsage) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m EmbeddingUsage) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// EmbeddingResponse is part of an API response.
type EmbeddingResponse struct {
	BaseModel

	// The embeddings of the inputs.
	Embeddings []Embedding `json:"embeddings"`

	// Statistics about the usage of resources in the process of embedding the inputs.
	Usage EmbeddingUsage `json:"usage"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *EmbeddingResponse) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m EmbeddingResponse) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// EmbeddingModel holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type EmbeddingModel string

const (
	EmbeddingModelKanon2Embedder  EmbeddingModel = "kanon-2-embedder"
	EmbeddingModelKanon25Embedder EmbeddingModel = "kanon-2.5-embedder"
)

// IsKnown reports whether the value is one of the EmbeddingModel constants.
func (v EmbeddingModel) IsKnown() bool {
	switch v {
	case EmbeddingModelKanon2Embedder,
		EmbeddingModelKanon25Embedder:
		return true
	}
	return false
}

// EmbeddingTask holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type EmbeddingTask string

const (
	EmbeddingTaskRetrievalQuery    EmbeddingTask = "retrieval/query"
	EmbeddingTaskRetrievalDocument EmbeddingTask = "retrieval/document"
)

// IsKnown reports whether the value is one of the EmbeddingTask constants.
func (v EmbeddingTask) IsKnown() bool {
	switch v {
	case EmbeddingTaskRetrievalQuery,
		EmbeddingTaskRetrievalDocument:
		return true
	}
	return false
}

// EmbeddingOverflowStrategy holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type EmbeddingOverflowStrategy string

const (
	EmbeddingOverflowStrategyDropEnd EmbeddingOverflowStrategy = "drop_end"
)

// IsKnown reports whether the value is one of the EmbeddingOverflowStrategy constants.
func (v EmbeddingOverflowStrategy) IsKnown() bool {
	switch v {
	case EmbeddingOverflowStrategyDropEnd:
		return true
	}
	return false
}

// Types translated from the isaacus Python package, version 0.24.0.

package isaacus

// UniversalCreateParams holds the parameters of a request.
type UniversalCreateParams struct {
	// The ID of the model (https://docs.isaacus.com/models#universal-classification)
	// to use for universal classification.
	//
	// Required.
	Model UniversalClassificationModel `json:"model"`

	// The Isaacus Query Language (IQL) (https://docs.isaacus.com/iql) query or, if
	// IQL is disabled, the statement, to evaluate the texts against.
	//
	// The query must contain at least one non-whitespace character.
	//
	// Unlike the texts being classified, the query cannot be so long that it exceeds
	// the maximum input length of the universal classifier.
	//
	// Required.
	Query string `json:"query"`

	// The texts to classify.
	//
	// Each text must contain at least one non-whitespace character.
	//
	// Required.
	Texts []string `json:"texts"`

	// Whether the query should be interpreted as an
	// IQL (https://docs.isaacus.com/iql) query or else as a statement.
	IsIQL Opt[bool] `json:"is_iql,omitzero"`

	// The method to use for producing an overall confidence score.
	//
	// `auto` is the default scoring method and is recommended for most use cases.
	// Currently, it is equivalent to `chunk_max`. In the future, it will automatically
	// select the best method based on the model and inputs.
	//
	// `chunk_max` uses the highest confidence score of all of the texts' chunks.
	//
	// `chunk_avg` averages the confidence scores of all of the texts' chunks.
	//
	// `chunk_min` uses the lowest confidence score of all of the texts' chunks.
	ScoringMethod Opt[ScoringMethod] `json:"scoring_method,omitzero"`

	// Options for how to split text into smaller chunks.
	ChunkingOptions Opt[ChunkingOptions] `json:"chunking_options,omitzero"`
}

// ClassificationChunk is part of an API response.
type ClassificationChunk struct {
	BaseModel

	// The original position of the chunk in the outputted list of chunks before
	// sorting, starting from `0` (and, therefore, ending at the number of chunks minus
	// `1`).
	Index int `json:"index"`

	// The index of the character in the original text where the chunk starts,
	// beginning from `0`.
	Start int `json:"start"`

	// The index of the character immediately after the last character of the chunk in
	// the original text, beginning from `0` (such that, in Python, the chunk is
	// equivalent to `text[start:end]`).
	End int `json:"end"`

	// The model's score of the likelihood that the query expressed about the chunk is
	// supported by the chunk.
	//
	// A score greater than `0.5` indicates that the chunk supports the query, while a
	// score less than `0.5` indicates that the chunk does not support the query.
	Score float64 `json:"score"`

	// The text of the chunk.
	Text string `json:"text"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *ClassificationChunk) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m ClassificationChunk) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Classification is part of an API response.
type Classification struct {
	BaseModel

	// The index of the text in the input array of texts, starting from `0` (and,
	// therefore, ending at the number of texts minus `1`).
	Index int `json:"index"`

	// A score of the likelihood that the query expressed about the text is supported
	// by the text.
	//
	// A score greater than `0.5` indicates that the text supports the query, while a
	// score less than `0.5` indicates that the text does not support the query.
	Score float64 `json:"score"`

	// The text as broken into chunks by
	// semchunk (https://github.com/isaacus-dev/semchunk), each chunk with its own
	// confidence score, ordered from highest to lowest score.
	//
	// If no chunking occurred, this will be `null`.
	Chunks []ClassificationChunk `json:"chunks,omitempty"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Classification) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m Classification) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// ClassificationUsage: Statistics about the usage of resources in the process of classifying the text.
type ClassificationUsage struct {
	BaseModel

	// The number of tokens inputted to the model.
	InputTokens int `json:"input_tokens"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *ClassificationUsage) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m ClassificationUsage) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// UniversalClassificationResponse is part of an API response.
type UniversalClassificationResponse struct {
	BaseModel

	// The classifications of the texts, by relevance to the query, in order from
	// highest to lowest confidence score.
	Classifications []Classification `json:"classifications"`

	// Statistics about the usage of resources in the process of classifying the text.
	Usage ClassificationUsage `json:"usage"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *UniversalClassificationResponse) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m UniversalClassificationResponse) MarshalJSON() ([]byte, error) {
	return marshalModel(m, m.BaseModel)
}

// UniversalClassificationModel holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type UniversalClassificationModel string

const (
	UniversalClassificationModelKanonUniversalClassifier UniversalClassificationModel = "kanon-universal-classifier"
)

// IsKnown reports whether the value is one of the UniversalClassificationModel constants.
func (v UniversalClassificationModel) IsKnown() bool {
	switch v {
	case UniversalClassificationModelKanonUniversalClassifier:
		return true
	}
	return false
}

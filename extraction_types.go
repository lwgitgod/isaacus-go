// Types translated from the isaacus Python package, version 0.24.0.

package isaacus

// QACreateParams holds the parameters of a request.
type QACreateParams struct {
	// The ID of the
	// model (https://docs.isaacus.com/models#extractive-question-answering) to use
	// for extractive question answering.
	//
	// Required.
	Model AnswerExtractionModel `json:"model"`

	// The query to extract the answer to.
	//
	// The query must contain at least one non-whitespace character.
	//
	// Unlike the texts from which the answer will be extracted, the query cannot be so
	// long that it exceeds the maximum input length of the model.
	//
	// Required.
	Query string `json:"query"`

	// The texts to search for the answer in and extract the answer from.
	//
	// There must be at least one text.
	//
	// Each text must contain at least one non-whitespace character.
	//
	// Required.
	Texts []string `json:"texts"`

	// Whether to, if the model's score of the likelihood that an answer can not be
	// extracted from a text is greater than the highest score of all possible answers,
	// still return the highest scoring answers for that text.
	//
	// If you have already determined that the texts answer the query, for example, by
	// using one of our classification or reranker models, then you should set this to
	// `true`.
	IgnoreInextractability Opt[bool] `json:"ignore_inextractability,omitzero"`

	// The number of highest scoring answers to return.
	//
	// If `null`, which is the default, all answers will be returned.
	TopK Opt[int] `json:"top_k,omitzero"`

	// Options for how to split text into smaller chunks.
	ChunkingOptions Opt[ChunkingOptions] `json:"chunking_options,omitzero"`
}

// ExtractionAnswer: An answer extracted from a text.
type ExtractionAnswer struct {
	BaseModel

	// The text of the answer.
	Text string `json:"text"`

	// The index of the first character of the answer in the text, starting from `0`
	// (and, therefore, ending at the number of characters in the text minus `1`).
	Start int `json:"start"`

	// The index of the character immediately after the last character of the answer in
	// the text, starting from `0` (such that, in Python, the answer is equivalent to
	// `text[start:end]`).
	End int `json:"end"`

	// A score between `0` and `1`, inclusive, representing the strength of the answer.
	Score float64 `json:"score"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *ExtractionAnswer) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m ExtractionAnswer) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Extraction: The result of extracting answers from a text.
type Extraction struct {
	BaseModel

	// The index of the text in the input array of texts that this result represents,
	// starting from `0` (and, therefore, ending at the number of texts minus `1`).
	Index int `json:"index"`

	// Answers extracted from the text, ordered from highest to lowest score.
	Answers []ExtractionAnswer `json:"answers"`

	// A score between `0` and `1`, inclusive, representing the likelihood that an
	// answer can not be extracted from the text.
	//
	// Where this score is greater than the highest score of all possible answers, the
	// text should be regarded as not having an extractable answer to the query. If
	// that is the case and `ignore_inextractability` is `false`, no answers will be
	// returned.
	InextractabilityScore float64 `json:"inextractability_score"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Extraction) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Extraction) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// ExtractionUsage: Statistics about the usage of resources in the process of extracting answers from the texts.
type ExtractionUsage struct {
	BaseModel

	// The number of tokens inputted to the model.
	InputTokens int `json:"input_tokens"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *ExtractionUsage) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m ExtractionUsage) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// AnswerExtractionResponse is part of an API response.
type AnswerExtractionResponse struct {
	BaseModel

	// The results of extracting answers from the texts, ordered from highest to lowest
	// answer confidence score (or else lowest to highest inextractability score if
	// there are no answers for a text).
	Extractions []Extraction `json:"extractions"`

	// Statistics about the usage of resources in the process of extracting answers
	// from the texts.
	Usage ExtractionUsage `json:"usage"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *AnswerExtractionResponse) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m AnswerExtractionResponse) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// AnswerExtractionModel holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type AnswerExtractionModel string

const (
	AnswerExtractionModelKanonAnswerExtractor AnswerExtractionModel = "kanon-answer-extractor"
)

// IsKnown reports whether the value is one of the AnswerExtractionModel constants.
func (v AnswerExtractionModel) IsKnown() bool {
	switch v {
	case AnswerExtractionModelKanonAnswerExtractor:
		return true
	}
	return false
}

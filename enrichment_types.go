// Types translated from the isaacus Python package, version 0.24.0.

package isaacus

// EnrichmentCreateParams holds the parameters of a request.
type EnrichmentCreateParams struct {
	// The ID of the model (https://docs.isaacus.com/models#enrichment) to use for
	// enrichment.
	//
	// Required.
	Model EnrichmentModel `json:"model"`

	// A text or array of texts to be enriched, each containing at least one
	// non-whitespace character.
	//
	// No more than 8 texts can be enriched in a single request.
	//
	// Required.
	Texts TextInput `json:"texts"`

	// The strategy for handling content exceeding the model's maximum input length.
	//
	// `auto`, which is the recommended setting, currently behaves the same as `chunk`,
	// which intelligently breaks the input up into smaller chunks and then stitches
	// the results back together into a single prediction. In the future `auto` may
	// implement even more sophisticated strategies for handling long contexts such as
	// leveraging chunk overlap and/or a specialized stitching model.
	//
	// `chunk` breaks the input up into smaller chunks that fit within the model's
	// context window and then intelligently merges the results into a single
	// prediction at the cost of a minor accuracy drop.
	//
	// `drop_end` drops tokens from the end of input exceeding the model's maximum
	// input length.
	//
	// `null`, which is the default setting, raises an error if the input exceeds the
	// model's maximum input length.
	OverflowStrategy Opt[EnrichmentOverflowStrategy] `json:"overflow_strategy,omitzero"`
}

// EnrichmentResult: An enriched document alongside its index in the input array of texts.
type EnrichmentResult struct {
	BaseModel

	// The index of this document in the input array of texts, starting at `0` (and,
	// therefore, ending at the number of inputs minus `1`).
	Index int `json:"index"`

	// The document enriched into version 1.0.0 of the
	// Isaacus Legal Document Graph Schema (ILDGS) (https://docs.isaacus.com/ildgs).
	//
	// All spans in an enriched document graph are indexed into the Unicode code point
	// space of a source document.
	//
	// The start and end indices of spans are zero-based (i.e., the first Unicode code
	// point in the document is at index 0) and half-open (i.e., the end index is
	// exclusive).
	//
	// All spans are globally laminar and well-nested similar to XML—it is impossible
	// for any two spans to partially overlap; they can only be disjoint, adjacent, or
	// wholly nested.
	//
	// Spans of the exact same type (e.g., segments) will never be duplicated.
	//
	// Spans cannot be empty and will never start or end at whitespace.
	//
	// When using programming languages other than Python (which uses zero-based,
	// half-open, Unicode code point-spaced string indexing), indices may need to be
	// translated accordingly (for example, JavaScript slices into UTF-16 code units
	// instead of Unicode code points).
	Document Document `json:"document"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *EnrichmentResult) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m EnrichmentResult) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// EnrichmentUsage: Statistics about the usage of resources in the process of enriching the input.
type EnrichmentUsage struct {
	BaseModel

	// The total number of tokens inputted to the model.
	InputTokens int `json:"input_tokens"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *EnrichmentUsage) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m EnrichmentUsage) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// EnrichmentResponse is part of an API response.
type EnrichmentResponse struct {
	BaseModel

	// The enriched documents alongside, and in order of, their indices in the input
	// array of texts.
	Results []EnrichmentResult `json:"results"`

	// Statistics about the usage of resources in the process of enriching the input.
	Usage EnrichmentUsage `json:"usage"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *EnrichmentResponse) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m EnrichmentResponse) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// EnrichmentModel holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type EnrichmentModel string

const (
	EnrichmentModelKanon2Enricher EnrichmentModel = "kanon-2-enricher"
)

// IsKnown reports whether the value is one of the EnrichmentModel constants.
func (v EnrichmentModel) IsKnown() bool {
	switch v {
	case EnrichmentModelKanon2Enricher:
		return true
	}
	return false
}

// EnrichmentOverflowStrategy holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type EnrichmentOverflowStrategy string

const (
	EnrichmentOverflowStrategyAuto    EnrichmentOverflowStrategy = "auto"
	EnrichmentOverflowStrategyDropEnd EnrichmentOverflowStrategy = "drop_end"
	EnrichmentOverflowStrategyChunk   EnrichmentOverflowStrategy = "chunk"
)

// IsKnown reports whether the value is one of the EnrichmentOverflowStrategy constants.
func (v EnrichmentOverflowStrategy) IsKnown() bool {
	switch v {
	case EnrichmentOverflowStrategyAuto,
		EnrichmentOverflowStrategyDropEnd,
		EnrichmentOverflowStrategyChunk:
		return true
	}
	return false
}

package isaacus

import (
	"bytes"
	"encoding/json"
)

// Omit, given as the value of a header, query parameter or extra body property,
// removes that entry from the request, including one set by default. It is the
// Python package's `omit`.
const Omit = "\x00isaacus-omit"

// Opt is an optional value that tells "not given" apart from an explicit null,
// as the Python package does with `omit` and `None`. The zero Opt is not given
// and is left out of the request. Use [Some] for a value and [Null] for null.
type Opt[T any] struct {
	value T
	state optState
}

type optState uint8

const (
	optOmitted optState = iota
	optNull
	optSet
)

// Some returns an Opt that holds v.
func Some[T any](v T) Opt[T] { return Opt[T]{value: v, state: optSet} }

// Null returns an Opt that is an explicit null.
func Null[T any]() Opt[T] { return Opt[T]{state: optNull} }

// Get returns the value, and whether there is one.
func (o Opt[T]) Get() (T, bool) { return o.value, o.state == optSet }

// IsNull reports whether the Opt is an explicit null.
func (o Opt[T]) IsNull() bool { return o.state == optNull }

// IsZero reports whether the Opt was not given.
func (o Opt[T]) IsZero() bool { return o.state == optOmitted }

// MarshalJSON implements [encoding/json.Marshaler].
func (o Opt[T]) MarshalJSON() ([]byte, error) {
	if o.state != optSet {
		return []byte("null"), nil
	}
	return encodeJSON(o.value)
}

// TextInput is one text or an array of texts. Make one with [Text] or [Texts].
type TextInput struct {
	single *string
	many   []string
}

// Text returns a TextInput sent as a single string.
func Text(text string) TextInput { return TextInput{single: &text} }

// Texts returns a TextInput sent as an array of strings.
func Texts(texts ...string) TextInput {
	if texts == nil {
		texts = []string{}
	}
	return TextInput{many: texts}
}

func (t TextInput) isMissing() bool { return t.single == nil && t.many == nil }

// MarshalJSON implements [encoding/json.Marshaler].
func (t TextInput) MarshalJSON() ([]byte, error) {
	if t.single != nil {
		return encodeJSON(*t.single)
	}
	return encodeJSON(t.many)
}

// encodeJSON is json.Marshal without the escaping of <, > and &.
func encodeJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

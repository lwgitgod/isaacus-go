package isaacus

import "unicode/utf8"

// Decode returns the part of text that the span covers. Text must be the full
// document text the span was made from. Start and End count Unicode code points,
// not bytes, so text[s.Start:s.End] is wrong for any text that is not plain ASCII.
func (s Span) Decode(text string) string { return sliceCodePoints(text, s.Start, s.End) }

// Decode returns the chunk's part of text, the full text that was classified.
func (c ClassificationChunk) Decode(text string) string { return sliceCodePoints(text, c.Start, c.End) }

// Decode returns the answer's part of text, the full text it was extracted from.
func (a ExtractionAnswer) Decode(text string) string { return sliceCodePoints(text, a.Start, a.End) }

func sliceCodePoints(text string, start, end int) string {
	if end <= start {
		return ""
	}
	from := skipCodePoints(text, start)
	rest := text[from:]
	return rest[:skipCodePoints(rest, end-max(start, 0))]
}

// skipCodePoints returns the byte offset of the nth code point, or len(text) if
// there are fewer.
func skipCodePoints(text string, n int) int {
	i := 0
	for ; n > 0 && i < len(text); n-- {
		_, size := utf8.DecodeRuneInString(text[i:])
		i += size
	}
	return i
}

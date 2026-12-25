// Types translated from the isaacus Python package, version 0.24.0.

package isaacus

// Document: The document enriched into version 1.0.0 of the Isaacus Legal Document Graph Schema (ILDGS) (https://docs.isaacus.com/ildgs).
//
// All spans in an enriched document graph are indexed into the Unicode code point space of a source document.
//
// The start and end indices of spans are zero-based (i.e., the first Unicode code point in the document is at index 0) and half-open (i.e., the end index is exclusive).
//
// All spans are globally laminar and well-nested similar to XML—it is impossible for any two spans to partially overlap; they can only be disjoint, adjacent, or wholly nested.
//
// Spans of the exact same type (e.g., segments) will never be duplicated.
//
// Spans cannot be empty and will never start or end at whitespace.
//
// When using programming languages other than Python (which uses zero-based, half-open, Unicode code point-spaced string indexing), indices may need to be translated accordingly (for example, JavaScript slices into UTF-16 code units instead of Unicode code points).
type Document struct {
	BaseModel

	// The text of the document.
	Text string `json:"text"`

	// Title is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Title *Span `json:"title,omitempty"`

	// Subtitle is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Subtitle *Span `json:"subtitle,omitempty"`

	// The type of the document, being one of `statute`, `regulation`, `decision`,
	// `contract`, or `other`.
	//
	// `statute` denotes primary legislation such as acts, bills, codes, and
	// constitutions.
	//
	// `regulation` denotes secondary legislation such as rules, statutory instruments,
	// and ordinances.
	//
	// `decision` denotes judicial or quasi-judicial decisions such as court judgments,
	// judicial opinions, and tribunal rulings.
	//
	// `contract` denotes contracts, covenants, and agreements.
	//
	// `other` is used for all other types of legal documents that do not fit into any
	// of the predefined types.
	Type DocumentType `json:"type"`

	// A jurisdiction code representing a country (via an initial country code) and,
	// optionally, a subdivision within that country (via a subsequent subdivision code
	// prefixed by a hyphen).
	//
	// All 249 ISO 3166-1 alpha-2 country codes are representable in addition to
	// special `INT` and `EU` codes for international and European Union law,
	// respectively.
	//
	// All 5,046 ISO 3166-2 codes are also representable in addition to a special `FED`
	// code for federal law.
	Jurisdiction *string `json:"jurisdiction,omitempty"`

	// An array of segments within the document representing structurally distinct
	// portions of its content.
	Segments []Segment `json:"segments"`

	// An array of cross-references within the document pointing to a single segment or
	// a span of segments.
	Crossreferences []Crossreference `json:"crossreferences"`

	// An array of locations identified in the document.
	Locations []Location `json:"locations"`

	// An array of legal persons identified in the document.
	Persons []Person `json:"persons"`

	// An array of email addresses identified in the document belonging to legal
	// persons.
	//
	// Email addresses mentioned in the document that are not attributable to legal
	// persons will not be extracted.
	Emails []Email `json:"emails"`

	// An array of websites identified in the document belonging to legal persons.
	//
	// Websites mentioned in the document that are not attributable to legal persons
	// will not be extracted.
	Websites []Website `json:"websites"`

	// An array of valid phone numbers identified in the document belonging to legal
	// persons.
	//
	// Phone numbers mentioned in the document that are not valid, possible, or
	// attributable to legal persons will not be extracted.
	PhoneNumbers []PhoneNumber `json:"phone_numbers"`

	// An array of identification numbers identified in the document belonging to legal
	// persons.
	//
	// Identification numbers mentioned in the document that are not attributable to
	// legal persons will not be extracted.
	IDNumbers []IDNumber `json:"id_numbers"`

	// An array of terms assigned definite meanings within the document.
	Terms []Term `json:"terms"`

	// An array of documents identified within the document.
	ExternalDocuments []ExternalDocument `json:"external_documents"`

	// An array of quotations within the document.
	Quotes []Quote `json:"quotes"`

	// An array of dates identified in the document belonging to one of the following
	// types: `creation`, `signature`, `effective`, `expiry`, `delivery`, `renewal`,
	// `payment`, `birth`, or `death`.
	//
	// Only full Gregorian dates (i.e., including a day, month, and year) between the
	// years 1000 and 9999 (inclusive) fitting into one of the supported date types are
	// extractable.
	Dates []Date `json:"dates"`

	// An array of spans within the document's text constituting headings.
	Headings []Span `json:"headings"`

	// An array of spans within the document's text constituting non-operative,
	// non-substantive 'junk' content such as headers, footers, page numbers, and OCR
	// artifacts.
	Junk []Span `json:"junk"`

	Version DocumentVersion `json:"version"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Document) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Document) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Span: A zero-based, half-open span into the Unicode code point space of input text.
//
// All spans are globally laminar and well-nested similar to XML—it is impossible for any two spans to partially overlap; they can only be disjoint, adjacent, or wholly nested. Spans of the exact same type (e.g., segments) will never be duplicated.
//
// A span cannot be empty and will never start or end at whitespace (though a span's `end` index, being an exclusive index, may obviously land on a whitespace character).
//
// Note that, when using programming languages other than Python (which uses zero-based, half-open, Unicode code point-spaced string indexing), indices may need to be translated accordingly (for example, JavaScript slices into UTF-16 code units instead of Unicode code points).
type Span struct {
	BaseModel

	// The zero-based start index of the half-open span of Unicode code points in the
	// input text.
	Start int `json:"start"`

	// The zero-based end index of the half-open span (i.e., the end is exclusive) of
	// Unicode code points in the input text.
	End int `json:"end"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Span) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Span) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Segment: A segment within the document representing a structurally distinct portion of the document's content.
type Segment struct {
	BaseModel

	// The unique identifier of the segment in the format `seg:{identifier}`.
	ID string `json:"id"`

	// The structural 'kind' of the segment, being one of `container`, `unit`, `item`,
	// or `figure`.
	//
	// A `container` is a structural or semantic grouping of content such as a chapter.
	// It can contain segments of any kind or none at all.
	//
	// A `unit` is a single syntactically independent unit of text such as a paragraph.
	// It can only contain `item`s and `figure`s.
	//
	// An `item` is a syntactically subordinate unit of text such as an item in a
	// run-in list. It can only contain other `item`s. Note that an `item` is
	// conceptually distinct from a list item—it is perfectly possible to encounter
	// list items that are syntactically independent of their surrounding items just as
	// it is possible to encounter dependent clauses that do not appear as part of a
	// list.
	//
	// A `figure` is a visually structured or tabular unit of content such as a
	// diagram, equation, or table. It cannot contain segments.
	Kind SegmentKind `json:"kind"`

	// The addressable 'type' of the segment within the document's referential scheme
	// and hierarchy, whether defined explicitly (e.g., by headings, such as
	// 'Section 2. Definitions'), implicitly (e.g., by way of reference, such as 'as
	// defined in Section 2'), or by convention (e.g., [42] in a judgment often denotes
	// a `paragraph`, independent provisions in statute are often `section`s, etc.). If
	// the type is not known or not applicable, it will be set to `null`.
	//
	// Note that, although many segment types may coincide with syntactic constructs,
	// they should be thought of purely as distinct formal citable units. Most
	// paragraphs (in the syntactic sense) will not have the `paragraph` type, for
	// example. That type is reserved for segments that would formally be cited as a
	// 'Paragraph' within the document's referential scheme.
	//
	// The following types are currently supported: `title`, `book`, `part`, `chapter`,
	// `subchapter`, `division`, `subdivision`, `subpart`, `subtitle`,
	// `table_of_contents`, `article`, `section`, `regulation`, `rule`, `clause`,
	// `paragraph`, `subarticle`, `subsection`, `subregulation`, `subrule`,
	// `subclause`, `subparagraph`, `item`, `subitem`, `point`, `indent`, `schedule`,
	// `annex`, `appendix`, `exhibit`, `recital`, `signature`, `note`, `figure`,
	// `table`, and `formula`.
	//
	// The `title`, `book`, `part`, `chapter`, `subchapter`, `division`, `subdivision`,
	// `subpart`, `subtitle`, and `table_of_contents` types are exclusive to the
	// `container` kind.
	//
	// The `figure` kind only supports the `figure`, `table`, and `formula` types, all
	// of which are exclusive to it.
	Type *SegmentType `json:"type,omitempty"`

	// The functional 'category' of the segment within the document, being one of
	// `front_matter`, `scope`, `main`, `annotation`, `back_matter`, or `other`.
	//
	// `front_matter` denotes non-operative contextualizing content occurring at the
	// start of a document such as a preamble or recitals.
	//
	// `scope` denotes operative content defining the application or interpretation of
	// a document such as definition sections and governing law clauses.
	//
	// `main` denotes operative, non-scopal content.
	//
	// `annotation` denotes non-operative annotative content providing explanatory or
	// referential information such as commentary, footnotes, and endnotes.
	//
	// `back_matter` denotes non-operative contextualizing content occurring at the end
	// of a document such as authority statements.
	//
	// `other` denotes content that does not fit into any of the other categories.
	Category SegmentCategory `json:"category"`

	// TypeName is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	TypeName *Span `json:"type_name,omitempty"`

	// Code is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Code *Span `json:"code,omitempty"`

	// Title is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Title *Span `json:"title,omitempty"`

	// A unique identifier for a segment in the format `seg:{identifier}`.
	Parent *string `json:"parent,omitempty"`

	// The unique identifiers of any segments having this segment as their immediate
	// parent.
	Children []string `json:"children"`

	// The level of the segment within the document's segment hierarchy starting from
	// `0` for root-level segments.
	Level int `json:"level"`

	// Span is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Span Span `json:"span"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Segment) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Segment) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Crossreference: A cross-reference within the document pointing to one or more segments.
type Crossreference struct {
	BaseModel

	// The unique identifier of the earliest segment in the span of segments being
	// cross-referenced with ties broken in favor of the least-nested (i.e., largest)
	// segment. If the cross-reference points to a single segment, `start` and `end`
	// will be identical.
	Start string `json:"start"`

	// The unique identifier of the latest segment in the span of segments being
	// cross-referenced with ties broken in favor of the least-nested (i.e., largest)
	// segment. If the cross-reference points to a single segment, `start` and `end`
	// will be identical.
	End string `json:"end"`

	// Span is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Span Span `json:"span"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Crossreference) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m Crossreference) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Location: A location identified within a document.
type Location struct {
	BaseModel

	// The unique identifier of the location in the format `loc:{identifier}`.
	ID string `json:"id"`

	// Name is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Name Span `json:"name"`

	// The type of the location, being one of `country`, `state`, `city`, `address`, or
	// `other`.
	Type LocationType `json:"type"`

	// A unique identifier for a location in the format `loc:{identifier}`.
	Parent *string `json:"parent,omitempty"`

	// The unique identifiers of any 'child' locations having this location as their
	// immediate parent.
	Children []string `json:"children"`

	// An array of one or more spans within the document's text where the location is
	// mentioned.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Location) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Location) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Person: A legal person identified in a document.
type Person struct {
	BaseModel

	// The unique identifier of the person in the format `per:{identifier}`.
	ID string `json:"id"`

	// Name is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Name Span `json:"name"`

	// The legal entity type of the person, being one of `natural`, `corporate`, or
	// `politic`.
	//
	// `natural` denotes a human being in their capacity as a natural legal person,
	// including when representing unincorporated entities such as partnerships and
	// trusts.
	//
	// `corporate` denotes a body corporate such as a company, incorporated
	// partnership, or statutory corporation.
	//
	// `politic` denotes a body politic, political entity, or part thereof such as a
	// court, state, government, or intergovernmental organization.
	Type PersonType `json:"type"`

	// The role of the person in relation to the subject of the document. Each
	// PersonRole constant documents one role.
	Role PersonRole `json:"role"`

	// A unique identifier for a legal person in the format `per:{identifier}`.
	Parent *string `json:"parent,omitempty"`

	// The unique identifiers of any persons having this person as their immediate
	// parent.
	Children []string `json:"children"`

	// A unique identifier for a location in the format `loc:{identifier}`.
	Residence *string `json:"residence,omitempty"`

	// An array of one or more spans within the document's text where the person is
	// mentioned.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Person) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Person) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Email: An email address identified in a document belonging to a legal person.
//
// If an email address was mentioned in the document but is not attributable to a legal person, it will not be extracted.
type Email struct {
	BaseModel

	// The normalized email address.
	Address string `json:"address"`

	// The unique identifier of the person that this email address belongs to.
	Person string `json:"person"`

	// An array of one or more spans within the document's text where the email address
	// is mentioned.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Email) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Email) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Website: A website identified in a document belonging to a legal person.
//
// If a website was mentioned in the document but is not attributable to a legal person, it will not be extracted.
type Website struct {
	BaseModel

	// The normalized URL of the website in the form `https://{host}/`.
	URL string `json:"url"`

	// The unique identifier of the person that this website belongs to.
	Person string `json:"person"`

	// An array of one or more spans within the document's text where the website is
	// mentioned (including paths and slugs which are not part of the website's
	// normalized URL).
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Website) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Website) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// PhoneNumber: A valid phone number identified in a document belonging to a legal person.
//
// If a phone number was mentioned in the document but is not valid, possible, or attributable to a legal person, it will not be extracted.
type PhoneNumber struct {
	BaseModel

	// The normalized phone number in E.123 international notation conforming with
	// local conventions on the use of spaces and hyphens as separators.
	Number string `json:"number"`

	// The unique identifier of the person that this phone number belongs to.
	Person string `json:"person"`

	// An array of one or more spans within the document's text where the phone number
	// is mentioned.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *PhoneNumber) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m PhoneNumber) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// IDNumber: An identification number mentioned in a document belonging to a legal person.
//
// If an identification number was mentioned in the document but is not attributable to a legal person, it will not be extracted.
type IDNumber struct {
	BaseModel

	// The identification number.
	Number string `json:"number"`

	// The unique identifier of the person that this identification number belongs to.
	Person string `json:"person"`

	// An array of one or more spans within the document's text where the
	// identification number is mentioned.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *IDNumber) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m IDNumber) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Term: A term assigned a definite meaning within a document.
type Term struct {
	BaseModel

	// The unique identifier of the term in the format `term:{identifier}`.
	ID string `json:"id"`

	// Name is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Name Span `json:"name"`

	// Meaning is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Meaning Span `json:"meaning"`

	// An array of spans within the document's text where the term is mentioned outside
	// of its definition.
	//
	// It is possible for the term to have no mentions if, outside of its definition,
	// it is never referred to in the document.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Term) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Term) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// ExternalDocument: A document identified within another document.
type ExternalDocument struct {
	BaseModel

	// The unique identifier of the external document in the format `exd:{identifier}`.
	ID string `json:"id"`

	// Name is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Name Span `json:"name"`

	// The type of the external document, being one of `statute`, `regulation`,
	// `decision`, `contract`, or `other`.
	//
	// `statute` denotes primary legislation such as acts, bills, codes, and
	// constitutions.
	//
	// `regulation` denotes secondary legislation such as rules, statutory instruments,
	// and ordinances.
	//
	// `decision` denotes judicial or quasi-judicial decisions such as court judgments,
	// judicial opinions, and tribunal rulings.
	//
	// `other` is used for all other types of legal documents that do not fit into any
	// of the predefined types.
	Type ExternalDocumentType `json:"type"`

	// A jurisdiction code representing a country (via an initial country code) and,
	// optionally, a subdivision within that country (via a subsequent subdivision code
	// prefixed by a hyphen).
	//
	// All 249 ISO 3166-1 alpha-2 country codes are representable in addition to
	// special `INT` and `EU` codes for international and European Union law,
	// respectively.
	//
	// All 5,046 ISO 3166-2 codes are also representable in addition to a special `FED`
	// code for federal law.
	Jurisdiction *string `json:"jurisdiction,omitempty"`

	// The sentiment of the document towards the external document, being one of
	// `positive`, `mixed`, `negative`, or `neutral`.
	//
	// `positive` indicates that the document expresses a favorable view of the
	// external document whether by endorsing or approving it.
	//
	// `mixed` indicates that the document expresses both favorable and unfavorable
	// views of the external document, for example, by affirming parts of it and
	// disapproving others.
	//
	// `negative` indicates that the document expresses an unfavorable view of the
	// external document whether by criticizing, repealing, overruling, or explicitly
	// contradicting it.
	//
	// `neutral` indicates that the document references the external document without
	// expressing any particular sentiment towards it.
	Reception ExternalDocumentReception `json:"reception"`

	// An array of one or more spans within the document's text where the external
	// document is mentioned by name, for example, 'the US Constitution' in 'the Second
	// Amendment to the US Constitution protects freedom of speech'.
	Mentions []Span `json:"mentions"`

	// An array of spans within the document's text where specific parts of the
	// external document are referenced, for example, 'Section 2' in 'as defined in
	// Section 2 of the US Constitution'.
	Pinpoints []Span `json:"pinpoints"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *ExternalDocument) UnmarshalJSON(data []byte) error {
	return unmarshalModel(data, m, &m.BaseModel)
}

// MarshalJSON implements [encoding/json.Marshaler].
func (m ExternalDocument) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Quote: A quotation within a document.
type Quote struct {
	BaseModel

	// A unique identifier for a segment in the format `seg:{identifier}`.
	SourceSegment *string `json:"source_segment,omitempty"`

	// A unique identifier for an external document in the format `exd:{identifier}`.
	SourceDocument *string `json:"source_document,omitempty"`

	// A unique identifier for a legal person in the format `per:{identifier}`.
	SourcePerson *string `json:"source_person,omitempty"`

	// Whether the quote is being used to amend or modify content, typically in other
	// documents.
	Amending bool `json:"amending"`

	// Span is a zero-based, half-open span into the Unicode code point space of the input
	// text. See [Span].
	Span Span `json:"span"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Quote) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Quote) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// Date: An array of dates identified in the document belonging to one of the following types: `creation`, `signature`, `effective`, `expiry`, `delivery`, `renewal`, `payment`, `birth`, or `death`.
//
// Only full Gregorian dates (i.e., including a day, month, and year) between the years 1000 and 9999 (inclusive) fitting into one of the supported date types are extractable.
type Date struct {
	BaseModel

	// The date in ISO 8601 format (YYYY-MM-DD).
	Value string `json:"value"`

	// The type of the date, being one of `creation`, `signature`, `effective`,
	// `expiry`, `delivery`, `renewal`, `payment`, `birth`, or `death`. If a date is
	// mentioned in a document that does not fit into a supported type, it will not be
	// extracted.
	//
	// `creation` denotes the date the document was created or last updated. There may
	// only be one `creation` date per document.
	//
	// `signature` denotes the date the document was signed.
	//
	// `effective` denotes the date when the document or a part thereof comes into
	// effect (e.g., commencement or enactment dates).
	//
	// `expiry` denotes the date when the document or a part thereof is no longer in
	// effect.
	//
	// `delivery` denotes the date when goods or services are to be delivered under the
	// document.
	//
	// `renewal` denotes the date when one or more of the document's terms are to be
	// renewed.
	//
	// `payment` denotes the date when payment is to be made under the document.
	//
	// `birth` denotes the birth date of a natural person or establishment (e.g.,
	// incorporation) date of a non-natural legal person identified in the document.
	// There can only be one `birth` date linked to a single person and all `birth`
	// dates must be linked to a person. A person's `birth` date will never be after
	// their `death` date.
	//
	// `death` denotes the death date of a natural person or dissolution date of a
	// non-natural legal person identified in the document. There can only be one
	// `death` date linked to a single person and all `death` dates must be linked to a
	// person. A person's `death` date will never be before their `birth` date.
	Type DateType `json:"type"`

	// A unique identifier for a legal person in the format `per:{identifier}`.
	Person *string `json:"person,omitempty"`

	// An array of one or more spans within the document's text where the date is
	// mentioned.
	Mentions []Span `json:"mentions"`
}

// UnmarshalJSON implements [encoding/json.Unmarshaler].
func (m *Date) UnmarshalJSON(data []byte) error { return unmarshalModel(data, m, &m.BaseModel) }

// MarshalJSON implements [encoding/json.Marshaler].
func (m Date) MarshalJSON() ([]byte, error) { return marshalModel(m, m.BaseModel) }

// DocumentType holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type DocumentType string

const (
	DocumentTypeStatute    DocumentType = "statute"
	DocumentTypeRegulation DocumentType = "regulation"
	DocumentTypeDecision   DocumentType = "decision"
	DocumentTypeContract   DocumentType = "contract"
	DocumentTypeOther      DocumentType = "other"
)

// IsKnown reports whether the value is one of the DocumentType constants.
func (v DocumentType) IsKnown() bool {
	switch v {
	case DocumentTypeStatute,
		DocumentTypeRegulation,
		DocumentTypeDecision,
		DocumentTypeContract,
		DocumentTypeOther:
		return true
	}
	return false
}

// DocumentVersion holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type DocumentVersion string

const (
	DocumentVersionV1 DocumentVersion = "ilgs@1"
)

// IsKnown reports whether the value is one of the DocumentVersion constants.
func (v DocumentVersion) IsKnown() bool {
	switch v {
	case DocumentVersionV1:
		return true
	}
	return false
}

// SegmentKind holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type SegmentKind string

const (
	SegmentKindContainer SegmentKind = "container"
	SegmentKindUnit      SegmentKind = "unit"
	SegmentKindItem      SegmentKind = "item"
	SegmentKindFigure    SegmentKind = "figure"
)

// IsKnown reports whether the value is one of the SegmentKind constants.
func (v SegmentKind) IsKnown() bool {
	switch v {
	case SegmentKindContainer,
		SegmentKindUnit,
		SegmentKindItem,
		SegmentKindFigure:
		return true
	}
	return false
}

// SegmentType holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type SegmentType string

const (
	SegmentTypeTitle           SegmentType = "title"
	SegmentTypeBook            SegmentType = "book"
	SegmentTypePart            SegmentType = "part"
	SegmentTypeChapter         SegmentType = "chapter"
	SegmentTypeSubchapter      SegmentType = "subchapter"
	SegmentTypeDivision        SegmentType = "division"
	SegmentTypeSubdivision     SegmentType = "subdivision"
	SegmentTypeSubpart         SegmentType = "subpart"
	SegmentTypeSubtitle        SegmentType = "subtitle"
	SegmentTypeTableOfContents SegmentType = "table_of_contents"
	SegmentTypeArticle         SegmentType = "article"
	SegmentTypeSection         SegmentType = "section"
	SegmentTypeRegulation      SegmentType = "regulation"
	SegmentTypeRule            SegmentType = "rule"
	SegmentTypeClause          SegmentType = "clause"
	SegmentTypeParagraph       SegmentType = "paragraph"
	SegmentTypeSubarticle      SegmentType = "subarticle"
	SegmentTypeSubsection      SegmentType = "subsection"
	SegmentTypeSubregulation   SegmentType = "subregulation"
	SegmentTypeSubrule         SegmentType = "subrule"
	SegmentTypeSubclause       SegmentType = "subclause"
	SegmentTypeSubparagraph    SegmentType = "subparagraph"
	SegmentTypeItem            SegmentType = "item"
	SegmentTypeSubitem         SegmentType = "subitem"
	SegmentTypePoint           SegmentType = "point"
	SegmentTypeIndent          SegmentType = "indent"
	SegmentTypeSchedule        SegmentType = "schedule"
	SegmentTypeAnnex           SegmentType = "annex"
	SegmentTypeAppendix        SegmentType = "appendix"
	SegmentTypeExhibit         SegmentType = "exhibit"
	SegmentTypeRecital         SegmentType = "recital"
	SegmentTypeSignature       SegmentType = "signature"
	SegmentTypeNote            SegmentType = "note"
	SegmentTypeFigure          SegmentType = "figure"
	SegmentTypeTable           SegmentType = "table"
	SegmentTypeFormula         SegmentType = "formula"
)

// IsKnown reports whether the value is one of the SegmentType constants.
func (v SegmentType) IsKnown() bool {
	switch v {
	case SegmentTypeTitle,
		SegmentTypeBook,
		SegmentTypePart,
		SegmentTypeChapter,
		SegmentTypeSubchapter,
		SegmentTypeDivision,
		SegmentTypeSubdivision,
		SegmentTypeSubpart,
		SegmentTypeSubtitle,
		SegmentTypeTableOfContents,
		SegmentTypeArticle,
		SegmentTypeSection,
		SegmentTypeRegulation,
		SegmentTypeRule,
		SegmentTypeClause,
		SegmentTypeParagraph,
		SegmentTypeSubarticle,
		SegmentTypeSubsection,
		SegmentTypeSubregulation,
		SegmentTypeSubrule,
		SegmentTypeSubclause,
		SegmentTypeSubparagraph,
		SegmentTypeItem,
		SegmentTypeSubitem,
		SegmentTypePoint,
		SegmentTypeIndent,
		SegmentTypeSchedule,
		SegmentTypeAnnex,
		SegmentTypeAppendix,
		SegmentTypeExhibit,
		SegmentTypeRecital,
		SegmentTypeSignature,
		SegmentTypeNote,
		SegmentTypeFigure,
		SegmentTypeTable,
		SegmentTypeFormula:
		return true
	}
	return false
}

// SegmentCategory holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type SegmentCategory string

const (
	SegmentCategoryFrontMatter SegmentCategory = "front_matter"
	SegmentCategoryScope       SegmentCategory = "scope"
	SegmentCategoryMain        SegmentCategory = "main"
	SegmentCategoryAnnotation  SegmentCategory = "annotation"
	SegmentCategoryBackMatter  SegmentCategory = "back_matter"
	SegmentCategoryOther       SegmentCategory = "other"
)

// IsKnown reports whether the value is one of the SegmentCategory constants.
func (v SegmentCategory) IsKnown() bool {
	switch v {
	case SegmentCategoryFrontMatter,
		SegmentCategoryScope,
		SegmentCategoryMain,
		SegmentCategoryAnnotation,
		SegmentCategoryBackMatter,
		SegmentCategoryOther:
		return true
	}
	return false
}

// LocationType holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type LocationType string

const (
	LocationTypeCountry LocationType = "country"
	LocationTypeState   LocationType = "state"
	LocationTypeCity    LocationType = "city"
	LocationTypeAddress LocationType = "address"
	LocationTypeOther   LocationType = "other"
)

// IsKnown reports whether the value is one of the LocationType constants.
func (v LocationType) IsKnown() bool {
	switch v {
	case LocationTypeCountry,
		LocationTypeState,
		LocationTypeCity,
		LocationTypeAddress,
		LocationTypeOther:
		return true
	}
	return false
}

// PersonType holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type PersonType string

const (
	PersonTypeNatural   PersonType = "natural"
	PersonTypeCorporate PersonType = "corporate"
	PersonTypePolitic   PersonType = "politic"
)

// IsKnown reports whether the value is one of the PersonType constants.
func (v PersonType) IsKnown() bool {
	switch v {
	case PersonTypeNatural,
		PersonTypeCorporate,
		PersonTypePolitic:
		return true
	}
	return false
}

// PersonRole holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type PersonRole string

const (
	// A party initiating the case that is the subject of the document.
	PersonRolePlaintiff PersonRole = "plaintiff"
	// A party initiating the petition that is the subject of the document.
	PersonRolePetitioner PersonRole = "petitioner"
	// A party initiating the application that is the subject of the document.
	PersonRoleApplicant PersonRole = "applicant"
	// A party appealing the decision that is the subject of the document.
	PersonRoleAppellant PersonRole = "appellant"
	// A party responding to the appeal that is the subject of the document if they are
	// explicitly referred to as an 'appellee'.
	PersonRoleAppellee PersonRole = "appellee"
	// A party making a claim in the case that is the subject of the document.
	PersonRoleClaimant PersonRole = "claimant"
	// A party making a complaint in the case that is the subject of the document.
	PersonRoleComplainant PersonRole = "complainant"
	// A party defending against the case that is the subject of the document.
	PersonRoleDefendant PersonRole = "defendant"
	// A party responding to the petition, appeal, or application that is the subject of the
	// document.
	PersonRoleRespondent PersonRole = "respondent"
	// An authority (e.g., judge, tribunal, court) that made a prior decision in the case
	// that is the subject of the document. Both individual judges and courts should be
	// annotated with this role where applicable. This is not to be used for authorities
	// cited as precedent, only for those that made prior decisions in the same case.
	PersonRolePriorAuthority PersonRole = "prior_authority"
	// A lawyer prosecuting the case that is the subject of the document.
	PersonRoleProsecutor PersonRole = "prosecutor"
	// A lawyer defending the case that is the subject of the document.
	PersonRoleDefenseCounsel PersonRole = "defense_counsel"
	// A party filing an amicus curiae brief in the case that is the subject of the document.
	PersonRoleAmicus PersonRole = "amicus"
	// A party attempting to or that has intervened in the case that is the subject of the
	// document.
	PersonRoleIntervener PersonRole = "intervener"
	// A party borrowing money or other assets under the agreement that is the subject of the
	// document, including 'mortgagors' and 'debtors'.
	PersonRoleBorrower PersonRole = "borrower"
	// A party lending money or other assets under the agreement that is the subject of the
	// document, including 'mortgagees' and 'creditors'.
	PersonRoleLender PersonRole = "lender"
	// A party guaranteeing obligations under the agreement that is the subject of the
	// document, including 'sureties'.
	PersonRoleGuarantor PersonRole = "guarantor"
	// A party leasing goods or services under the agreement that is the subject of the
	// document, including 'tenants'.
	PersonRoleLessee PersonRole = "lessee"
	// A party leasing goods or services under the agreement that is the subject of the
	// document, including 'landlords'.
	PersonRoleLessor PersonRole = "lessor"
	// A party employing personnel under the agreement that is the subject of the document.
	PersonRoleEmployer PersonRole = "employer"
	// A party employed under the agreement that is the subject of the document.
	PersonRoleEmployee PersonRole = "employee"
	// A party licensing intellectual property or other rights under the agreement that are
	// the subject of the document.
	PersonRoleLicensor PersonRole = "licensor"
	// A party licensed to use intellectual property or other rights under the agreement that
	// are the subject of the document.
	PersonRoleLicensee PersonRole = "licensee"
	// A party granting a franchise under the agreement that is the subject of the document.
	PersonRoleFranchisor PersonRole = "franchisor"
	// A party granted a franchise under the agreement that is the subject of the document.
	PersonRoleFranchisee PersonRole = "franchisee"
	// A party purchasing goods or services under the agreement that is the subject of the
	// document, including 'purchasers', 'customers', and 'clients'.
	PersonRoleBuyer PersonRole = "buyer"
	// A party selling or providing goods or services under the agreement that is the subject
	// of the document, including 'Vendors', 'Suppliers', and 'Service Providers' (where such
	// parties are actually providing goods or services under the agreement).
	PersonRoleSeller PersonRole = "seller"
	// A party contracted to perform work or services under the agreement that is the subject
	// of the document, including 'consultants'.
	PersonRoleContractor PersonRole = "contractor"
	// A party holding shares or equity under the agreement that is the subject of the
	// document.
	PersonRoleShareholder PersonRole = "shareholder"
	// A party participating in a joint venture under the agreement that is the subject of
	// the document.
	PersonRoleJointVenturer PersonRole = "joint_venturer"
	// A party investing money or assets under the agreement that is the subject of the
	// document.
	PersonRoleInvestor PersonRole = "investor"
	// A party providing insurance under the agreement that is the subject of the document.
	PersonRoleInsurer PersonRole = "insurer"
	// A party insured under the agreement that is the subject of the document.
	PersonRoleInsured PersonRole = "insured"
	// An authority (e.g., legislature, regulator, Minister/Secretary, President/Prime
	// Minister, tribunal, court, judge) giving legal effect to or authorizing the document.
	// All relevant individuals and bodies should be annotated with this role where
	// applicable.
	PersonRoleEnactingAuthority PersonRole = "enacting_authority"
	// An authority (e.g., government agency, regulator, Minister/Secretary, President/Prime
	// Minister, tribunal, court) empowered by the document to carry out functions or duties.
	PersonRoleEmpoweredAuthority PersonRole = "empowered_authority"
	// A party establishing the trust that is the subject of the document.
	PersonRoleSettlor PersonRole = "settlor"
	// A party managing the trust that is the subject of the document.
	PersonRoleTrustee PersonRole = "trustee"
	// A party benefiting from the trust that is the subject of the document.
	PersonRoleBeneficiary PersonRole = "beneficiary"
	// A person participating in the debate that is the subject of the document.
	PersonRoleDebater PersonRole = "debater"
	// A director or other officer of a corporate legal person mentioned in the document.
	PersonRoleDirector PersonRole = "director"
	// The jurisdiction whose laws govern the document.
	PersonRoleGoverningJurisdiction PersonRole = "governing_jurisdiction"
	// A clerk, notary, or other official certifying, witnessing, filing, recording,
	// registering, or otherwise administering the document.
	PersonRoleClerk PersonRole = "clerk"
	// A witness witnessing the signing of the document, or whose testimony is part of the
	// case that is the subject of the document.
	PersonRoleWitness PersonRole = "witness"
	// A party to the case, agreement, legislation, or regulation that is the subject of the
	// document that does not fit into any of the other roles.
	PersonRoleOther PersonRole = "other"
	// A legal person mentioned in the document that is not a party to the case, agreement,
	// legislation, or regulation that is the subject of the document.
	PersonRoleNonParty PersonRole = "non_party"
)

// IsKnown reports whether the value is one of the PersonRole constants.
func (v PersonRole) IsKnown() bool {
	switch v {
	case PersonRolePlaintiff,
		PersonRolePetitioner,
		PersonRoleApplicant,
		PersonRoleAppellant,
		PersonRoleAppellee,
		PersonRoleClaimant,
		PersonRoleComplainant,
		PersonRoleDefendant,
		PersonRoleRespondent,
		PersonRolePriorAuthority,
		PersonRoleProsecutor,
		PersonRoleDefenseCounsel,
		PersonRoleAmicus,
		PersonRoleIntervener,
		PersonRoleBorrower,
		PersonRoleLender,
		PersonRoleGuarantor,
		PersonRoleLessee,
		PersonRoleLessor,
		PersonRoleEmployer,
		PersonRoleEmployee,
		PersonRoleLicensor,
		PersonRoleLicensee,
		PersonRoleFranchisor,
		PersonRoleFranchisee,
		PersonRoleBuyer,
		PersonRoleSeller,
		PersonRoleContractor,
		PersonRoleShareholder,
		PersonRoleJointVenturer,
		PersonRoleInvestor,
		PersonRoleInsurer,
		PersonRoleInsured,
		PersonRoleEnactingAuthority,
		PersonRoleEmpoweredAuthority,
		PersonRoleSettlor,
		PersonRoleTrustee,
		PersonRoleBeneficiary,
		PersonRoleDebater,
		PersonRoleDirector,
		PersonRoleGoverningJurisdiction,
		PersonRoleClerk,
		PersonRoleWitness,
		PersonRoleOther,
		PersonRoleNonParty:
		return true
	}
	return false
}

// ExternalDocumentType holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type ExternalDocumentType string

const (
	ExternalDocumentTypeStatute    ExternalDocumentType = "statute"
	ExternalDocumentTypeRegulation ExternalDocumentType = "regulation"
	ExternalDocumentTypeDecision   ExternalDocumentType = "decision"
	ExternalDocumentTypeContract   ExternalDocumentType = "contract"
	ExternalDocumentTypeOther      ExternalDocumentType = "other"
)

// IsKnown reports whether the value is one of the ExternalDocumentType constants.
func (v ExternalDocumentType) IsKnown() bool {
	switch v {
	case ExternalDocumentTypeStatute,
		ExternalDocumentTypeRegulation,
		ExternalDocumentTypeDecision,
		ExternalDocumentTypeContract,
		ExternalDocumentTypeOther:
		return true
	}
	return false
}

// ExternalDocumentReception holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type ExternalDocumentReception string

const (
	ExternalDocumentReceptionPositive ExternalDocumentReception = "positive"
	ExternalDocumentReceptionMixed    ExternalDocumentReception = "mixed"
	ExternalDocumentReceptionNegative ExternalDocumentReception = "negative"
	ExternalDocumentReceptionNeutral  ExternalDocumentReception = "neutral"
)

// IsKnown reports whether the value is one of the ExternalDocumentReception constants.
func (v ExternalDocumentReception) IsKnown() bool {
	switch v {
	case ExternalDocumentReceptionPositive,
		ExternalDocumentReceptionMixed,
		ExternalDocumentReceptionNegative,
		ExternalDocumentReceptionNeutral:
		return true
	}
	return false
}

// DateType holds one of the constants below. A value the API adds later is kept
// as received; IsKnown reports whether this version of the package knows it.
type DateType string

const (
	DateTypeCreation  DateType = "creation"
	DateTypeSignature DateType = "signature"
	DateTypeEffective DateType = "effective"
	DateTypeExpiry    DateType = "expiry"
	DateTypeDelivery  DateType = "delivery"
	DateTypeRenewal   DateType = "renewal"
	DateTypePayment   DateType = "payment"
	DateTypeBirth     DateType = "birth"
	DateTypeDeath     DateType = "death"
)

// IsKnown reports whether the value is one of the DateType constants.
func (v DateType) IsKnown() bool {
	switch v {
	case DateTypeCreation,
		DateTypeSignature,
		DateTypeEffective,
		DateTypeExpiry,
		DateTypeDelivery,
		DateTypeRenewal,
		DateTypePayment,
		DateTypeBirth,
		DateTypeDeath:
		return true
	}
	return false
}

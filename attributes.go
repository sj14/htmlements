package htmlements

import "errors"

var (
	ErrAttributeName      = errors.New("htmlements: invalid extension attribute name")
	ErrDuplicateAttribute = errors.New("htmlements: duplicate attribute")
	ErrUnsafeURL          = errors.New("htmlements: expected a relative or HTTP(S) URL")
)

// Attributes supplies additional attributes to an element's Ext field.
// Implementations should use fixed attribute names and URL for URL-valued fields.
type Attributes interface {
	WriteAttributes(AttributeWriter) error
}

// AttributeWriter accepts lowercase, hyphenated extension names. Add and URL
// omit empty values, Value preserves them. HTML accepts additional plain HTML
// attributes, including empty values, on HTML elements only. Validation errors
// are returned by Render before the element is written. Do not retain the writer.
type AttributeWriter interface {
	Add(name, value string)
	Value(name, value string)
	URL(name, value string)
	Flag(name string, enabled bool)
	HTML(name, value string)
}

type attributes []Attributes

// Attrs combines extensions in order. Nil entries are ignored.
func Attrs(parts ...Attributes) Attributes { return attributes(parts) }

func (parts attributes) WriteAttributes(w AttributeWriter) error {
	for _, part := range parts {
		if part != nil {
			if err := part.WriteAttributes(w); err != nil {
				return err
			}
		}
	}
	return nil
}

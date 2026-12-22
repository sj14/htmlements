package markup

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"maps"
	"net/url"
	"slices"
	"strings"

	m "github.com/sj14/htmlements"
)

var (
	ErrUnsafeURL = m.ErrUnsafeURL
	ErrDataName  = errors.New("html: invalid or reserved data attribute name")
)

// Data holds data-* attributes keyed by lowercase suffix, e.g. "sound-id".
type Data map[string]string

// Aria groups optional ARIA attributes. Empty strings omit the attribute.
type Aria struct {
	Label, Live, Hidden, Current, Pressed string
}

func (b *Builder) Aria(a *Aria) {
	if a == nil {
		return
	}
	b.Add("aria-label", a.Label)
	b.Add("aria-live", a.Live)
	b.Add("aria-hidden", a.Hidden)
	b.Add("aria-current", a.Current)
	b.Add("aria-pressed", a.Pressed)
}

type Builder struct {
	tag    string
	svg    bool
	buf    strings.Builder
	err    error
	shared *extendedTag
}

// Only tags with extensions need a buffer shared with an external writer
// and duplicate checks across native and extension attributes.
type extendedTag struct {
	buf      strings.Builder
	names    [8]string
	count    int
	overflow map[string]bool
}

func NewSVGBuilder(tag string, ext m.Attributes) Builder {
	b := NewBuilder(tag, ext)
	b.svg = true
	return b
}

func NewBuilder(tag string, ext m.Attributes) Builder {
	b := Builder{tag: tag}
	if ext != nil {
		b.shared = new(extendedTag)
	}
	return b
}

func (b *Builder) buffer() *strings.Builder {
	if b.shared != nil {
		return &b.shared.buf
	}
	return &b.buf
}

func (b *Builder) start(attributeLen int) *strings.Builder {
	buf := b.buffer()
	if buf.Len() == 0 {
		size := len(b.tag) + attributeLen
		if b.shared != nil {
			// Leave room for a typical set of HTMX attributes (URL, target, swap).
			size += 96
		}
		buf.Grow(size)
		buf.WriteString(strings.TrimSuffix(b.tag, ">"))
	}
	return buf
}

func (b *Builder) record(name string) {
	tag := b.shared
	if tag == nil {
		return
	}
	// Most tags fit in the inline list. Bound the scan for larger forms
	// and data sets by keeping only the additional names in a map.
	if slices.Contains(tag.names[:tag.count], name) || tag.overflow[name] {
		b.err = fmt.Errorf("%w: %s", m.ErrDuplicateAttribute, name)
		return
	}
	if tag.count < len(tag.names) {
		tag.names[tag.count] = name
		tag.count++
		return
	}
	if tag.overflow == nil {
		tag.overflow = make(map[string]bool)
	}
	tag.overflow[name] = true
}

func (b *Builder) Value(name, value string) {
	b.record(name)
	escaped := html.EscapeString(value)
	buf := b.start(len(name) + len(escaped) + len(` =""`))
	buf.WriteByte(' ')
	buf.WriteString(name)
	buf.WriteString(`="`)
	buf.WriteString(escaped)
	buf.WriteByte('"')
}

func (b *Builder) Add(name, value string) {
	if value != "" {
		b.Value(name, value)
	}
}

func (b *Builder) Flag(name string, enabled bool) {
	if enabled {
		b.record(name)
		buf := b.start(1 + len(name))
		buf.WriteByte(' ')
		buf.WriteString(name)
	}
}

func Optional[T int | uint | string | bool](b *Builder, name string, value *T) {
	if value != nil {
		b.Value(name, fmt.Sprint(*value))
	}
}

func (b *Builder) URL(name, value string) {
	if value == "" {
		return
	}
	if simpleLocalURL(value) {
		b.Value(name, value)
		return
	}
	u, err := url.Parse(value)
	if err != nil || strings.TrimSpace(value) != value ||
		(u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		b.err = ErrUnsafeURL
		return
	}
	b.Value(name, value)
}

// A fragment or a single-slash path with only unreserved ASCII and
// slashes has no scheme, authority or escapes to parse. Fall back to
// net/url for everything else, including queries and percent encoding.
func simpleLocalURL(value string) bool {
	if !strings.HasPrefix(value, "#") && (!strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//")) {
		return false
	}
	for i := 1; i < len(value); i++ {
		c := value[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '/' || c == '-' || c == '.' || c == '_' || c == '~') {
			return false
		}
	}
	return true
}

// ImageURL accepts application-encoded PNGs only in image source fields.
// Check the media type, base64 and PNG signature without decoding pixels.
func (b *Builder) ImageURL(name, value string) {
	payload, ok := strings.CutPrefix(value, "data:image/png;base64,")
	if !ok {
		b.URL(name, value)
		return
	}
	data, err := base64.StdEncoding.Strict().DecodeString(payload)
	if err != nil || !bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")) {
		b.err = ErrUnsafeURL
		return
	}
	b.Value(name, value)
}

func validName(name string) bool {
	if name == "" {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func validDataName(name string) bool {
	return validName(name) && !strings.HasPrefix(name, "hx-") && !strings.HasPrefix(name, "sse-")
}

func (b *Builder) Data(data Data) {
	if len(data) > 0 {
		for _, name := range slices.Sorted(maps.Keys(data)) {
			if !validDataName(name) {
				b.err = ErrDataName
				return
			}
			b.Value("data-"+name, data[name])
		}
	}
}

func (b *Builder) Open(ext m.Attributes) (Text, error) {
	if b.err != nil {
		return "", b.err
	}
	if ext != nil {
		// Isolate extension calls so plain elements keep a stack-local builder.
		extra := extensionWriter{b: Builder{shared: b.shared, tag: b.tag, svg: b.svg}}
		if err := ext.WriteAttributes(&extra); err != nil {
			return "", err
		}
		if extra.b.err != nil {
			return "", extra.b.err
		}
	}
	buf := b.buffer()
	if buf.Len() == 0 {
		return Text(b.tag), nil
	}
	buf.WriteByte('>')
	return Text(buf.String()), nil
}

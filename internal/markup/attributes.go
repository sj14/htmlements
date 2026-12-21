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
	tag  string
	svg  bool
	buf  strings.Builder
	err  error
	seen map[string]bool
}

func NewSVGBuilder(tag string, ext m.Attributes) Builder {
	b := NewBuilder(tag, ext)
	b.svg = true
	return b
}

func NewBuilder(tag string, ext m.Attributes) Builder {
	b := Builder{tag: tag}
	if ext != nil {
		b.seen = make(map[string]bool)
	}
	return b
}

// Keep attribute-free tags allocation-free. On the first attribute, reserve
// space for the whole tag including its closing bracket.
func (b *Builder) start(attributeLen int) {
	if b.buf.Len() == 0 && b.tag != "" {
		b.buf.Grow(len(b.tag) + attributeLen)
		b.buf.WriteString(strings.TrimSuffix(b.tag, ">"))
	}
}

func (b *Builder) record(name string) {
	if b.seen == nil {
		return
	}
	if b.seen[name] {
		b.err = fmt.Errorf("%w: %s", m.ErrDuplicateAttribute, name)
	}
	b.seen[name] = true
}

func (b *Builder) Value(name, value string) {
	b.record(name)
	escaped := html.EscapeString(value)
	b.start(len(name) + len(escaped) + len(` =""`))
	b.buf.WriteByte(' ')
	b.buf.WriteString(name)
	b.buf.WriteString(`="`)
	b.buf.WriteString(escaped)
	b.buf.WriteByte('"')
}

func (b *Builder) Add(name, value string) {
	if value != "" {
		b.Value(name, value)
	}
}

func (b *Builder) Flag(name string, enabled bool) {
	if enabled {
		b.record(name)
		b.start(1 + len(name))
		b.buf.WriteByte(' ')
		b.buf.WriteString(name)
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
	u, err := url.Parse(value)
	if err != nil || strings.TrimSpace(value) != value ||
		(u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		b.err = ErrUnsafeURL
		return
	}
	b.Value(name, value)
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
		extra := extensionWriter{b: Builder{seen: b.seen, svg: b.svg}}
		if err := ext.WriteAttributes(&extra); err != nil {
			return "", err
		}
		if extra.b.err != nil {
			return "", extra.b.err
		}
		if extra.b.buf.Len() > 0 {
			b.start(extra.b.buf.Len())
			b.buf.WriteString(extra.b.buf.String())
		}
	}
	if b.buf.Len() == 0 {
		return Text(b.tag), nil
	}
	b.buf.WriteByte('>')
	return Text(b.buf.String()), nil
}

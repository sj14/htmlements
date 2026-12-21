package htmlements_test

import (
	"errors"
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

// An independent extension needs only the public writer.
type widget struct {
	label    string
	endpoint string
}

func (a widget) WriteAttributes(w m.AttributeWriter) error {
	w.Value("widget-label", a.label)
	w.URL("widget-source", a.endpoint)
	w.Flag("widget-ready", true)
	return nil
}

func TestThirdPartyExtension(t *testing.T) {
	ext := m.Attrs(widget{`a"b`, "/a?b&c"}, htmx.Attrs{Swap: htmx.OuterHTML})
	view := h.Div{Ext: ext}.With(svg.SVG{Ext: ext})
	var out strings.Builder
	if err := view.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	attrs := ` widget-label="a&#34;b" widget-source="/a?b&amp;c" widget-ready hx-swap="outerHTML"`
	if out.String() != `<div`+attrs+`><svg`+attrs+`></svg></div>` {
		t.Fatal(out.String())
	}
}

type extensionFunc func(m.AttributeWriter) error

func (f extensionFunc) WriteAttributes(w m.AttributeWriter) error { return f(w) }

func TestExtensionErrorsBeforeOpeningTag(t *testing.T) {
	failed := errors.New("extension failed")
	attr := func(name string) m.Attributes {
		return extensionFunc(func(w m.AttributeWriter) error {
			w.Value(name, "value")
			return nil
		})
	}
	for _, tc := range []struct {
		ext  m.Attributes
		want error
	}{
		{attr(`x-a" onclick`), m.ErrAttributeName},
		{attr("onclick"), m.ErrAttributeName},
		{attr("href"), m.ErrAttributeName},
		{attr("data-hx-get"), m.ErrAttributeName},
		{attr("aria-label"), m.ErrDuplicateAttribute},
		{attr("data-sound"), m.ErrDuplicateAttribute},
		{m.Attrs(widget{}, attr("widget-ready")), m.ErrDuplicateAttribute},
		{widget{endpoint: "javascript:x"}, m.ErrUnsafeURL},
		{extensionFunc(func(w m.AttributeWriter) error {
			w.Add("x-name", "ignored")
			return failed
		}), failed},
	} {
		view := h.Div{AriaLabel: "label", Data: h.Data{"sound": "on"}, Ext: tc.ext}
		var out strings.Builder
		err := view.Render(t.Context(), &out)
		if !errors.Is(err, tc.want) || out.Len() != 0 {
			t.Errorf("got %q, %v; want no output and %v", out.String(), err, tc.want)
		}
	}
}

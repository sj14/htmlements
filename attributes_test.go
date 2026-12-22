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

func TestInlineEvents(t *testing.T) {
	const submit = `return confirm(this.dataset.confirm)`
	view := m.Fragment(
		h.Form{Data: h.Data{"confirm": `A & "B"`}, On: &h.Events{Submit: submit}}.With(
			h.Select{On: &h.Events{Change: "this.form.submit()"}},
		),
		svg.SVG{On: &svg.Events{Click: `if (event.x < 10 && this.id == "a") mark()`}},
		h.Div{On: &h.Events{}},
	)
	var out strings.Builder
	if err := view.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<form data-confirm="A &amp; &#34;B&#34;" onsubmit="return confirm(this.dataset.confirm)">` +
		`<select onchange="this.form.submit()"></select></form>` +
		`<svg onclick="if (event.x &lt; 10 &amp;&amp; this.id == &#34;a&#34;) mark()"></svg><div></div>`
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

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

func TestExtraHTMLAttributes(t *testing.T) {
	input := h.Input{
		Type: h.InputText,
		Ext: m.Attrs(
			h.Extra{"enterkeyhint": "next", "autocorrect": "off", "aria-description": `A & "B"`, "inert": ""},
			htmx.Attrs{Get: "/search?q=a&b"},
		),
	}
	var out strings.Builder
	if err := input.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<input type="text" aria-description="A &amp; &#34;B&#34;" autocorrect="off" enterkeyhint="next" inert="" hx-get="/search?q=a&amp;b">`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestExtraRejectsReservedNames(t *testing.T) {
	for _, name := range []string{
		"", "1name", "a b", `x"`, "HREF", "onclick", "style", "srcdoc", "http-equiv",
		"href", "src", "srcset", "imagesrcset", "action", "formaction", "ping", "poster",
		"hx-get", "data-hx-get", "sse-connect", "data-sse-connect",
	} {
		var out strings.Builder
		view := h.Div{Ext: h.Extra{name: ""}}
		err := view.Render(t.Context(), &out)
		if !errors.Is(err, m.ErrAttributeName) || out.Len() != 0 {
			t.Errorf("%q: got %q, %v", name, out.String(), err)
		}
	}
	var out strings.Builder
	view := svg.Circle{Ext: h.Extra{"fill": "red"}}
	if err := view.Render(t.Context(), &out); !errors.Is(err, m.ErrAttributeName) || out.Len() != 0 {
		t.Errorf("SVG: got %q, %v", out.String(), err)
	}
}

type extensionFunc func(m.AttributeWriter) error

func (f extensionFunc) WriteAttributes(w m.AttributeWriter) error { return f(w) }

func TestManyExtensionAttributes(t *testing.T) {
	fields := extensionFunc(func(w m.AttributeWriter) error {
		for _, name := range strings.Fields("x-a x-b x-c x-d x-e x-f x-g x-h x-i x-j") {
			w.Value(name, "ok")
		}
		return nil
	})
	for _, duplicate := range []string{"", "class", "x-a", "x-j"} {
		view := h.Div{Class: "card", Ext: fields}
		if duplicate != "" {
			view.Ext = m.Attrs(fields, h.Extra{duplicate: "again"})
		}
		var out strings.Builder
		err := view.Render(t.Context(), &out)
		if duplicate == "" {
			if err != nil || strings.Count(out.String(), `="ok"`) != 10 {
				t.Fatalf("got %q, %v", out.String(), err)
			}
		} else if !errors.Is(err, m.ErrDuplicateAttribute) || out.Len() != 0 {
			t.Errorf("duplicate %q: got %q, %v", duplicate, out.String(), err)
		}
	}
}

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
		{h.Extra{"aria-label": ""}, m.ErrDuplicateAttribute},
		{h.Extra{"data-sound": ""}, m.ErrDuplicateAttribute},
		{m.Attrs(h.Extra{"inert": ""}, h.Extra{"inert": ""}), m.ErrDuplicateAttribute},
		{m.Attrs(widget{}, attr("widget-ready")), m.ErrDuplicateAttribute},
		{widget{endpoint: "javascript:x"}, m.ErrUnsafeURL},
		{extensionFunc(func(w m.AttributeWriter) error {
			w.Add("x-name", "ignored")
			return failed
		}), failed},
	} {
		view := h.Div{Aria: &h.Aria{Label: "label"}, Data: h.Data{"sound": "on"}, Ext: tc.ext}
		var out strings.Builder
		err := view.Render(t.Context(), &out)
		if !errors.Is(err, tc.want) || out.Len() != 0 {
			t.Errorf("got %q, %v; want no output and %v", out.String(), err, tc.want)
		}
	}
}

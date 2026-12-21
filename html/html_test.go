package html_test

import (
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func TestWithKeepsTemplatesIndependent(t *testing.T) {
	children := make([]m.Component, 1, 4)
	children[0] = h.Strong{Text: "Sam"}
	base := h.P{Text: "Hi & welcome "}.With(children...)
	first := base.With(h.Text("!"))
	second := base.With(h.Text("?"))
	children[0] = h.Strong{Text: "Alex"}

	var out strings.Builder
	if err := m.Fragment(base, first, second).Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<p>Hi &amp; welcome <strong>Sam</strong></p>` +
		`<p>Hi &amp; welcome <strong>Sam</strong>!</p>` +
		`<p>Hi &amp; welcome <strong>Sam</strong>?</p>`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestEscaping(t *testing.T) {
	card := h.Div{Class: `a"b`}.With(
		h.H2{Text: "<script>"},
		h.A{Href: "/?a=1&b=2", Text: "A&B"},
	)
	var out strings.Builder
	if err := card.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<div class="a&#34;b"><h2>&lt;script&gt;</h2><a href="/?a=1&amp;b=2">A&amp;B</a></div>`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestLeadingNewline(t *testing.T) {
	view := m.Fragment(
		h.Pre{Text: "\r\none"},
		h.Textarea{Text: "\n\ntwo"},
		h.Textarea{}.With(h.Text("\n<&")),
		h.Pre{Text: "three"},
		h.Textarea{},
	)
	var out strings.Builder
	if err := view.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := "<pre>\n\r\none</pre><textarea>\n\n\ntwo</textarea>" +
		"<textarea>\n\n&lt;&amp;</textarea><pre>three</pre><textarea></textarea>"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestUnsafeLinks(t *testing.T) {
	for _, href := range []string{"JaVaScript:alert(1)", " data:text/html,hi", "java\nscript:x", "data:text/html,x"} {
		var out strings.Builder
		err := h.A{Href: href}.Render(t.Context(), &out)
		if err != h.ErrUnsafeURL || out.Len() != 0 {
			t.Errorf("%q: output %q, error %v", href, out.String(), err)
		}
	}
}

func TestInputZeroValues(t *testing.T) {
	form := h.Form{}.With(h.Input{}, h.Input{Type: h.InputEmail, Required: true, MinLength: new(uint(0))})
	var out strings.Builder
	if err := form.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != `<form><input><input type="email" required minlength="0"></form>` {
		t.Fatal(out.String())
	}
}

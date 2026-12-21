package html_test

import (
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func TestGameUpdates(t *testing.T) {
	stream := h.Div{
		Ext:  m.Attrs(htmx.Attrs{Ext: "sse"}, htmx.SSE{Connect: "/games/1/events"}),
		Data: h.Data{"sound-id": "1", "refresh": "#board"},
	}.With(
		h.Button{
			Ext:  htmx.Attrs{Post: "/games/1/board", Vals: `{"id":"a&b"}`},
			Text: "Play",
		},
	)
	var out strings.Builder
	if err := stream.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<div data-refresh="#board" data-sound-id="1" hx-ext="sse" sse-connect="/games/1/events">` +
		`<button hx-post="/games/1/board" hx-vals="{&#34;id&#34;:&#34;a&amp;b&#34;}">Play</button></div>`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestRejectedAttributes(t *testing.T) {
	for _, tc := range []struct {
		node m.Component
		err  error
	}{
		{h.Div{Data: h.Data{`x" onclick`: "x"}}, h.ErrDataName},
		{h.Div{Data: h.Data{"hx-post": "/post"}}, h.ErrDataName},
		{h.Form{Action: "javascript:x"}, h.ErrUnsafeURL},
		{h.Input{FormAction: "javascript:x"}, h.ErrUnsafeURL},
		{h.Track{Src: "javascript:x"}, h.ErrUnsafeURL},
		{h.Ins{Cite: "javascript:x"}, h.ErrUnsafeURL},
		{h.Del{Cite: "javascript:x"}, h.ErrUnsafeURL},
		{h.Script{Src: "data:text/javascript,x"}, h.ErrUnsafeURL},
		{h.Input{Ext: htmx.Attrs{Post: "javascript:x"}}, h.ErrUnsafeURL},
		{h.Div{Ext: htmx.SSE{Connect: "javascript:x"}}, h.ErrUnsafeURL},
	} {
		var out strings.Builder
		if err := tc.node.Render(t.Context(), &out); err != tc.err || out.Len() != 0 {
			t.Errorf("got %q, %v; want no output and %v", out.String(), err, tc.err)
		}
	}
}

func TestVideoCaptions(t *testing.T) {
	view := h.Video{Preload: new(""), PlaysInline: true}.With(
		h.Track{Src: "/captions.vtt", Kind: "captions", SrcLang: "en", Default: true},
		h.Text("Fallback"),
	)
	var out strings.Builder
	if err := view.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<video preload="" playsinline><track src="/captions.vtt" kind="captions" srclang="en" default>Fallback</video>`
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestOptionalValues(t *testing.T) {
	form := h.Form{}.With(
		h.Input{TabIndex: new(-1), Spellcheck: new(false)},
		h.Select{}.With(
			h.Option{Value: new(""), Selected: true, Text: "Choose"},
			h.Option{Text: "A&B"},
		),
	)
	var out strings.Builder
	if err := form.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<form><input tabindex="-1" spellcheck="false"><select><option value="" selected>Choose</option><option>A&amp;B</option></select></form>`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestEmptyStringAttributes(t *testing.T) {
	// A checked radio without a value submits "on", not the empty string.
	view := m.Fragment(
		h.Input{Type: h.InputRadio, Checked: true},
		h.Input{Type: h.InputRadio, Value: new(""), Checked: true},
		h.Input{Pattern: new(""), Value: new(`A&B`)},
		h.Button{Value: new("")},
		h.A{Href: "/report", Download: new("")},
		h.Area{Href: "/map", Alt: new(""), Shape: "default"},
		h.Link{Rel: "preload", CrossOrigin: new("")},
	)
	var out strings.Builder
	if err := view.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<input type="radio" checked><input type="radio" value="" checked>` +
		`<input value="A&amp;B" pattern=""><button value=""></button>` +
		`<a href="/report" download=""></a><area href="/map" alt="" shape="default">` +
		`<link rel="preload" crossorigin="">`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

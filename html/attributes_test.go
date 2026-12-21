package html_test

import (
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func TestGameUpdates(t *testing.T) {
	stream := h.Div{
		HX:   h.HX{Ext: "sse"},
		SSE:  h.SSE{Connect: "/games/1/events"},
		Data: h.Data{"sound-id": "1", "refresh": "#board"},
	}.With(
		h.Button{
			HX: h.HX{Post: "/games/1/board", Vals: `{"id":"a&b"}`},
		}.Text("Play"),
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
		{h.Div{Data: h.Data{`x" onclick`: "x"}}.With(), h.ErrDataName},
		{h.Div{Data: h.Data{"hx-post": "/post"}}.With(), h.ErrDataName},
		{h.Form{Action: "javascript:x"}.With(), h.ErrUnsafeURL},
		{h.Script{Src: "data:text/javascript,x"}, h.ErrUnsafeURL},
		{h.Input{HX: h.HX{Post: "javascript:x"}}, h.ErrUnsafeURL},
		{h.Div{SSE: h.SSE{Connect: "javascript:x"}}.With(), h.ErrUnsafeURL},
	} {
		var out strings.Builder
		if err := tc.node.Render(t.Context(), &out); err != tc.err || out.Len() != 0 {
			t.Errorf("got %q, %v; want no output and %v", out.String(), err, tc.err)
		}
	}
}

func TestOptionalValues(t *testing.T) {
	form := h.Form{}.With(
		h.Input{TabIndex: new(-1), Spellcheck: new(false)},
		h.Select{}.With(
			h.Option{Value: new(""), Selected: true}.Text("Choose"),
			h.Option{}.Text("A&B"),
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

package html_test

import (
	"strings"
	"testing"

	h "github.com/sj14/htmlements/html"
)

func TestTurnClock(t *testing.T) {
	clock := h.Div{
		Class: h.Classes("origin-left", h.ClassIf(false, "hidden"), h.ClassIf(true, "animate-turn")),
		Style: &h.Style{
			AnimationDuration: "30s",
			AnimationDelay:    "-2.5s",
			BackgroundColor:   "#ff5a5a",
		},
	}.With(h.Span{
		Style: &h.Style{Vars: map[string]string{"--fit-max": "1.75rem", "--fit-len": "3"}},
		Text:  "180",
	})
	var out strings.Builder
	if err := clock.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<div class="origin-left animate-turn" style="background-color:#ff5a5a;animation-duration:30s;animation-delay:-2.5s"><span style="--fit-len:3;--fit-max:1.75rem">180</span></div>`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestStyleRejectsUnsupportedCSS(t *testing.T) {
	for _, style := range []h.Style{
		{Color: "#fff;display:none"},
		{AnimationDuration: "-1s"},
		{AnimationDelay: `1s" hidden="`},
		{Vars: map[string]string{"--x;color": "1"}},
		{Vars: map[string]string{"--x": "url(/image)"}},
	} {
		var out strings.Builder
		node := h.Input{Style: &style}
		if err := node.Render(t.Context(), &out); err != h.ErrInvalidStyle || out.Len() != 0 {
			t.Errorf("%+v: %q, %v", style, out.String(), err)
		}
	}
}

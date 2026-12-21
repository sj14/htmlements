package html_test

import (
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"

	h "github.com/sj14/htmlements/html"
)

func TestInlineSVG(t *testing.T) {
	node := h.SVG{ViewBox: "0 0 24 24", PreserveAspectRatio: "none"}.With(
		h.Path{D: "M0 0L1 1", Stroke: "currentColor", StrokeWidth: "2"}.With(),
		h.SVGText{TextAnchor: "middle"}.Text("A & B"),
	)
	var out strings.Builder
	if err := node.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	want := `<svg viewBox="0 0 24 24" preserveAspectRatio="none"><path d="M0 0L1 1" stroke="currentColor" stroke-width="2"></path><text text-anchor="middle">A &amp; B</text></svg>`
	if out.String() != want {
		t.Fatal(out.String())
	}
}

func TestPNGOnlyFromPixels(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	pixel := color.NRGBA{255, 190, 0, 120}
	img.SetNRGBA(0, 0, pixel)
	var out strings.Builder
	node := h.Image{PointerEvents: "none"}.PNG(img)
	if err := node.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	_, data, ok := strings.Cut(out.String(), `href="data:image/png;base64,`)
	if !ok {
		t.Fatal(out.String())
	}
	data, _, _ = strings.Cut(data, `"`)
	got, err := png.Decode(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	if err != nil {
		t.Fatal(err)
	}
	if got.At(0, 0) != pixel {
		t.Fatal(got.At(0, 0))
	}
	raw := h.Image{Href: "data:image/png;base64," + data}
	if err := raw.With().Render(t.Context(), io.Discard); err != h.ErrUnsafeURL {
		t.Fatal(err)
	}
}

func FuzzSVGPaint(f *testing.F) {
	for _, value := range []string{"#d0313a", "none", "url(/x)", `" onload="x`, "red;display:none"} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		var out strings.Builder
		err := h.Path{Fill: value}.With().Render(t.Context(), &out)
		if err == h.ErrInvalidStyle && out.Len() == 0 {
			return
		}
		if err != nil || strings.ContainsAny(out.String(), `();\&`) || strings.Count(out.String(), `"`) > 2 {
			t.Fatalf("unexpected paint %q: %v", out.String(), err)
		}
	})
}

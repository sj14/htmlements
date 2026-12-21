package svg_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"io"
	"strings"
	"testing"

	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/svg"
)

func TestInlineSVG(t *testing.T) {
	node := svg.SVG{ViewBox: "0 0 24 24", PreserveAspectRatio: "none"}.With(
		svg.Path{D: "M0 0L1 1", Stroke: "currentColor", StrokeWidth: "2"},
		svg.Text{TextAnchor: "middle", Text: "A & B"},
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

func TestPNGOnlyInImageSources(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	src := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	var out strings.Builder
	node := h.Div{}.With(h.Img{Src: src}, svg.SVG{}.With(svg.Image{Href: src}))
	if err := node.Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), src) != 2 {
		t.Fatal(out.String())
	}
	link := h.A{Href: src}
	if err := link.Render(t.Context(), io.Discard); err != h.ErrUnsafeURL {
		t.Fatal(err)
	}
	for _, invalid := range []string{"data:image/png;base64,YQ==", "data:image/svg+xml;base64,YQ==", src + "!"} {
		node := svg.Image{Href: invalid}
		if err := node.Render(t.Context(), io.Discard); err != svg.ErrUnsafeURL {
			t.Errorf("%s: %v", invalid, err)
		}
	}
}

func FuzzSVGPaint(f *testing.F) {
	for _, value := range []string{"#d0313a", "none", "url(/x)", `" onload="x`, "red;display:none"} {
		f.Add(value)
	}
	f.Fuzz(func(t *testing.T, value string) {
		var out strings.Builder
		err := svg.Path{Fill: value}.Render(t.Context(), &out)
		if err == svg.ErrInvalidStyle && out.Len() == 0 {
			return
		}
		if err != nil || strings.ContainsAny(out.String(), `();\&`) || strings.Count(out.String(), `"`) > 2 {
			t.Fatalf("unexpected paint %q: %v", out.String(), err)
		}
	})
}

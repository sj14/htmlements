package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"strconv"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
	"github.com/sj14/htmlements/svg"
)

type field struct {
	number  int
	segment string
	x, y    float64
	shape   m.Component
}

func (f field) points() int {
	switch f.segment {
	case "double":
		return 2 * f.number
	case "triple":
		return 3 * f.number
	default:
		return f.number
	}
}

func page(currentBoard m.Component) m.Component {
	return m.Fragment(h.Doctype(), h.HTML{Lang: "en"}.With(
		h.Head{}.With(
			h.Meta{Charset: "utf-8"},
			h.Title{Text: "Dartboard"},
			h.Script{Src: "/htmx.min.js", Defer: true},
			h.Script{Src: "/htmx-ext-sse.min.js", Defer: true},
		),
		h.Body{}.With(
			h.H1{Text: "Select a field"},
			h.Div{Ext: m.Attrs(htmx.Attrs{Ext: "sse"}, htmx.SSE{Connect: "/events"})}.With(
				h.Span{Text: "Live score: "},
				h.Output{ID: "score", Aria: &h.Aria{Live: "polite"}, Ext: htmx.SSE{Swap: "score"}},
			),
			currentBoard,
			h.Button{
				Type: h.ButtonButton,
				Ext:  htmx.Attrs{Post: "/reset", Target: "#board", Swap: htmx.OuterHTML, Confirm: "Reset score?"},
				Text: "Reset",
			},
		),
	))
}

func surface() m.Component {
	return m.Fragment(
		svg.Circle{CX: "228", CY: "228", R: "226", Fill: "#17181c"},
		m.For(fields, func(f field) m.Component { return f.shape }),
	)
}

func board(background m.Component, last *field, hits map[*field]int) m.Component {
	label := "No throw yet"
	marker := m.Fragment()
	if last != nil {
		label = fmt.Sprintf("%s %d · %d points", last.segment, last.number, last.points())
		marker = overlay(hits)
	}
	return h.Div{ID: "board"}.With(
		svg.SVG{
			ViewBox: "0 0 456 456", Width: "456", Height: "456",
			Aria: &svg.Aria{Label: "Dartboard"},
			Ext:  htmx.Attrs{Target: "#board", Swap: htmx.OuterHTML},
		}.With(background, marker),
		h.P{ID: "last", Text: label},
	)
}

func overlay(hits map[*field]int) m.Component {
	return m.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var buf bytes.Buffer
		if err := png.Encode(&buf, heatmap(hits)); err != nil {
			return err
		}
		return svg.Image{
			Href:  "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
			Width: "456", Height: "456", PointerEvents: "none",
		}.Render(ctx, w)
	})
}

// Approximate each hit by its sector's center, not the physical click.
func heatmap(hits map[*field]int) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 228, 228))
	for f, count := range hits {
		cx, cy := int(f.x/2), int(f.y/2)
		for y := cy - 10; y <= cy+10; y++ {
			for x := cx - 10; x <= cx+10; x++ {
				r := math.Hypot(float64(x-cx), float64(y-cy))
				weight := int(max(0, 120-12*r)) * count
				alpha := min(240, int(img.NRGBAAt(x, y).A)+weight)
				img.SetNRGBA(x, y, color.NRGBA{255, 190, 0, uint8(alpha)})
			}
		}
	}
	return img
}

func coord(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func point(r, angle float64) (float64, float64) {
	return 228 + r*math.Sin(angle), 228 - r*math.Cos(angle)
}

func sector(inner, outer, angle float64) string {
	left, right := angle-math.Pi/20, angle+math.Pi/20
	x1, y1 := point(inner, left)
	x2, y2 := point(outer, left)
	x3, y3 := point(outer, right)
	x4, y4 := point(inner, right)
	return fmt.Sprintf("M%.2f %.2f L%.2f %.2f A%g %g 0 0 1 %.2f %.2f L%.2f %.2f A%g %g 0 0 0 %.2f %.2f Z",
		x1, y1, x2, y2, outer, outer, x3, y3, x4, y4, inner, inner, x1, y1)
}

func hit(number int, segment string) htmx.Attrs {
	return htmx.Attrs{Post: "/throw", Vals: fmt.Sprintf(`{"number":"%d","segment":"%s"}`, number, segment)}
}

var fields = buildFields()

func buildFields() []field {
	var result []field
	numbers := []int{20, 1, 18, 4, 13, 6, 10, 15, 2, 17, 3, 19, 7, 16, 8, 11, 14, 9, 12, 5}
	for i, n := range numbers {
		angle := float64(i) * math.Pi / 10
		plain, accent := "#17181c", "#d0313a"
		if i%2 == 1 {
			plain, accent = "#e9dcc0", "#1f9a5c"
		}
		single := sector(18, 108, angle) + sector(122, 177, angle)
		for _, ring := range []struct {
			segment, path, fill string
			radius              float64
		}{
			{"single", single, plain, 150},
			{"triple", sector(108, 122, angle), accent, 115},
			{"double", sector(177, 191, angle), accent, 184},
		} {
			x, y := point(ring.radius, angle)
			var shape m.Component = svg.Path{
				D: ring.path, Fill: ring.fill, Stroke: "#8b8f98", StrokeWidth: "0.8",
				Ext: hit(n, ring.segment),
			}
			if ring.segment == "single" {
				tx, ty := point(207, angle)
				shape = m.Fragment(shape, svg.Text{
					X: coord(tx), Y: coord(ty), TextAnchor: "middle", DominantBaseline: "central",
					Fill: "white", FontSize: "20", PointerEvents: "none",
					Text: strconv.Itoa(n),
				})
			}
			result = append(result, field{n, ring.segment, x, y, shape})
		}
	}
	return append(result,
		field{25, "single", 240, 228, svg.Circle{CX: "228", CY: "228", R: "18", Fill: "#1f9a5c", Ext: hit(25, "single")}},
		field{25, "double", 228, 228, svg.Circle{CX: "228", CY: "228", R: "7", Fill: "#d0313a", Ext: hit(25, "double")}},
	)
}

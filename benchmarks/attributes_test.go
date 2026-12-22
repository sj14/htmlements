package benchmarks

import (
	"io"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

// Model the links in a live game history. The plain link isolates the cost
// of the extension; spectators see the same dart as a span instead.
func historyLink(editable bool) h.A {
	link := h.A{
		Href:  "#",
		Class: "rounded-md px-1.5 py-0.5 font-semibold transition hover:ring-1 hover:ring-white/40 bg-white/10",
		Title: "Correct dart",
		Text:  "T20",
	}
	if editable {
		link.Ext = htmx.Attrs{Get: "/games/1/darts/123", Target: "#board", Swap: htmx.OuterHTML}
	}
	return link
}

func BenchmarkAttributes(b *testing.B) {
	for _, tc := range []struct {
		name  string
		build func() m.Component
	}{
		{"span", func() m.Component {
			return h.Span{Class: "rounded-md px-1.5 py-0.5 font-semibold bg-white/10", Text: "T20"}
		}},
		{"link", func() m.Component { return historyLink(false) }},
		{"editable", func() m.Component { return historyLink(true) }},
		{"row", func() m.Component {
			return h.Tr{}.With(
				h.Td{Class: "py-2 text-white/50", Text: "42"},
				h.Td{Class: "py-2 font-semibold", Text: "Anna"},
				h.Td{Class: "py-2"}.With(h.Span{Class: "inline-flex gap-1.5"}.With(
					historyLink(true), historyLink(true), historyLink(true),
				)),
				h.Td{Class: "py-2 text-right", Text: "3"},
				h.Td{Class: "py-2 text-right", Text: "20"},
			)
		}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.Run("build", func(b *testing.B) {
				for b.Loop() {
					componentSink = tc.build()
				}
			})
			b.Run("render", func(b *testing.B) {
				c := tc.build()
				ctx := b.Context()
				for b.Loop() {
					if err := c.Render(ctx, io.Discard); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("combined", func(b *testing.B) {
				ctx := b.Context()
				for b.Loop() {
					if err := tc.build().Render(ctx, io.Discard); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

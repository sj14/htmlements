package benchmarks

import (
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

// Keep the results beyond the call, as when a parent stores its children.
var (
	divSink       h.Div
	componentSink m.Component
)

func BenchmarkElementCopy(b *testing.B) {
	div := h.Div{Class: "card", Text: "Reading list"}
	var boxed m.Component = div

	b.Run("concrete", func(b *testing.B) {
		for b.Loop() {
			divSink = div
		}
	})
	b.Run("to-interface", func(b *testing.B) {
		for b.Loop() {
			componentSink = div
		}
	})
	b.Run("existing-interface", func(b *testing.B) {
		for b.Loop() {
			componentSink = boxed
		}
	})
}

func BenchmarkWith(b *testing.B) {
	// Box the children once so only the parent's child storage is timed.
	var title m.Component = h.H2{Text: "Reading list"}
	var body m.Component = h.P{Text: "No books yet."}
	base := h.Div{Class: "card"}
	withTitle := base.With(title)

	b.Run("one", func(b *testing.B) {
		for b.Loop() {
			divSink = base.With(title)
		}
	})
	b.Run("two", func(b *testing.B) {
		for b.Loop() {
			divSink = base.With(title, body)
		}
	})
	b.Run("append", func(b *testing.B) {
		for b.Loop() {
			divSink = withTitle.With(body)
		}
	})
}

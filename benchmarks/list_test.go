package benchmarks

import (
	"io"
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	g "maragu.dev/gomponents"
	gh "maragu.dev/gomponents/html"
)

func BenchmarkList(b *testing.B) {
	names := make([]string, 10000)
	for i := range names {
		names[i] = "Alice & Bob"
	}
	ctx := b.Context()
	want := "<div>" + strings.Repeat("<h2>Alice &amp; Bob</h2>", len(names)) + "</div>"
	run := func(name string, render func(io.Writer) error) {
		b.Run(name, func(b *testing.B) {
			var out strings.Builder
			if err := render(&out); err != nil {
				b.Fatal(err)
			}
			if out.String() != want {
				b.Fatalf("different HTML: %.80s", out.String())
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := render(io.Discard); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	run("htmlements", func(w io.Writer) error {
		return h.Div{}.With(m.For(names, func(name string) h.H2 {
			return h.H2{Text: name}
		})).Render(ctx, w)
	})
	run("htmlements-interface", func(w io.Writer) error {
		return h.Div{}.With(m.For(names, func(name string) m.Component {
			return h.H2{Text: name}
		})).Render(ctx, w)
	})
	run("gomponents", func(w io.Writer) error {
		return gh.Div(g.Map(names, func(name string) g.Node {
			return gh.H2(g.Text(name))
		})).Render(w)
	})
	run("templ", func(w io.Writer) error {
		return list(names).Render(ctx, w)
	})
}

package benchmarks

import (
	"fmt"
	"html/template"
	"io"
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	g "maragu.dev/gomponents"
	gh "maragu.dev/gomponents/html"
)

func page(books []book) h.Main {
	var body m.Component
	if len(books) == 0 {
		body = h.P{Class: "text-gray-500", Text: "No books yet."}
	} else {
		body = h.Ul{Class: "divide-y"}.With(m.For(books, bookRow))
	}
	return h.Main{Class: "mx-auto max-w-3xl"}.With(
		h.H1{Class: "text-3xl font-bold", Text: "Reading list"},
		body,
	)
}

func bookRow(item book) h.Li {
	return h.Li{Class: "flex items-center justify-between gap-3 py-3"}.With(
		h.Div{}.With(
			h.H2{Class: "font-semibold", Text: item.Title},
			m.If(item.Author != "", h.P{Class: "text-sm text-gray-500", Text: item.Author}),
		),
		h.Form{Method: h.MethodPost, Action: item.Action}.With(
			h.Button{Class: "rounded bg-blue-600 px-4 py-2 text-white", Type: h.ButtonSubmit, Text: "Done"},
		),
	)
}

func gomponentsPage(books []book) g.Node {
	var body g.Node
	if len(books) == 0 {
		body = gh.P(gh.Class("text-gray-500"), g.Text("No books yet."))
	} else {
		body = gh.Ul(gh.Class("divide-y"), g.Map(books, gomponentsRow))
	}
	return gh.Main(gh.Class("mx-auto max-w-3xl"),
		gh.H1(gh.Class("text-3xl font-bold"), g.Text("Reading list")),
		body,
	)
}

func gomponentsRow(item book) g.Node {
	return gh.Li(gh.Class("flex items-center justify-between gap-3 py-3"),
		gh.Div(
			gh.H2(gh.Class("font-semibold"), g.Text(item.Title)),
			g.If(item.Author != "", gh.P(gh.Class("text-sm text-gray-500"), g.Text(item.Author))),
		),
		gh.Form(gh.Method("post"), gh.Action(item.Action),
			gh.Button(gh.Class("rounded bg-blue-600 px-4 py-2 text-white"), gh.Type("submit"), g.Text("Done")),
		),
	)
}

var pageTemplate = template.Must(template.New("page").Parse(`<main class="mx-auto max-w-3xl"><h1 class="text-3xl font-bold">Reading list</h1>
	{{- if . -}}
		<ul class="divide-y">
		{{- range . -}}
			<li class="flex items-center justify-between gap-3 py-3"><div><h2 class="font-semibold">{{.Title}}</h2>
				{{- if .Author -}}<p class="text-sm text-gray-500">{{.Author}}</p>{{- end -}}
			</div><form method="post" action="{{.Action}}"><button class="rounded bg-blue-600 px-4 py-2 text-white" type="submit">Done</button></form></li>
		{{- end -}}
		</ul>
	{{- else -}}
		<p class="text-gray-500">No books yet.</p>
	{{- end -}}
</main>`))

func BenchmarkPage(b *testing.B) {
	for _, count := range []int{0, 10, 100} {
		b.Run(fmt.Sprintf("books=%d", count), func(b *testing.B) {
			books := make([]book, count)
			for i := range books {
				books[i].Title = fmt.Sprintf("Go & HTML <%d>", i)
				books[i].Action = fmt.Sprintf("/books/%d/done?list=1&from=home", i)
				if i%2 == 0 {
					books[i].Author = "Alice & Bob"
				}
			}
			var want strings.Builder
			if err := pageTemplate.Execute(&want, books); err != nil {
				b.Fatal(err)
			}
			ctx := b.Context()
			benchmarkView(b, "htmlements", want.String(), func() h.Main { return page(books) },
				func(v h.Main, w io.Writer) error { return v.Render(ctx, w) })
			benchmarkView(b, "gomponents", want.String(), func() g.Node { return gomponentsPage(books) },
				func(v g.Node, w io.Writer) error { return v.Render(w) })
			benchmarkView(b, "templ", want.String(), func() m.Component { return readingList(books) },
				func(v m.Component, w io.Writer) error { return v.Render(ctx, w) })
			// A parsed html/template has no per-request view construction step.
			b.Run("html-template/render", func(b *testing.B) {
				for b.Loop() {
					if err := pageTemplate.Execute(io.Discard, books); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

func benchmarkView[V any](b *testing.B, name, want string, build func() V, render func(V, io.Writer) error) {
	b.Helper()
	view := build()
	var out strings.Builder
	if err := render(view, &out); err != nil {
		b.Fatal(err)
	}
	if out.String() != want {
		b.Fatalf("%s: different HTML: %.500s; want %.500s", name, out.String(), want)
	}
	b.Run(name+"/build", func(b *testing.B) {
		for b.Loop() {
			build()
		}
	})
	b.Run(name+"/render", func(b *testing.B) {
		for b.Loop() {
			if err := render(view, io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run(name+"/combined", func(b *testing.B) {
		for b.Loop() {
			if err := render(build(), io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
}

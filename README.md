# htmlements

Prototype for typed HTML components in Go 1.27. The library uses only the
standard library and needs no generation step.

```go
import (
    "github.com/sj14/htmlements"
    h "github.com/sj14/htmlements/html"
)

func Profile(name, link string) htmlements.Component {
    return h.Div{Class: "profile"}.With(
        h.H2{Text: name},
        h.A{Href: link, Text: "Profile"},
    )
}
```

Every element is a component. Use `Text` for escaped text and `.With(...)`
for nested components. Optional children stay inline:

```go
return h.Div{}.With(
    h.H2{Text: name},
    htmlements.If(info != "", h.P{Class: "notice", Text: info}),
)
```

`With` returns the same concrete type with a new child slice, leaving the
original slice intact. You can also set `Children` directly. `Text` comes
first; use `h.Text` for text between or after children.

```go
base := h.P{
    Text: "Hello ",
    Children: htmlements.Children{h.Strong{Text: name}},
}
greeting := base.With(h.Text("!"))
```

Assign `Children` to replace the list or set it to `nil` to clear it.
Void elements and external scripts have no content fields.

`If` skips rendering, not construction. Use a Go `if` when a child is
expensive to construct or depends on a pointer being non-nil.

Call `component.Render(ctx, w)` with an `io.Writer`. Text and attributes are
escaped. Links accept relative references and HTTP(S) URLs. Rendering may
return an error after earlier elements have been written.

`htmlements.For` takes a slice and `htmlements.Each` takes an `iter.Seq`.
`htmlements.EachErr` accepts `iter.Seq2[T, error]` and stops on a source error.
All three build one child at a time. When the callback always returns the
same element type, return it directly (e.g. `func(name string) h.H2`) to
avoid allocating an interface copy per item. See [the example](examples/main.go) for a
form and 10,000 streamed profiles.

```sh
go test ./...
go run ./examples > profiles.html
```

The [friends view](examples/friends/friends.go) adapts the friends page from
`sj14/darts-o-mat`. It renders a fragment with POST forms, conditional lists,
presence badges and htmx polling. Run `go run ./examples/friends` to inspect
the HTML. The example uses fixture data and English labels; the application
layout, Tailwind build, htmx runtime and server routes belong to darts-o-mat.

## Request-scoped views and partial updates

Use `m` for `github.com/sj14/htmlements`. `WithContext` runs at render time.
`Fragment` renders siblings without a wrapper, including out-of-band updates.

```go
func score(label func(context.Context) string, points int, active bool) m.Component {
    return m.WithContext(func(ctx context.Context) m.Component {
        return m.Fragment(
            h.H2{Text: label(ctx)},
            h.Span{
                ID:    "score",
                Class: h.Classes("font-number", h.ClassIf(active, "animate-glow")),
                HX:    h.HX{SwapOOB: "outerHTML"},
                Text:  strconv.Itoa(points),
            },
        )
    })
}
```

In an HTTP handler, `m.Render(w, r, http.StatusOK, view)` sends the HTML
content type and status, then streams with `r.Context()`. Log errors after
the response starts; use a buffer first if the status depends on success.

`Style` supports hex colors, animation timings (`s`, `ms`) and numeric CSS
variables (unitless, `px`, `rem`, `em`, `%`, `s`, `ms`). Unsupported values
return `h.ErrInvalidStyle` before the affected element is written.

```go
h.Span{
    Class: "text-fit",
    Style: &h.Style{Vars: map[string]string{"--fit-len": "3", "--fit-max": "14rem"}},
    Text:  "180",
}
```

## Element coverage

The [element catalog](internal/gen/spec.go) currently covers 94 HTML tags.
The catalog is a subset of HTML, not a validator. Common fields include
`Class`, `AriaLabel`, `Data`, `HX` and `SSE`. Use `new(false)`, `new(0)` or
`new("")` on pointer fields to distinguish an explicit value from omission.

```go
h.Div{
    HX:   h.HX{Ext: "sse"},
    SSE:  h.SSE{Connect: "/games/1/events", Swap: "events"},
    Data: h.Data{"refresh": "#board"},
}.With(
    h.Button{HX: h.HX{Post: "/games/1/undo", Target: "#board"}, Text: "Undo"},
)
```

`Data` keys are lowercase suffixes containing letters, digits and hyphens.
`hx-` and `sse-` are reserved. Keep htmx expressions, script sources and
other executable configuration under application control. URL checks restrict
schemes, not origins. `Script` renders an external script with a closing tag;
inline scripts, inline event handlers and arbitrary CSS are outside this catalog.

## Inline SVG and the live board

The generator also provides `SVG`, `G`, `Path`, `Circle`, `Line`, `Rect`,
`SVGText` and `Image` for inline SVG. Empty shapes render directly.
`Fill` and `Stroke` accept hex colors and alphabetic paint keywords, not
`url()` references. `h.Image{...}.PNG(img)` encodes an `image.Image` rather
than accepting arbitrary data URLs.

```go
h.SVG{ViewBox: "0 0 456 456", HX: h.HX{Target: "#board", Swap: "outerHTML"}}.With(
    h.Circle{
        CX: "228", CY: "228", R: "7", Fill: "#d0313a",
        HX: h.HX{Post: "/throw", Vals: `{"number":"25","segment":"double"}`},
    },
)
```

The [board example](examples/board/board.go) needs `htmx.min.js` and
`htmx-ext-sse.min.js` in a local directory. With darts-o-mat checked out
alongside this repository, run from the htmlements root:

```sh
go run ./examples/board -assets ../darts-o-mat/internal/common/static
```

Open http://127.0.0.1:8080 in two tabs. Hit triple 20 and then the bullseye.
The submitting tab swaps the board and its cumulative PNG heatmap. Both tabs
receive scores 60 and 110 over SSE. The heatmap uses representative sector
positions, not mouse coordinates. Reset uses `hx-confirm` before posting.

Use `HX.Confirm` for HTMX requests, not ordinary form submissions. For native
forms and camera coordinate calculations, use `Data` hooks and a delegated
listener in an external script so swapped elements work without inline code.

For library contributors: edit `internal/gen/spec.go`, run `go generate ./html`
and commit `html/elements_gen.go` with the change. CI checks the generated file.

## Comparison benchmark

The separate benchmark module builds and renders 10,000 headings to
`io.Discard` per iteration. It checks identical escaped HTML before timing.
The generated templ fixture is checked in.

```sh
cd benchmarks
go test -bench=. -benchmem
```

After editing `list.templ`, regenerate it from that directory with
`go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate`.

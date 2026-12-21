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
        h.H2{}.Text(name),
        h.A{Href: link}.Text("Profile"),
    )
}
```

Use `.With(...)` for children and `.Text(...)` for escaped text. Void elements
like `h.Input{}` are components themselves. Optional children stay inline:

```go
return h.Div{}.With(
    h.H2{}.Text(name),
    htmlements.If(info != "", h.P{Class: "notice"}.Text(info)),
)
```

`If` skips rendering, not construction. Use a Go `if` when a child is
expensive to construct or depends on a pointer being non-nil.

Call `component.Render(ctx, w)` with an `io.Writer`. Text and attributes are
escaped. Links accept relative references and HTTP(S) URLs. Rendering may
return an error after earlier elements have been written.

`htmlements.For` takes a slice and `htmlements.Each` takes an `iter.Seq`.
Both build one child at a time. See [the example](examples/main.go) for a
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

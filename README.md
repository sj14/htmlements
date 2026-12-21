# htmlements

Prototype for typed HTML components in Go 1.27. The library uses only the
standard library and needs no generation step.

```go
import (
    "github.com/sj14/htmlements"
    h "github.com/sj14/htmlements/html"
)

func Profile(name, link string) htmlements.Component {
    return h.DivAttrs{Class: "profile"}.With(
        h.H2(h.Text(name)),
        h.AAttrs{Href: link}.With(h.Text("Profile")),
    )
}
```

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

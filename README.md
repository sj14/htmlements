# htmlements

Prototype for typed HTML components in Go 1.27. The library uses only the
standard library and needs no generation step.

```go
import (
    m "github.com/sj14/htmlements"
    h "github.com/sj14/htmlements/html"
)

func Profile(name, link string) m.Component {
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
    m.If(info != "", h.P{Class: "notice", Text: info}),
)
```

`With` appends children to a copy of the same concrete type. The original
element keeps its private child list. `Text` comes first; use `h.Text` for
text between or after children.

```go
base := h.P{Text: "Hello "}.With(h.Strong{Text: name})
greeting := base.With(h.Text("!"))
```

Pass a `[]m.Component` with `.With(children...)` for a dynamic list.
Void elements and external scripts have no content fields.

Use `Text` for dynamic content in `Title`, `Textarea` and `Noscript`.
Browsers treat markup inside `title` and `textarea` as text. In a body
`noscript`, escaped text is decoded when scripting is disabled and remains
literal when scripting is enabled. `.With` renders children as supplied;
custom components are trusted code and must escape their own output.

## Choosing and rendering components

`m.If` skips rendering, not construction. Use a Go `if` when a child is
expensive to construct or depends on a pointer being non-nil. Return
`m.Component` when the branches produce different element types:

```go
func account(name string) m.Component {
    if name == "" {
        return h.A{Href: "/login", Text: "Sign in"}
    }
    return h.Span{Text: "Hello, "}.With(h.Strong{Text: name})
}
```

Use the result like any other child: `h.Nav{}.With(account(name))`.
If a function always builds the same element, return its concrete type
to let callers append children with `.With(...)`.

Call `component.Render(ctx, w)` with an `io.Writer`. Text and attributes are
escaped. Links accept relative references and HTTP(S) URLs. Rendering may
return an error after earlier elements have been written.

Use `m.WithContext` when the view depends on the context at render time.
Use `m.ComponentFunc` when rendering itself needs to return an error, for
example while loading data. Pass `ctx` and `w` through to the child’s
`Render` method so escaping and error handling stay with the element.
See the [executable examples](example_test.go) or run `go test -v -run '^Example' .`.

## Streaming lists

`m.For` takes a slice and `m.Each` takes an `iter.Seq`.
`m.EachErr` accepts `iter.Seq2[T, error]` and stops on a source error.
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

Use `m` for `github.com/sj14/htmlements`, `h` for its `html` package, and
import `github.com/sj14/htmlements/htmx` for HTMX. `WithContext` runs at render time.
`Fragment` renders siblings without a wrapper, including out-of-band updates.

```go
func score(label func(context.Context) string, points int, active bool) m.Component {
    return m.WithContext(func(ctx context.Context) m.Component {
        return m.Fragment(
            h.H2{Text: label(ctx)},
            h.Span{
                ID:    "score",
                Class: h.Classes("font-number", h.ClassIf(active, "animate-glow")),
                Ext:   htmx.Attrs{SwapOOB: "outerHTML"},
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

The [element catalog](internal/gen/spec.go) covers 107 of the 113 HTML tags
in the [WHATWG index](https://html.spec.whatwg.org/multipage/indices.html#elements-3)
as of December 2026. It omits `base` (changes URL resolution), `embed`,
`iframe` and `object` (embedded content), `style` (raw CSS), and `data`
(`h.Data` already names the `data-*` map). SVG has a separate catalog.
Some attributes need their own handling, including URL lists (`ping`,
`srcset`, `imagesrcset`), `usemap`, `http-equiv` and inline event handlers.
These cannot be supplied via `h.Extra`.

The catalog is a subset of HTML, not a validator. Common fields include
`Class`, `Aria`, `Data` and `Ext`. Group ARIA attributes as in
`h.Button{Aria: &h.Aria{Label: "Mute", Pressed: "false"}}`.
HTML and SVG share the same `Aria` type. Empty strings omit individual attributes.
Use `new(false)`, `new(0)` or
`new("")` on pointer fields to distinguish an explicit value from omission.

For example, a checked radio button without a `value` submits `"on"`. To
submit an empty string instead, set `Value: new("")`:

```go
h.Input{Type: h.InputRadio, Name: "color", Value: new(""), Checked: true}
```

`Input.Value`, `Button.Value`, `Option.Value`, `Input.Pattern`, `Download`,
`Area.Alt` and `CrossOrigin` take `*string`. Use `new("Subscribe")` for a
literal, `&value` for a variable, or `nil` to omit the attribute.

`Pre` and `Textarea` account for the initial newline discarded by HTML
parsers. Pass the original text, including any leading line breaks.

## Inline event handlers

HTML and SVG elements accept an optional `On` field. Supply trusted JavaScript
as a literal or an untyped string constant. Keep dynamic text in `Data`:

```go
h.Form{
    Method: h.MethodPost,
    Action: "/delete",
    Data:   h.Data{"confirm": message},
    On:     &h.Events{Submit: "return window.confirm(this.dataset.confirm)"},
}
```

`h.Events` and `svg.Events` share the same type. Empty handlers are omitted.
An ordinary `string` variable cannot be assigned directly to a handler.
This is a guard against mistakes, not a sandbox: never decode untrusted
input into components or handlers. HTML escaping preserves the attribute
boundary; the browser still executes the code. Use external listeners if
your Content Security Policy disallows inline handlers.

## Additional HTML attributes

Prefer typed fields when available. For a missing text or boolean attribute,
pass `h.Extra` through `Ext`. It emits names in sorted order and escapes
values. An empty string emits `name=""`; omit a boolean key for false.

```go
h.Input{
    Type: h.InputText,
    Ext: h.Extra{"enterkeyhint": "next", "autocorrect": "off"},
}

h.Div{Ext: m.Attrs(
    h.Extra{"inert": ""},
    htmx.Attrs{Get: "/content", Swap: htmx.OuterHTML},
)}
```

Use fixed lowercase names, never names from user input. `Extra` cannot check
whether an attribute belongs on an element or how a browser or framework
interprets a new attribute. It rejects event handlers, `style`, `srcdoc`,
known URL attributes, HTMX and SSE prefixes, and use on SVG. Duplicate
attributes fail before the opening tag is written.

## Optional framework packages

The HTML and SVG packages do not depend on HTMX. Use `Ext` for a single
extension or `m.Attrs` to combine several in order:

```go
h.Div{
    Ext: m.Attrs(
        htmx.Attrs{Ext: "sse"},
        htmx.SSE{Connect: "/games/1/events", Swap: "events"},
    ),
    Data: h.Data{"refresh": "#board"},
}.With(
    h.Button{Ext: htmx.Attrs{Post: "/games/1/undo", Target: "#board"}, Text: "Undo"},
)
```

Any Go package can implement `m.Attributes` without changing the generator:

```go
type Widget struct {
    Label, Source string
}

func (a Widget) WriteAttributes(w m.AttributeWriter) error {
    w.Add("widget-label", a.Label)
    w.URL("widget-source", a.Source)
    return nil
}
```

Use `h.Div{Ext: Widget{Label: name, Source: "/items"}}`. Use fixed,
lowercase hyphenated names and `URL` for URL-valued attributes. `Add` and
`URL` omit empty strings; `Value` keeps them. `Flag` emits a boolean flag.
The writer escapes values and rejects invalid or duplicate names before
writing the opening tag. An extension can return its own error as well.

`Data` keys are lowercase suffixes containing letters, digits and hyphens.
`hx-` and `sse-` are reserved. Keep htmx expressions, script sources and
other executable configuration under application control. URL checks restrict
schemes, not origins. `Script` renders an external script with a closing tag;
inline script bodies and arbitrary CSS are outside this catalog.

## Inline SVG and the live board

`github.com/sj14/htmlements/svg` provides `SVG`, `G`, `Path`, `Circle`,
`Line`, `Rect`, `Text` and `Image` for inline SVG. Empty shapes render directly.
`Fill` and `Stroke` accept hex colors and alphabetic paint keywords, not
`url()` references. Only `svg.Image.Href` and `h.Img.Src` additionally accept
`data:image/png;base64,` with valid base64 and the PNG signature. The
application encodes its pixels; the library does not decode or verify the
entire image.

```go
svg.SVG{ViewBox: "0 0 456 456", Ext: htmx.Attrs{Target: "#board", Swap: htmx.OuterHTML}}.With(
    svg.Circle{
        CX: "228", CY: "228", R: "7", Fill: "#d0313a",
        Ext: htmx.Attrs{Post: "/throw", Vals: `{"number":"25","segment":"double"}`},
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

Use `htmx.Attrs.Confirm` for HTMX requests, not ordinary form submissions. For native
forms and camera coordinate calculations, use `Data` hooks and a delegated
listener in an external script so swapped elements work without inline code.

## Reusing static markup

`background, err := m.PreRender(ctx, surface())` renders once and returns a
component that replays those bytes. Check `err` before using it. The board
example shares the static SVG fields across requests and renders the heatmap
separately. Keep per-user content and translations outside a shared snapshot.

For library contributors: edit `internal/gen/spec.go`, run
`go generate ./html ./svg` and commit both generated files. CI checks them.

## Comparison benchmarks

The separate benchmark module checks byte-for-byte identical escaped HTML
before timing writes to `io.Discard`. `BenchmarkList` renders 10,000 headings.
`BenchmarkPage` renders a reading list with 0, 10 or 100 books, optional
authors, classes and POST forms. The generated templ fixtures are checked in.

Compare `combined` for total work per request. `build` constructs a view;
`render` reuses it. Where work happens varies: `m.For` builds rows during
rendering, while gomponents' `Map` constructs them up front. The pre-parsed
`html/template` baseline only has `render`, which includes all per-request
work. Fixture data and URL construction are outside the timed loops.

`BenchmarkElementCopy` isolates the cost of storing a concrete element in a
`Component` interface. `BenchmarkWith` uses already converted children to
measure just the cost of copying the child list.

```sh
cd benchmarks
go test -bench=. -benchmem
```

After editing a `.templ` file, regenerate it from that directory with
`go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate`.

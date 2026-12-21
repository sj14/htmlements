// Package html provides typed HTML elements. Only this package constructs tags.
package html

import (
	"context"
	"errors"
	"html"
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/sj14/htmlements"
)

func Text(value string) htmlements.Component {
	return text(html.EscapeString(value))
}

type text string

func (t text) Render(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := io.WriteString(w, string(t))
	return err
}

type element struct {
	open, close text
	children    []htmlements.Component
}

func (e element) Render(ctx context.Context, w io.Writer) error {
	if err := e.open.Render(ctx, w); err != nil {
		return err
	}
	for _, child := range e.children {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := child.Render(ctx, w); err != nil {
			return err
		}
	}
	return e.close.Render(ctx, w)
}

func attr(name, value string) string {
	if value == "" {
		return ""
	}
	return ` ` + name + `="` + html.EscapeString(value) + `"`
}

func Div(children ...htmlements.Component) htmlements.Component {
	return element{"<div>", "</div>", children}
}

type DivAttrs struct {
	ID, Class string
}

func (a DivAttrs) With(children ...htmlements.Component) htmlements.Component {
	open := "<div" + attr("id", a.ID) + attr("class", a.Class) + ">"
	return element{text(open), "</div>", children}
}

func H2(children ...htmlements.Component) htmlements.Component {
	return element{"<h2>", "</h2>", children}
}

func A(children ...htmlements.Component) htmlements.Component {
	return element{"<a>", "</a>", children}
}

type AAttrs struct {
	ID, Class, Href string
}

var ErrUnsafeURL = errors.New("html: expected a relative or HTTP(S) URL")

// With accepts relative references and HTTP(S) URLs. Invalid links return
// ErrUnsafeURL at render time, before the opening anchor is written.
func (a AAttrs) With(children ...htmlements.Component) htmlements.Component {
	u, err := url.Parse(a.Href)
	if err != nil || strings.TrimSpace(a.Href) != a.Href ||
		(u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		return htmlements.ComponentFunc(func(context.Context, io.Writer) error {
			return ErrUnsafeURL
		})
	}
	open := "<a" + attr("id", a.ID) + attr("class", a.Class) + attr("href", a.Href) + ">"
	return element{text(open), "</a>", children}
}

type InputType string

const (
	InputText     InputType = "text"
	InputEmail    InputType = "email"
	InputPassword InputType = "password"
	InputSubmit   InputType = "submit"
)

type Input struct {
	ID, Class, Name, Value, Placeholder string
	Type                                InputType
	Required                            bool
	MinLength                           *uint
}

func (i Input) Render(ctx context.Context, w io.Writer) error {
	tag := "<input" + attr("id", i.ID) + attr("class", i.Class) +
		attr("type", string(i.Type)) + attr("name", i.Name) +
		attr("value", i.Value) + attr("placeholder", i.Placeholder)
	if i.Required {
		tag += " required"
	}
	if i.MinLength != nil {
		tag += attr("minlength", strconv.FormatUint(uint64(*i.MinLength), 10))
	}
	return text(tag+">").Render(ctx, w)
}

func Form(children ...htmlements.Component) htmlements.Component {
	return element{"<form>", "</form>", children}
}

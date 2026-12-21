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
	HX        HX
}

func (a DivAttrs) With(children ...htmlements.Component) htmlements.Component {
	if !validURL(a.HX.Get) {
		return htmlements.ComponentFunc(unsafeURL)
	}
	open := "<div" + attr("id", a.ID) + attr("class", a.Class) + a.HX.attrs() + ">"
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

func unsafeURL(context.Context, io.Writer) error {
	return ErrUnsafeURL
}

func validURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && strings.TrimSpace(value) == value &&
		(u.Scheme == "" || u.Scheme == "http" || u.Scheme == "https")
}

// With accepts relative references and HTTP(S) URLs. Invalid links return
// ErrUnsafeURL at render time, before the opening anchor is written.
func (a AAttrs) With(children ...htmlements.Component) htmlements.Component {
	if !validURL(a.Href) {
		return htmlements.ComponentFunc(unsafeURL)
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
	AriaLabel, Autocapitalize           string
	Type                                InputType
	Required                            bool
	MinLength                           *uint
}

func (i Input) Render(ctx context.Context, w io.Writer) error {
	tag := "<input" + attr("id", i.ID) + attr("class", i.Class) +
		attr("type", string(i.Type)) + attr("name", i.Name) +
		attr("value", i.Value) + attr("placeholder", i.Placeholder) +
		attr("aria-label", i.AriaLabel) + attr("autocapitalize", i.Autocapitalize)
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

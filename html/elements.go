package html

import (
	"strings"

	"github.com/sj14/htmlements"
)

// HX configures htmx. Use application-defined expressions and selectors,
// never user input: htmx interprets these values after HTML decoding.
type HX struct {
	Get, Trigger, Target, Select, Swap string
}

func (hx HX) attrs() string {
	return attr("hx-get", hx.Get) + attr("hx-trigger", hx.Trigger) +
		attr("hx-target", hx.Target) + attr("hx-select", hx.Select) + attr("hx-swap", hx.Swap)
}

type FormMethod string

const (
	MethodPost FormMethod = "post"
	MethodGet  FormMethod = "get"
)

type Form struct {
	ID, Class, Action string
	Method            FormMethod
}

func (a Form) With(children ...htmlements.Component) htmlements.Component {
	if !validURL(a.Action) {
		return htmlements.ComponentFunc(unsafeURL)
	}
	open := "<form" + attr("id", a.ID) + attr("class", a.Class) +
		attr("method", string(a.Method)) + attr("action", a.Action) + ">"
	return element{text(open), "</form>", children}
}

type ButtonType string

const (
	ButtonSubmit ButtonType = "submit"
	ButtonButton ButtonType = "button"
	ButtonReset  ButtonType = "reset"
)

type Button struct {
	ID, Class string
	Type      ButtonType
}

func (a Button) With(children ...htmlements.Component) htmlements.Component {
	open := "<button" + attr("id", a.ID) + attr("class", a.Class) + attr("type", string(a.Type)) + ">"
	return element{text(open), "</button>", children}
}

type common struct{ ID, Class string }

func (a common) wrap(open, close string, children []htmlements.Component) htmlements.Component {
	if a.ID != "" || a.Class != "" {
		open = strings.TrimSuffix(open, ">") + attr("id", a.ID) + attr("class", a.Class) + ">"
	}
	return element{text(open), text(close), children}
}

type Section common
type H1 common
type H2 common
type P common
type Ul common
type Li common
type Span common

func (a Section) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<section>", "</section>", children)
}

func (a H1) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<h1>", "</h1>", children)
}

func (a H2) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<h2>", "</h2>", children)
}

func (a P) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<p>", "</p>", children)
}

func (a Ul) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<ul>", "</ul>", children)
}

func (a Li) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<li>", "</li>", children)
}

func (a Span) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("<span>", "</span>", children)
}

func (a Form) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a Section) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a Ul) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a Li) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a Button) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a H1) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a H2) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a P) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a Span) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

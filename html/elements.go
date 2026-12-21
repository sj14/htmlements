package html

import "github.com/sj14/htmlements"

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

type FormAttrs struct {
	ID, Class, Action string
	Method            FormMethod
}

func (a FormAttrs) With(children ...htmlements.Component) htmlements.Component {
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

type ButtonAttrs struct {
	ID, Class string
	Type      ButtonType
}

func (a ButtonAttrs) With(children ...htmlements.Component) htmlements.Component {
	open := "<button" + attr("id", a.ID) + attr("class", a.Class) + attr("type", string(a.Type)) + ">"
	return element{text(open), "</button>", children}
}

type common struct{ ID, Class string }

func (a common) wrap(tag string, children []htmlements.Component) htmlements.Component {
	open := "<" + tag + attr("id", a.ID) + attr("class", a.Class) + ">"
	return element{text(open), text("</" + tag + ">"), children}
}

type SectionAttrs common
type H1Attrs common
type H2Attrs common
type PAttrs common
type UlAttrs common
type LiAttrs common
type SpanAttrs common

func (a SectionAttrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("section", children)
}

func (a H1Attrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("h1", children)
}

func (a H2Attrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("h2", children)
}

func (a PAttrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("p", children)
}

func (a UlAttrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("ul", children)
}

func (a LiAttrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("li", children)
}

func (a SpanAttrs) With(children ...htmlements.Component) htmlements.Component {
	return common(a).wrap("span", children)
}

func (a ButtonAttrs) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a H1Attrs) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a H2Attrs) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a PAttrs) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

func (a SpanAttrs) Text(value string) htmlements.Component {
	return a.With(Text(value))
}

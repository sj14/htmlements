// Package htmx adds HTMX and SSE attributes to HTML and inline SVG.
// Expressions and selectors must come from the application, not user input.
package htmx

import "github.com/sj14/htmlements"

type Swap string

const (
	InnerHTML   Swap = "innerHTML"
	OuterHTML   Swap = "outerHTML"
	BeforeBegin Swap = "beforebegin"
	AfterBegin  Swap = "afterbegin"
	BeforeEnd   Swap = "beforeend"
	AfterEnd    Swap = "afterend"
	Delete      Swap = "delete"
	None        Swap = "none"
)

type Attrs struct {
	Get, Post, Put, Patch, Delete                                 string
	Trigger, Target, Select                                       string
	Swap                                                          Swap
	Ext, Include, Confirm, Vals, Sync, PushURL, Preserve, SwapOOB string
}

func (a Attrs) WriteAttributes(w htmlements.AttributeWriter) error {
	w.URL("hx-get", a.Get)
	w.URL("hx-post", a.Post)
	w.URL("hx-put", a.Put)
	w.URL("hx-patch", a.Patch)
	w.URL("hx-delete", a.Delete)
	w.Add("hx-trigger", a.Trigger)
	w.Add("hx-target", a.Target)
	w.Add("hx-select", a.Select)
	w.Add("hx-swap", string(a.Swap))
	w.Add("hx-ext", a.Ext)
	w.Add("hx-include", a.Include)
	w.Add("hx-confirm", a.Confirm)
	w.Add("hx-vals", a.Vals)
	w.Add("hx-sync", a.Sync)
	w.URL("hx-push-url", a.PushURL)
	w.Add("hx-preserve", a.Preserve)
	w.Add("hx-swap-oob", a.SwapOOB)
	return nil
}

type SSE struct {
	Connect, Swap string
}

func (s SSE) WriteAttributes(w htmlements.AttributeWriter) error {
	w.URL("sse-connect", s.Connect)
	w.Add("sse-swap", s.Swap)
	return nil
}

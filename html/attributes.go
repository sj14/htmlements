package html

import (
	"errors"
	"fmt"
	"html"
	"maps"
	"net/url"
	"slices"
	"strings"
)

var (
	ErrUnsafeURL = errors.New("html: expected a relative or HTTP(S) URL")
	ErrDataName  = errors.New("html: invalid or reserved data attribute name")
)

// Data holds data-* attributes keyed by lowercase suffix, e.g. "sound-id".
// Use HX and SSE for attributes interpreted by htmx.
type Data map[string]string

// HX expressions and selectors must come from the application, not user input.
// htmx interprets them after HTML decoding.
type HX struct {
	Get, Post, Trigger, Target, Select, Swap                      string
	Ext, Include, Confirm, Vals, Sync, PushURL, Preserve, SwapOOB string
}

type SSE struct {
	Connect, Swap string
}

type attributes struct {
	buf strings.Builder
	err error
}

func (b *attributes) value(name, value string) {
	b.buf.WriteString(` ` + name + `="`)
	b.buf.WriteString(html.EscapeString(value))
	b.buf.WriteByte('"')
}

func (b *attributes) add(name, value string) {
	if value != "" {
		b.value(name, value)
	}
}

func (b *attributes) flag(name string, enabled bool) {
	if enabled {
		b.buf.WriteString(" " + name)
	}
}

func optional[T int | uint | string | bool](b *attributes, name string, value *T) {
	if value != nil {
		b.value(name, fmt.Sprint(*value))
	}
}

func (b *attributes) url(name, value string) {
	if value == "" {
		return
	}
	u, err := url.Parse(value)
	if err != nil || strings.TrimSpace(value) != value ||
		(u.Scheme != "" && u.Scheme != "http" && u.Scheme != "https") {
		b.err = ErrUnsafeURL
		return
	}
	b.value(name, value)
}

func validDataName(name string) bool {
	if name == "" || strings.HasPrefix(name, "hx-") || strings.HasPrefix(name, "sse-") {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func (b *attributes) extensions(data Data, hx *HX, sse *SSE) {
	if len(data) > 0 {
		for _, name := range slices.Sorted(maps.Keys(data)) {
			if !validDataName(name) {
				b.err = ErrDataName
				return
			}
			b.value("data-"+name, data[name])
		}
	}
	b.url("hx-get", hx.Get)
	b.url("hx-post", hx.Post)
	b.add("hx-trigger", hx.Trigger)
	b.add("hx-target", hx.Target)
	b.add("hx-select", hx.Select)
	b.add("hx-swap", hx.Swap)
	b.add("hx-ext", hx.Ext)
	b.add("hx-include", hx.Include)
	b.add("hx-confirm", hx.Confirm)
	b.add("hx-vals", hx.Vals)
	b.add("hx-sync", hx.Sync)
	b.url("hx-push-url", hx.PushURL)
	b.add("hx-preserve", hx.Preserve)
	b.add("hx-swap-oob", hx.SwapOOB)
	b.url("sse-connect", sse.Connect)
	b.add("sse-swap", sse.Swap)
}

func (b *attributes) open(tag string) (text, error) {
	if b.err != nil {
		return "", b.err
	}
	if b.buf.Len() == 0 {
		return text(tag), nil
	}
	return text(strings.TrimSuffix(tag, ">") + b.buf.String() + ">"), nil
}

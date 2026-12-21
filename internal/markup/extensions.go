package markup

import (
	"fmt"
	"strings"

	m "github.com/sj14/htmlements"
)

type extensionWriter struct{ b Builder }

func validAttributeName(name string) bool {
	prefix, suffix, _ := strings.Cut(name, "-")
	return validName(name) && name[0] >= 'a' && name[0] <= 'z' &&
		!strings.HasPrefix(name, "on") && name != "http-equiv" &&
		(prefix != "data" || validDataName(suffix))
}

func (w *extensionWriter) reject(name string) {
	w.b.err = fmt.Errorf("%w: %q", m.ErrAttributeName, name)
}

func (w *extensionWriter) valid(name string) bool {
	_, suffix, _ := strings.Cut(name, "-")
	if suffix == "" || !validAttributeName(name) {
		w.reject(name)
		return false
	}
	return true
}

// Plain text escaping is insufficient for URLs, embedded markup, CSS and
// executable configuration. Keep those on their dedicated rendering paths.
func (w *extensionWriter) HTML(name, value string) {
	if w.b.svg || !validAttributeName(name) || strings.HasPrefix(name, "hx-") || strings.HasPrefix(name, "sse-") {
		w.reject(name)
		return
	}
	switch name {
	case "style", "srcdoc", "nonce", "is",
		"action", "archive", "attributionsrc", "background", "cite", "classid",
		"code", "codebase", "data", "dynsrc", "formaction", "href", "imagesrcset",
		"itemid", "longdesc", "lowsrc", "manifest", "ping", "poster", "profile",
		"src", "srcset", "usemap":
		w.reject(name)
	default:
		w.b.Value(name, value)
	}
}

func (w *extensionWriter) Add(name, value string) {
	if value != "" {
		w.Value(name, value)
	}
}

func (w *extensionWriter) Value(name, value string) {
	if w.valid(name) {
		w.b.Value(name, value)
	}
}

func (w *extensionWriter) Flag(name string, enabled bool) {
	if enabled && w.valid(name) {
		w.b.Flag(name, true)
	}
}

func (w *extensionWriter) URL(name, value string) {
	if value != "" && w.valid(name) {
		w.b.URL(name, value)
	}
}

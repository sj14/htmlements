package markup

import (
	"fmt"
	"strings"

	m "github.com/sj14/htmlements"
)

// Keep extension attributes separate from native fields and raw markup.
type extensionWriter struct{ b Builder }

func (w *extensionWriter) valid(name string) bool {
	prefix, suffix, _ := strings.Cut(name, "-")
	if !validName(name) || suffix == "" || name[0] < 'a' || name[0] > 'z' ||
		strings.HasPrefix(name, "on") || name == "http-equiv" ||
		(prefix == "data" && !validDataName(suffix)) {
		w.b.err = fmt.Errorf("%w: %q", m.ErrAttributeName, name)
		return false
	}
	return true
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

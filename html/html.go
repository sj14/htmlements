// Package html provides typed HTML elements.
package html

//go:generate go run ../internal/gen html

import (
	"html"
	"strings"

	"github.com/sj14/htmlements"
	"github.com/sj14/htmlements/internal/markup"
)

type Data = markup.Data
type Style = markup.Style

var (
	ErrUnsafeURL    = htmlements.ErrUnsafeURL
	ErrDataName     = markup.ErrDataName
	ErrInvalidStyle = markup.ErrInvalidStyle
)

func Text(value string) htmlements.Component {
	return markup.Text(html.EscapeString(value))
}

func Doctype() htmlements.Component {
	return markup.Text("<!doctype html>")
}

// Classes joins nonempty class lists in source order without splitting
// Tailwind expressions or removing duplicates.
func Classes(parts ...string) string {
	var out strings.Builder
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(part)
	}
	return out.String()
}

func ClassIf(enabled bool, classes string) string {
	if enabled {
		return classes
	}
	return ""
}

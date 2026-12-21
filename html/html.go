// Package html provides typed HTML elements.
package html

//go:generate go run ../internal/gen html

import (
	"html"
	"strings"

	"github.com/sj14/htmlements"
	"github.com/sj14/htmlements/internal/markup"
)

type Aria = markup.Aria
type Events = markup.Events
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

// HTML parsers discard one initial newline in pre and textarea. Supply it
// ourselves when the text starts with a line break or a streamed child
// could start with one. The parser normalizes CR and CRLF to LF.
func preserveLeadingNewline(open markup.Text, text string, children int) markup.Text {
	if strings.HasPrefix(text, "\n") || strings.HasPrefix(text, "\r") || (text == "" && children > 0) {
		return open + "\n"
	}
	return open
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

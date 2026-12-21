package html

import (
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"
)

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

// Style permits hex colors, animation timings, and numeric custom properties.
// Unsupported values cause Render to return ErrInvalidStyle before the tag.
type Style struct {
	Color, BackgroundColor            string
	AnimationDuration, AnimationDelay string
	Vars                              map[string]string
}

var (
	ErrInvalidStyle = errors.New("html: unsupported CSS value or property name")
	hexColor        = regexp.MustCompile(`^#(?:[0-9a-fA-F]{3,4}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)
	duration        = regexp.MustCompile(`^(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)m?s$`)
	delay           = regexp.MustCompile(`^-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)m?s$`)
	varName         = regexp.MustCompile(`^--[a-zA-Z_][a-zA-Z0-9_-]*$`)
	varValue        = regexp.MustCompile(`^-?(?:[0-9]+(?:\.[0-9]+)?|\.[0-9]+)(?:px|rem|em|%|s|ms)?$`)
)

func (b *attributes) style(s *Style) {
	if s == nil {
		return
	}
	var css strings.Builder
	add := func(name, value string, pattern *regexp.Regexp) {
		if value == "" {
			return
		}
		if !pattern.MatchString(value) {
			b.err = ErrInvalidStyle
			return
		}
		if css.Len() > 0 {
			css.WriteByte(';')
		}
		css.WriteString(name)
		css.WriteByte(':')
		css.WriteString(value)
	}
	add("color", s.Color, hexColor)
	add("background-color", s.BackgroundColor, hexColor)
	add("animation-duration", s.AnimationDuration, duration)
	add("animation-delay", s.AnimationDelay, delay)
	for _, name := range slices.Sorted(maps.Keys(s.Vars)) {
		if !varName.MatchString(name) {
			b.err = ErrInvalidStyle
			return
		}
		add(name, s.Vars[name], varValue)
	}
	b.add("style", css.String())
}

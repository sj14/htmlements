// Package svg provides typed inline SVG components.
package svg

//go:generate go run ../internal/gen svg

import (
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

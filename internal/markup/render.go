// Package markup implements shared HTML and SVG rendering.
package markup

import (
	"context"
	"html"
	"io"

	"github.com/sj14/htmlements"
)

// Text is already escaped.
type Text string

func (t Text) Render(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := io.WriteString(w, string(t))
	return err
}

func Render(ctx context.Context, w io.Writer, open, close Text, value string, children []htmlements.Component) error {
	if err := open.Render(ctx, w); err != nil {
		return err
	}
	if value != "" {
		if err := Text(html.EscapeString(value)).Render(ctx, w); err != nil {
			return err
		}
	}
	if err := htmlements.Fragment(children...).Render(ctx, w); err != nil {
		return err
	}
	return close.Render(ctx, w)
}

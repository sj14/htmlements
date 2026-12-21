// Package html provides typed HTML elements.
package html

//go:generate go run ../internal/gen

import (
	"context"
	"html"
	"io"

	"github.com/sj14/htmlements"
)

func Text(value string) htmlements.Component {
	return text(html.EscapeString(value))
}

func Doctype() htmlements.Component {
	return text("<!doctype html>")
}

type text string

func (t text) Render(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := io.WriteString(w, string(t))
	return err
}

type renderError struct{ err error }

func (e renderError) Render(context.Context, io.Writer) error { return e.err }

func renderElement(ctx context.Context, w io.Writer, open, close text, value string, children htmlements.Children) error {
	if err := open.Render(ctx, w); err != nil {
		return err
	}
	if value != "" {
		if err := text(html.EscapeString(value)).Render(ctx, w); err != nil {
			return err
		}
	}
	if err := children.Render(ctx, w); err != nil {
		return err
	}
	return close.Render(ctx, w)
}

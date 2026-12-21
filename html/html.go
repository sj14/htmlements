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

type element struct {
	open, close text
	children    []htmlements.Component
}

func (e element) Render(ctx context.Context, w io.Writer) error {
	if err := e.open.Render(ctx, w); err != nil {
		return err
	}
	for _, child := range e.children {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := child.Render(ctx, w); err != nil {
			return err
		}
	}
	return e.close.Render(ctx, w)
}

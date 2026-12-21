// Package htmlements composes streaming HTML components.
package htmlements

import (
	"context"
	"io"
	"iter"
	"slices"
)

type Component interface {
	Render(context.Context, io.Writer) error
}

type ComponentFunc func(context.Context, io.Writer) error

func (f ComponentFunc) Render(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return f(ctx, w)
}

// For builds one component at a time during rendering.
func For[T any](items []T, build func(T) Component) Component {
	return Each(slices.Values(items), build)
}

// Each consumes items during rendering. A single-use sequence makes
// the resulting component single-use too.
func Each[T any](items iter.Seq[T], build func(T) Component) Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for item := range items {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := build(item).Render(ctx, w); err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
}

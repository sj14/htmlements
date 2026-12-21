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

// If renders child only when show is true. Go evaluates child either way;
// use an ordinary if statement when construction itself must be conditional.
func If(show bool, child Component) Component {
	if show {
		return child
	}
	return ComponentFunc(func(context.Context, io.Writer) error { return nil })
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

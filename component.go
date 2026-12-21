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

// WithContext builds the view for each render, e.g. using request-local translations.
func WithContext(build func(context.Context) Component) Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return build(ctx).Render(ctx, w)
	})
}

// Children renders siblings in order without an enclosing HTML element.
type Children []Component

func (children Children) Render(ctx context.Context, w io.Writer) error {
	for _, child := range children {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := child.Render(ctx, w); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// Fragment groups siblings without an enclosing HTML element.
func Fragment(children ...Component) Component {
	return Children(children)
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
func For[T any, C Component](items []T, build func(T) C) Component {
	return Each(slices.Values(items), build)
}

// Each consumes items during rendering. A single-use sequence makes
// the resulting component single-use too.
func Each[T any, C Component](items iter.Seq[T], build func(T) C) Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for item := range items {
			if err := renderItem(ctx, w, item, build); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
}

// EachErr stops on the first source or rendering error. A value paired
// with a non-nil error is not rendered.
func EachErr[T any, C Component](items iter.Seq2[T, error], build func(T) C) Component {
	return ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for item, err := range items {
			if err != nil {
				return err
			}
			if err := renderItem(ctx, w, item, build); err != nil {
				return err
			}
		}
		return ctx.Err()
	})
}

func renderItem[T any, C Component](ctx context.Context, w io.Writer, item T, build func(T) C) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := build(item).Render(ctx, w); err != nil {
		return err
	}
	// Stop the producer before it fetches another item.
	return ctx.Err()
}

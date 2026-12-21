package htmlements_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type oneWrite struct{ out strings.Builder }

func (w *oneWrite) Write(p []byte) (int, error) {
	if w.out.Len() > 0 {
		return 0, io.ErrClosedPipe
	}
	return w.out.Write(p)
}

func TestEachStreamsAndStops(t *testing.T) {
	var w oneWrite
	items := func(yield func(string) bool) {
		if !yield("first") || w.out.String() != "first" {
			t.Fatal("first item not rendered before requesting the second")
		}
		if yield("second") {
			t.Fatal("iterator continued after write error")
		}
	}
	list := m.Each(items, h.Text)
	if err := list.Render(t.Context(), &w); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestForCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	built := 0
	list := m.For([]int{1, 2}, func(int) m.Component {
		built++
		return m.ComponentFunc(func(context.Context, io.Writer) error {
			cancel()
			return nil
		})
	})
	if built != 0 {
		t.Fatal("eager construction")
	}
	if err := list.Render(ctx, io.Discard); err != context.Canceled || built != 1 {
		t.Fatalf("built %d, error %v", built, err)
	}
}

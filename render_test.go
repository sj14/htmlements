package htmlements_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
	"github.com/sj14/htmlements/htmx"
)

func TestFragmentUsesRequestContext(t *testing.T) {
	type labelKey struct{}
	view := m.WithContext(func(ctx context.Context) m.Component {
		return m.Fragment(
			h.H2{Text: ctx.Value(labelKey{}).(string)},
			h.Div{ID: "board", Ext: htmx.Attrs{SwapOOB: "innerHTML"}, Text: "180"},
		)
	})
	for _, label := range []string{"Spiel", "Game"} {
		ctx := context.WithValue(t.Context(), labelKey{}, label)
		r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		if err := m.Render(w, r, http.StatusCreated, view); err != nil {
			t.Fatal(err)
		}
		if w.Code != http.StatusCreated || w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Fatal(w.Code, w.Header())
		}
		if w.Body.String() != `<h2>`+label+`</h2><div id="board" hx-swap-oob="innerHTML">180</div>` {
			t.Fatal(w.Body.String())
		}
	}
}

func TestSourceErrorStopsFragment(t *testing.T) {
	failed := errors.New("source failed")
	names := func(yield func(string, error) bool) {
		if yield("Alice", nil) && yield("Bob", failed) {
			t.Fatal("requested more data after source error")
		}
	}
	view := m.Fragment(m.EachErr(names, h.Text), h.Text("done"))
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	err := m.Render(w, r, http.StatusOK, view)
	if !errors.Is(err, failed) || w.Body.String() != "Alice" {
		t.Fatal(w.Body.String(), err)
	}
}

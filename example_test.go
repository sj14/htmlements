package htmlements_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func ExampleComponent() {
	account := func(name string) m.Component {
		if name == "" {
			return h.A{Href: "/login", Text: "Sign in"}
		}
		return h.Span{Text: "Hello, "}.With(h.Strong{Text: name})
	}

	for _, name := range []string{"", "Lee & Sam"} {
		view := h.Nav{}.With(account(name))
		if err := view.Render(context.Background(), os.Stdout); err != nil {
			panic(err)
		}
		fmt.Println()
	}
	// Output:
	// <nav><a href="/login">Sign in</a></nav>
	// <nav><span>Hello, <strong>Lee &amp; Sam</strong></span></nav>
}

func ExampleComponentFunc() {
	// Adapt a function that can fail while obtaining the view's data.
	heading := func(load func(context.Context) (string, error)) m.Component {
		return m.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			title, err := load(ctx)
			if err != nil {
				return err
			}
			return h.H1{Text: title}.Render(ctx, w)
		})
	}

	view := heading(func(context.Context) (string, error) {
		return "Books & magazines", nil
	})
	if err := view.Render(context.Background(), os.Stdout); err != nil {
		panic(err)
	}
	// Output: <h1>Books &amp; magazines</h1>
}

func ExampleWithContext() {
	type languageKey struct{}
	// Build once. Each render reads the language from its own request.
	view := m.WithContext(func(ctx context.Context) m.Component {
		if ctx.Value(languageKey{}) == "de" {
			return h.H1{Lang: "de", Text: "Willkommen"}
		}
		return h.H1{Lang: "en", Text: "Welcome"}
	})

	for _, lang := range []string{"de", "en"} {
		ctx := context.WithValue(context.Background(), languageKey{}, lang)
		r := httptest.NewRequestWithContext(ctx, http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		if err := m.Render(w, r, http.StatusOK, view); err != nil {
			panic(err)
		}
		fmt.Println(w.Code, w.Body.String())
	}
	// Output:
	// 200 <h1 lang="de">Willkommen</h1>
	// 200 <h1 lang="en">Welcome</h1>
}

package main

import (
	"context"
	"fmt"
	"log"
	"os"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

func profile(name string) m.Component {
	return h.Div{Class: "profile"}.With(
		h.H2{}.Text(name),
		h.A{Href: "/profile"}.Text("Profile"),
	)
}

func names(yield func(string) bool) {
	for i := range 10000 {
		if !yield(fmt.Sprintf("User %d", i)) {
			return
		}
	}
}

func main() {
	page := h.Div{}.With(
		profile("Alice & Bob"),
		h.Form{}.With(
			h.Input{Type: h.InputEmail, Name: "email", Required: true},
			h.Input{Type: h.InputSubmit, Value: "Subscribe"},
		),
		m.Each(names, profile),
	)
	if err := page.Render(context.Background(), os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// Command board demonstrates HTMX SVG hits and a shared SSE scoreboard.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"maps"
	"net/http"
	"path/filepath"
	"strconv"
	"sync"

	m "github.com/sj14/htmlements"
)

type game struct {
	background m.Component
	mu         sync.Mutex
	score      int
	last       *field
	hits       map[*field]int
	listeners  map[chan struct{}]bool
}

func (g *game) currentBoard() m.Component {
	g.mu.Lock()
	last, hits := g.last, maps.Clone(g.hits)
	g.mu.Unlock()
	return board(g.background, last, hits)
}

func (g *game) record(f *field) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.last = f
	if f == nil {
		g.score = 0
		clear(g.hits)
	} else {
		g.score += f.points()
		g.hits[f]++
	}
	for notify := range g.listeners {
		select {
		case notify <- struct{}{}:
		default: // A pending update already reads the latest score.
		}
	}
}

func (g *game) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	notify := make(chan struct{}, 1)
	g.mu.Lock()
	g.listeners[notify] = true
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		delete(g.listeners, notify)
		g.mu.Unlock()
	}()
	controller := http.NewResponseController(w)
	for {
		g.mu.Lock()
		score := g.score
		g.mu.Unlock()
		if _, err := fmt.Fprintf(w, "event: score\ndata: %d\n\n", score); err != nil {
			return
		}
		if err := controller.Flush(); err != nil {
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-notify:
		}
	}
}

func render(w http.ResponseWriter, r *http.Request, view m.Component) {
	if err := m.Render(w, r, http.StatusOK, view); err != nil {
		log.Print(err)
	}
}

func routes(assets string) (http.Handler, error) {
	background, err := m.PreRender(context.Background(), surface())
	if err != nil {
		return nil, err
	}
	g := &game{background: background, listeners: make(map[chan struct{}]bool), hits: make(map[*field]int)}
	mux := http.NewServeMux()
	for _, name := range []string{"htmx.min.js", "htmx-ext-sse.min.js"} {
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, filepath.Join(assets, name))
		})
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		render(w, r, page(g.currentBoard()))
	})
	mux.HandleFunc("GET /events", g.events)
	mux.HandleFunc("POST /throw", func(w http.ResponseWriter, r *http.Request) {
		number, err := strconv.Atoi(r.PostFormValue("number"))
		segment := r.PostFormValue("segment")
		for i := range fields {
			f := &fields[i]
			if err == nil && f.number == number && f.segment == segment {
				g.record(f)
				render(w, r, g.currentBoard())
				return
			}
		}
		http.Error(w, "invalid field", http.StatusBadRequest)
	})
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		g.record(nil)
		render(w, r, g.currentBoard())
	})
	return http.NewCrossOriginProtection().Handler(mux), nil
}

func main() {
	assets := flag.String("assets", ".", "directory containing htmx.min.js and htmx-ext-sse.min.js")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	handler, err := routes(*assets)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, handler))
}

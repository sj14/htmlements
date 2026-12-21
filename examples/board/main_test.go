package main

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	m "github.com/sj14/htmlements"
)

func TestLiveScore(t *testing.T) {
	handler, err := routes(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()
	client := server.Client()
	client.Timeout = 10 * time.Second
	events, err := client.Get(server.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer events.Body.Close()
	stream := bufio.NewReader(events.Body)
	expectScore := func(score string) {
		t.Helper()
		want := "event: score\ndata: " + score + "\n\n"
		got := make([]byte, len(want))
		if _, err := io.ReadFull(stream, got); err != nil || string(got) != want {
			t.Fatalf("event %q: %v", got, err)
		}
	}
	expectScore("0")
	post := func(path, number, segment string, status int) string {
		t.Helper()
		res, err := client.PostForm(server.URL+path, url.Values{"number": {number}, "segment": {segment}})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != status {
			t.Fatal(res.Status, err)
		}
		return string(body)
	}
	post("/throw", "25", "triple", http.StatusBadRequest)
	body := post("/throw", "20", "triple", http.StatusOK)
	if !strings.HasPrefix(body, `<div id="board">`) || !strings.Contains(body, "data:image/png;base64,") {
		t.Fatal("expected a board fragment with an embedded heatmap")
	}
	expectScore("60")
	post("/throw", "25", "double", http.StatusOK)
	expectScore("110")
	post("/reset", "", "", http.StatusOK)
	expectScore("0")
}

func BenchmarkBoard(b *testing.B) {
	background, err := m.PreRender(b.Context(), surface())
	if err != nil {
		b.Fatal(err)
	}
	last := &fields[0]
	hits := map[*field]int{last: 2, &fields[1]: 1}
	b.Run("live", func(b *testing.B) {
		live := surface()
		for b.Loop() {
			if err := board(live, nil, nil).Render(b.Context(), io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("prerendered", func(b *testing.B) {
		for b.Loop() {
			if err := board(background, nil, nil).Render(b.Context(), io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("heatmap", func(b *testing.B) {
		for b.Loop() {
			if err := board(background, last, hits).Render(b.Context(), io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
}

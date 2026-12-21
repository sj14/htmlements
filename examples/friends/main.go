// A standalone view inspired by darts-o-mat's friends.templ.
// Local data, English labels and simple styles replace the application shell.
package main

import (
	"context"
	"log"
	"os"

	h "github.com/sj14/htmlements/html"
)

type FriendList struct {
	Incoming, Friends, Outgoing []Friend
}

type Friend struct {
	AccountID                int64
	Name, Username, Presence string
}

const (
	primary   = "rounded-xl bg-emerald-600 px-3 py-2"
	danger    = "rounded-xl bg-red-600 px-3 py-2"
	secondary = "rounded-xl bg-white/10 px-3 py-2"
	glow      = "border-sky-400/50 [--glow-color:var(--color-sky-400)] animate-glow"
)

func panel(title, extra string, body Component) Component {
	class := "rounded-3xl border border-white/10 bg-pub-900 p-5 shadow-xl shadow-black/30"
	if extra != "" {
		class += " " + extra
	}
	return h.SectionAttrs{Class: class}.With(
		h.H2Attrs{Class: "mb-3 font-display text-2xl font-extrabold uppercase"}.Text(title),
		body,
	)
}

func presenceBadge(status string) Component {
	colors := "bg-white/10 text-white/50"
	switch status {
	case "Playing":
		colors = "bg-amber-400/20 text-amber-300"
	case "Online":
		colors = "bg-board-green/25 text-emerald-300"
	}
	return h.SpanAttrs{Class: "ml-2 rounded-full px-2 " + colors}.Text(status)
}

func main() {
	list := FriendList{
		Incoming: []Friend{{1, "Alice", "alice", ""}},
		Friends: []Friend{
			{2, "Bob", "Bob", "Online"},
			{3, "Kim", "kim180", "Playing"},
			{4, "Alex", "alex", "Offline"},
		},
		Outgoing: []Friend{{5, "Charlie", "charlie", ""}},
	}
	if err := Friends(list, "", "Request sent.").Render(context.Background(), os.Stdout); err != nil {
		log.Fatal(err)
	}
}

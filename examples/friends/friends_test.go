package main

import (
	"strings"
	"testing"
)

func TestFriends(t *testing.T) {
	list := FriendList{
		Incoming: []Friend{{1, "<Alice>", "alice", ""}},
		Friends:  []Friend{{2, "Bob", "Bob", "Online"}},
		Outgoing: []Friend{{3, "Kim", "Kim", ""}},
	}
	var out strings.Builder
	if err := Friends(list, "", "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, part := range []string{
		`method="post" action="/friends"`, `aria-label="Username"`, `&lt;Alice&gt;`, `@alice`,
		`/friends/1/accept`, `/friends/1/remove`, `/friends/2/remove`, `/friends/3/remove`,
		`>Accept<`, `>Decline<`, `>Remove<`, `>Withdraw<`, `>Online<`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %s", part)
		}
	}
	if strings.Contains(got, "@Bob") || strings.Count(got, "<form ") != 5 {
		t.Error("unexpected duplicate username or action count")
	}
}

func TestEmptyFriendsStillPolls(t *testing.T) {
	var out strings.Builder
	if err := Friends(FriendList{}, "", "").Render(t.Context(), &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "No friends yet") || strings.Count(got, "<section ") != 1 {
		t.Fatal(got)
	}
	for _, part := range []string{`id="friend-list"`, `hx-get="/friends"`, `hx-trigger="every 30s"`, `hx-select="#friend-list"`, `hx-target="this"`, `hx-swap="outerHTML"`} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %s", part)
		}
	}
}

package main

import (
	"fmt"

	m "github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type Component = m.Component

func Friends(list FriendList, errMsg, info string) Component {
	return h.Div{Class: "mx-auto flex max-w-3xl flex-col gap-6"}.With(
		requestForm(errMsg, info),
		m.If(len(list.Incoming) > 0,
			panel("Requests to you", glow, rows(list.Incoming, accept, decline)),
		),
		friendList(list.Friends),
		m.If(len(list.Outgoing) > 0,
			panel("Sent requests", "", rows(list.Outgoing, withdraw)),
		),
	)
}

func friendList(friends []Friend) Component {
	current := h.P{Class: "text-white/50"}.Text("No friends yet")
	if len(friends) > 0 {
		current = rows(friends, remove)
	}
	return h.Div{
		ID: "friend-list",
		HX: h.HX{
			Get: "/friends", Trigger: "every 30s",
			Target: "this", Select: "#friend-list", Swap: "outerHTML",
		},
	}.With(panel("Your friends", "", current))
}

func requestForm(errMsg, info string) Component {
	return h.Div{}.With(
		h.H1{Class: "font-display text-4xl font-extrabold uppercase"}.Text("Friends"),
		h.P{Class: "mb-6 text-white/60"}.Text("Send a friend request by username."),
		m.If(errMsg != "", h.P{Class: "text-red-300"}.Text(errMsg)),
		m.If(info != "", h.P{Class: "text-emerald-300"}.Text(info)),
		h.Form{Method: h.MethodPost, Action: "/friends", Class: "flex gap-2"}.With(
			h.Input{
				Type: h.InputText, Name: "username", Class: "rounded-xl bg-white/10 px-3",
				Placeholder: "Username", AriaLabel: "Username", Autocapitalize: "none", Required: true,
			},
			h.Button{Type: h.ButtonSubmit, Class: primary + " shrink-0"}.Text("Send request"),
		),
	)
}

func rows(friends []Friend, actions ...action) Component {
	return h.Ul{Class: "divide-y divide-white/10"}.With(
		m.For(friends, func(f Friend) Component {
			return friendItem(f, actions)
		}),
	)
}

func friendItem(f Friend, actions []action) Component {
	return h.Li{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
		h.Span{}.With(
			h.Span{Class: "font-display text-2xl font-semibold uppercase"}.Text(f.Name),
			m.If(f.Name != f.Username, h.Span{Class: "text-white/40"}.Text("@"+f.Username)),
			m.If(f.Presence != "", presenceBadge(f.Presence)),
		),
		h.Span{Class: "flex gap-2"}.With(
			m.For(actions, func(a action) Component { return a.form(f.AccountID) }),
		),
	)
}

type action struct{ path, label, class string }

var (
	accept   = action{"accept", "Accept", primary}
	decline  = action{"remove", "Decline", danger}
	remove   = action{"remove", "Remove", danger}
	withdraw = action{"remove", "Withdraw", secondary}
)

func (a action) form(id int64) Component {
	path := fmt.Sprintf("/friends/%d/%s", id, a.path)
	return h.Form{Method: h.MethodPost, Action: path}.With(
		h.Button{Type: h.ButtonSubmit, Class: a.class + " text-sm"}.Text(a.label),
	)
}

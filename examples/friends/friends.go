package main

import (
	"fmt"

	"github.com/sj14/htmlements"
	h "github.com/sj14/htmlements/html"
)

type Component = htmlements.Component

func Friends(list FriendList, errMsg, info string) Component {
	sections := []Component{requestForm(errMsg, info)}
	if len(list.Incoming) > 0 {
		sections = append(sections, panel("Requests to you", glow,
			rows(list.Incoming, accept, decline),
		))
	}

	current := h.PAttrs{Class: "text-white/50"}.Text("No friends yet")
	if len(list.Friends) > 0 {
		current = rows(list.Friends, remove)
	}
	poll := h.DivAttrs{
		ID: "friend-list",
		HX: h.HX{
			Get: "/friends", Trigger: "every 30s",
			Target: "this", Select: "#friend-list", Swap: "outerHTML",
		},
	}
	sections = append(sections, poll.With(panel("Your friends", "", current)))

	if len(list.Outgoing) > 0 {
		sections = append(sections, panel("Sent requests", "", rows(list.Outgoing, withdraw)))
	}
	return h.DivAttrs{Class: "mx-auto flex max-w-3xl flex-col gap-6"}.With(sections...)
}

func requestForm(errMsg, info string) Component {
	header := []Component{
		h.H1Attrs{Class: "font-display text-4xl font-extrabold uppercase"}.Text("Friends"),
		h.PAttrs{Class: "mb-6 text-white/60"}.Text("Send a friend request by username."),
	}
	if errMsg != "" {
		header = append(header, h.PAttrs{Class: "text-red-300"}.Text(errMsg))
	}
	if info != "" {
		header = append(header, h.PAttrs{Class: "text-emerald-300"}.Text(info))
	}
	form := h.FormAttrs{Method: h.MethodPost, Action: "/friends", Class: "flex gap-2"}.With(
		h.Input{
			Type: h.InputText, Name: "username", Class: "rounded-xl bg-white/10 px-3",
			Placeholder: "Username", AriaLabel: "Username", Autocapitalize: "none", Required: true,
		},
		h.ButtonAttrs{Type: h.ButtonSubmit, Class: primary + " shrink-0"}.Text("Send request"),
	)
	return h.Div(append(header, form)...)
}

func rows(friends []Friend, actions ...action) Component {
	return h.UlAttrs{Class: "divide-y divide-white/10"}.With(
		htmlements.For(friends, func(f Friend) Component {
			return friendItem(f, actions)
		}),
	)
}

func friendItem(f Friend, actions []action) Component {
	identity := []Component{
		h.SpanAttrs{Class: "font-display text-2xl font-semibold uppercase"}.Text(f.Name),
	}
	if f.Name != f.Username {
		identity = append(identity, h.SpanAttrs{Class: "text-white/40"}.Text("@"+f.Username))
	}
	if f.Presence != "" {
		identity = append(identity, presenceBadge(f.Presence))
	}
	var buttons []Component
	for _, a := range actions {
		buttons = append(buttons, a.form(f.AccountID))
	}
	return h.LiAttrs{Class: "flex flex-wrap items-center justify-between gap-3 py-3"}.With(
		h.SpanAttrs{}.With(identity...),
		h.SpanAttrs{Class: "flex gap-2"}.With(buttons...),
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
	return h.FormAttrs{Method: h.MethodPost, Action: path}.With(
		h.ButtonAttrs{Type: h.ButtonSubmit, Class: a.class + " text-sm"}.Text(a.label),
	)
}

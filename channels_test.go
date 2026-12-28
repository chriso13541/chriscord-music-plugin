package main

import (
	"errors"
	"testing"

	chriscordbot "github.com/chriso13541/chriscord-bot-sdk"
)

func TestCommandChannels(t *testing.T) {
	var list []chriscordbot.Channel
	fail := errors.New("no connection")
	g := &givenChannels{load: func() ([]chriscordbot.Channel, error) { return list, fail }}

	// Not known yet: nothing's taken, anywhere.
	if g.refuse("music") == "" || g.refuse("general") == "" {
		t.Fatal("took a command before knowing its channels")
	}
	// Known at the first command that can find out.
	list, fail = []chriscordbot.Channel{{ID: "music", Name: "music"}, {ID: "lounge", Name: "Lounge", Voice: true}}, nil
	if why := g.refuse("music"); why != "" {
		t.Fatalf("refused in its own channel: %s", why)
	}
	if g.refuse("general") == "" || g.refuse("") == "" {
		t.Fatal("took a command from a channel it wasn't given")
	}
	// The owner gives it another.
	list = append(list, chriscordbot.Channel{ID: "general", Name: "general"})
	if err := g.refresh(); err != nil || g.refuse("general") != "" {
		t.Fatalf("still refuses a channel it was given (%v)", err)
	}
	// A refresh that fails leaves the rule as it was.
	fail = errors.New("no connection")
	if g.refresh() == nil || g.refuse("general") != "" || g.refuse("other") == "" {
		t.Fatal("a failed refresh changed where commands are taken")
	}
	// Only voice channels: commands work everywhere.
	list, fail = []chriscordbot.Channel{{ID: "lounge", Name: "Lounge", Voice: true}}, nil
	if err := g.refresh(); err != nil || g.refuse("general") != "" {
		t.Fatalf("no text channels picked should mean all of them (%v)", err)
	}
}

package main

// channels.go — which text channels /music may be used in.
//
// The server's owner picks the plugin's channels in the admin panel. For
// commands sent in the clear the server checks them against that itself
// (its plugins.rs, plugin_sees), but commands come on lanes: the server
// can't read those, so it can't tell which channel one was typed in. The
// plugin has to check, and this is that check.
//
//   - Any text channels picked: commands only work in those.
//   - None picked (only voice channels): they work in every channel, as
//     they always have — the plugin reads none of them either way.
//
// Until the list has been loaded, no command is taken: not knowing yet is
// never taken as "anywhere".

import (
	"sync"
	"time"

	chriscordbot "github.com/chriso13541/chriscord-bot-sdk"
)

type givenChannels struct {
	load func() ([]chriscordbot.Channel, error)

	loading sync.Mutex // one load at a time

	mu     sync.Mutex
	loaded bool
	asked  int             // refreshes asked for
	have   int             // the refresh the list below is from
	ids    map[string]bool // everything it was given, text and voice
	text   int             // how many of those are text channels
	names  []string        // the text ones' names, for saying where to go
}

// refresh loads the list again. If that fails, what it had stays.
func (g *givenChannels) refresh() error {
	g.mu.Lock()
	g.asked++
	mine := g.asked
	g.mu.Unlock()

	g.loading.Lock()
	defer g.loading.Unlock()
	g.mu.Lock()
	done := g.have >= mine
	next := g.asked
	g.mu.Unlock()
	if done { // one that began after this was asked for has covered it
		return nil
	}
	list, err := g.load()
	if err != nil {
		return err
	}
	ids, names, text := map[string]bool{}, []string(nil), 0
	for _, c := range list {
		ids[c.ID] = true
		if !c.Voice {
			text++
			names = append(names, c.Name)
		}
	}
	g.mu.Lock()
	g.loaded, g.have, g.ids, g.text, g.names = true, next, ids, text, names
	g.mu.Unlock()
	return nil
}

// refuse: why a command typed in board isn't taken ("" if it is).
func (g *givenChannels) refuse(board string) string {
	g.mu.Lock()
	loaded := g.loaded
	g.mu.Unlock()
	if !loaded {
		if err := g.refresh(); err != nil {
			logf("channels: %v", err)
			return "I'm still starting up — try again in a moment."
		}
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.text == 0 || g.ids[board] {
		return ""
	}
	if len(g.names) == 1 {
		return "I don't take commands in this channel — use #" + g.names[0] + "."
	}
	return "I don't take commands in this channel. The server's owner picks which ones I do, in the admin panel under Plugins."
}

// refreshChannels loads the list, trying again for a while if it can't.
func (b *Bot) refreshChannels() {
	for wait := time.Second; ; wait *= 2 {
		err := b.channels.refresh()
		if err == nil {
			return
		}
		logf("channels: %v", err)
		if wait > 30*time.Second {
			return
		}
		time.Sleep(wait)
	}
}

package main

import (
	"fmt"
	"log"
	"time"
)

// evt is one line of the notification center: something that happened that the user may care about.
type evt struct {
	Seq   int    `json:"seq"`
	T     int64  `json:"t"`    // unix seconds
	Kind  string `json:"kind"` // ok, info, warn, error, switch
	Title string `json:"title"`
	Text  string `json:"text,omitempty"`
}

const maxEvents = 60

// note adds an event to the notification center. Never call it while a.mu is held.
func (a *App) note(kind, title, text string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.noteLocked(kind, title, text)
}

func (a *App) noteLocked(kind, title, text string) {
	a.evSeq++
	a.events = append([]evt{{Seq: a.evSeq, T: time.Now().Unix(), Kind: kind, Title: title, Text: text}}, a.events...)
	if len(a.events) > maxEvents {
		a.events = a.events[:maxEvents]
	}
	log.Printf("event [%s] %s %s", kind, title, text)
}

// noteDelayErr remembers why a server test failed (the first few distinct reasons), for the diagnostics report.
func (a *App) noteDelayErr(id string, err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	msg := fmt.Sprintf("%s: %v", a.nameOf(id), err)
	if len(msg) > 220 {
		msg = msg[:220]
	}
	for _, m := range a.delayErrs {
		if m == msg {
			return
		}
	}
	if len(a.delayErrs) >= 8 {
		a.delayErrs = a.delayErrs[1:]
	}
	a.delayErrs = append(a.delayErrs, msg)
}

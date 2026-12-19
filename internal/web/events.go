package web

import (
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/Miklakapi/slate/internal/store"
)

const (
	keepAlive  = 30 * time.Second // A silent connection is closed by proxies.
	streamLast = 15 * time.Minute
)

// events tell the open pages that something changed, so they load it again.
type events struct {
	lock      sync.Mutex
	listeners map[chan struct{}]bool
}

func newEvents() *events {
	return &events{listeners: map[chan struct{}]bool{}}
}

// change answers a request that changes something, and announces it.
func (e *events) change(do operation) userHandler {
	return func(w http.ResponseWriter, r *http.Request, user store.User) {
		body, err := do(r, user)
		if err == nil {
			e.announce()
		}
		answer(w, body, err)
	}
}

func (e *events) announce() {
	e.lock.Lock()
	defer e.lock.Unlock()

	for listener := range e.listeners {
		select {
		case listener <- struct{}{}:
		default: // It already has news to send.
		}
	}
}

func (e *events) listen() (news chan struct{}, stop func()) {
	e.lock.Lock()
	defer e.lock.Unlock()

	news = make(chan struct{}, 1)
	e.listeners[news] = true

	return news, func() {
		e.lock.Lock()
		defer e.lock.Unlock()
		delete(e.listeners, news)
	}
}

// stream sends server-sent events. It ends after a while, so the page has to show
// a valid access token again.
func (e *events) stream(w http.ResponseWriter, r *http.Request, _ store.User) {
	news, stop := e.listen()
	defer stop()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Accel-Buffering", "no") // Nginx would keep the events to itself.

	send := func(message string) bool {
		_, err := io.WriteString(w, message)
		return err == nil && http.NewResponseController(w).Flush() == nil
	}

	ping := time.NewTicker(keepAlive)
	defer ping.Stop()
	end := time.After(streamLast)

	for open := send(": listening\n\n"); open; {
		select {
		case <-news:
			open = send("data: changed\n\n")
		case <-ping.C:
			open = send(": ping\n\n")
		case <-end:
			return
		case <-r.Context().Done():
			return
		}
	}
}

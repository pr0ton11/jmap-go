package jmap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// EventSource connects to a JMAP server's Server-Sent Events endpoint
// for receiving push notifications (RFC 8620 Section 7.3).
type EventSource struct {
	// Client is the JMAP client to use for the connection.
	Client *Client

	// Handler is called for each StateChange event received.
	Handler func(*StateChange)

	// Events lists the event types to subscribe to. Defaults to AllEvents.
	Events []EventType

	// Ping is the requested ping interval in seconds. The server may ignore
	// this value. Set to 0 to disable pinging.
	Ping uint

	// CloseAfterState causes the connection to close after receiving a
	// state event.
	CloseAfterState bool

	// resp holds the active HTTP response for cleanup.
	resp *http.Response
}

// Listen connects to the server and blocks until the stream ends or Close
// is called. StateChange events are dispatched to Handler.
func (e *EventSource) Listen() error {
	if err := e.connect(); err != nil {
		return err
	}
	defer e.Close()

	scanner := bufio.NewScanner(e.resp.Body)
	var event string

	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, ":"):
			// Comment, ignore
		case strings.Contains(line, ":"):
			fields := strings.SplitN(line, ":", 2)
			if len(fields) < 2 {
				continue
			}
			key := fields[0]
			value := strings.TrimSpace(fields[1])
			switch key {
			case "event":
				event = value
			case "data":
				if event == "state" {
					state := &StateChange{}
					if err := json.Unmarshal([]byte(value), state); err != nil {
						return fmt.Errorf("jmap: decode state change: %w", err)
					}
					e.Handler(state)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("event source: %w", err)
	}

	return nil
}

// Close terminates the EventSource connection.
func (e *EventSource) Close() {
	if e.resp != nil && e.resp.Body != nil {
		_ = e.resp.Body.Close()
	}
}

// connect establishes the SSE connection.
func (e *EventSource) connect() error {
	if err := e.Client.ensureSession(); err != nil {
		return err
	}

	e.Client.mu.Lock()
	esURL := e.Client.Session.EventSourceURL
	e.Client.mu.Unlock()

	parsed, err := url.Parse(esURL)
	if err != nil {
		return fmt.Errorf("jmap: parse event source URL: %w", err)
	}

	q := parsed.Query()

	events := e.Events
	if len(events) == 0 {
		events = []EventType{AllEvents}
	}
	types := make([]string, len(events))
	for i, ev := range events {
		types[i] = string(ev)
	}
	q.Set("types", strings.Join(types, ","))
	q.Set("ping", fmt.Sprintf("%d", e.Ping))

	closeAfter := "no"
	if e.CloseAfterState {
		closeAfter = "state"
	}
	q.Set("closeafter", closeAfter)

	parsed.RawQuery = q.Encode()

	e.resp, err = e.Client.httpClient().Get(parsed.String())
	if err != nil {
		return fmt.Errorf("jmap: event source connect: %w", err)
	}
	if e.resp.StatusCode != http.StatusOK {
		defer func() { _ = e.resp.Body.Close() }()
		return fmt.Errorf("jmap: event source HTTP %d", e.resp.StatusCode)
	}

	return nil
}

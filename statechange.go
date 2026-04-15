package jmap

// EventType is the name of a type provided by a capability which may be
// subscribed to using a PushSubscription or EventSource connection.
type EventType string

// AllEvents subscribes to all event types.
const AllEvents EventType = "*"

// StateChange is sent to the client via push mechanisms to notify when
// data has changed (RFC 8620 Section 7.1).
type StateChange struct {
	// Type MUST be the string "StateChange".
	Type string `json:"@type"`

	// Changed maps account IDs to their changed type states.
	Changed map[ID]TypeState `json:"changed"`
}

// TypeState maps object type names (e.g. "Mailbox", "Email") to their
// current state strings.
type TypeState map[string]string

package jmap

// Response represents a JMAP API response containing method responses.
type Response struct {
	// Responses contains the method responses in the same order as the
	// request's method calls.
	Responses []*Invocation `json:"methodResponses"`

	// CreatedIDs maps client-specified creation IDs to server-assigned IDs.
	CreatedIDs map[ID]ID `json:"createdIds,omitempty"`

	// SessionState is the current state string of the Session object.
	SessionState string `json:"sessionState"`
}

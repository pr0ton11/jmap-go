package jmap

import (
	"context"
	"fmt"
)

// Request represents a JMAP API request containing one or more method calls.
type Request struct {
	// Context is used for the HTTP request. Not serialized to JSON.
	Context context.Context `json:"-"`

	// Using lists the capability URIs required by the method calls.
	Using []URI `json:"using"`

	// Calls contains the method invocations to be processed sequentially.
	Calls []*Invocation `json:"methodCalls"`

	// CreatedIDs maps client-specified creation IDs to server-assigned IDs.
	CreatedIDs map[ID]ID `json:"createdIds,omitempty"`
}

// Invoke adds a method call to the request and returns the assigned call ID.
// The call ID is the hex representation of the call's index (e.g. "0", "1").
// Required capabilities from the method are automatically merged into Using.
func (r *Request) Invoke(m Method) string {
	inv := &Invocation{
		Name:   m.Name(),
		Args:   m,
		CallID: fmt.Sprintf("%x", len(r.Calls)),
	}
	r.Calls = append(r.Calls, inv)
	r.Using = mergeURIs(r.Using, m.Requires())
	return inv.CallID
}

// mergeURIs deduplicates and merges URI slices.
func mergeURIs(target, additions []URI) []URI {
	seen := make(map[URI]bool, len(target)+len(additions))
	for _, u := range target {
		seen[u] = true
	}
	for _, u := range additions {
		seen[u] = true
	}
	result := make([]URI, 0, len(seen))
	for u := range seen {
		result = append(result, u)
	}
	return result
}

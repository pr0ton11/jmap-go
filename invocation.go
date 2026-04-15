package jmap

import (
	"encoding/json"
	"fmt"
)

// Invocation represents a JMAP method call or response as a JSON 3-tuple:
// ["methodName", {args}, "callId"].
type Invocation struct {
	// Name is the method name, e.g. "Email/get".
	Name string

	// Args contains the method arguments (request) or response data.
	Args any

	// CallID is a client-specified identifier echoed back in responses.
	CallID string
}

// MarshalJSON encodes the Invocation as a JSON 3-tuple array.
func (i *Invocation) MarshalJSON() ([]byte, error) {
	tuple := []any{i.Name, i.Args, i.CallID}

	data, err := json.Marshal(tuple)
	if err != nil {
		return nil, fmt.Errorf("marshal invocation: %w", err)
	}

	return data, nil
}

// UnmarshalJSON decodes a JSON 3-tuple array into an Invocation.
// The method name is looked up in the method registry to determine
// the concrete type for Args.
func (i *Invocation) UnmarshalJSON(data []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("unmarshal invocation: %w", err)
	}
	if len(raw) != 3 {
		return fmt.Errorf("invocation must have 3 elements, got %d", len(raw))
	}

	if err := json.Unmarshal(raw[0], &i.Name); err != nil {
		return fmt.Errorf("unmarshal invocation name: %w", err)
	}

	factory, ok := methodRegistry[i.Name]
	if !ok {
		return fmt.Errorf("method %q not registered", i.Name)
	}
	i.Args = factory()
	if err := json.Unmarshal(raw[1], i.Args); err != nil {
		return fmt.Errorf("unmarshal invocation args for %s: %w", i.Name, err)
	}

	if err := json.Unmarshal(raw[2], &i.CallID); err != nil {
		return fmt.Errorf("unmarshal invocation callId: %w", err)
	}

	return nil
}

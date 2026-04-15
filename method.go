package jmap

import (
	"encoding/json"
	"fmt"
)

// Capability represents a JMAP capability advertised by the server.
// Each capability has a unique URI and can be deserialized from JSON.
type Capability interface {
	// URI returns the capability identifier, e.g. "urn:ietf:params:jmap:core".
	URI() URI

	// New returns a pointer to a new zero-value instance of this capability,
	// suitable for JSON unmarshalling.
	New() Capability
}

// Method represents a JMAP method call that can be included in a request.
type Method interface {
	// Name returns the method name, e.g. "Email/get".
	Name() string

	// Requires returns the capability URIs required by this method.
	Requires() []URI
}

// MethodResponse represents a response to a JMAP method call.
type MethodResponse interface {
	// Name returns the response method name, e.g. "Email/get".
	Name() string
}

// MethodResponseFactory creates a new zero-value MethodResponse for JSON
// unmarshalling.
type MethodResponseFactory func() MethodResponse

// capabilityRegistry stores registered capabilities for JSON deserialization.
var capabilityRegistry = make(map[URI]Capability)

// methodRegistry stores registered method response factories for JSON
// deserialization.
var methodRegistry = make(map[string]MethodResponseFactory)

func init() {
	RegisterMethod("error", newMethodError)
}

// RegisterCapability registers a capability for JSON deserialization of
// session and account data. Sub-packages should call this from their
// Register() function.
func RegisterCapability(c Capability) {
	capabilityRegistry[c.URI()] = c
}

// RegisterMethod registers a method response factory for JSON deserialization
// of server responses. The name should match the method name (e.g.
// "Email/get") or "error" for MethodError.
func RegisterMethod(name string, factory MethodResponseFactory) {
	methodRegistry[name] = factory
}

// Invoke adds a typed method call to a request and returns the call ID.
// This is the generic, type-safe way to build JMAP requests.
//
//	callID := jmap.Invoke[*mail.EmailGet, *mail.EmailGetResponse](req, emailGet)
func Invoke[M Method, R MethodResponse](req *Request, method M) string {
	return req.Invoke(method)
}

// GetInvocation retrieves a typed response from a Response at the given index.
// Returns the typed response and true if successful, or zero value and false
// if the index is out of range or the type assertion fails.
func GetInvocation[R MethodResponse](resp *Response, index int) (R, error) {
	var zero R
	if index < 0 || index >= len(resp.Responses) {
		return zero, fmt.Errorf("invocation index %d out of range (have %d responses)", index, len(resp.Responses))
	}
	inv := resp.Responses[index]
	if r, ok := inv.Args.(R); ok {
		return r, nil
	}
	// Check if it's a method error
	if me, ok := inv.Args.(*MethodError); ok {
		return zero, me
	}
	return zero, fmt.Errorf("invocation %d has type %T, expected %T", index, inv.Args, zero)
}

// GetCapability retrieves a typed capability from a Session. Returns nil if
// the capability is not present.
func GetCapability[C Capability](s *Session, uri URI) C {
	var zero C
	if s == nil || s.Capabilities == nil {
		return zero
	}
	c, ok := s.Capabilities[uri]
	if !ok {
		return zero
	}
	typed, ok := c.(C)
	if !ok {
		return zero
	}
	return typed
}

// GetAccountCapability retrieves a typed capability from an Account. Returns
// nil if the capability is not present.
func GetAccountCapability[C Capability](a *Account, uri URI) C {
	var zero C
	if a == nil || a.Capabilities == nil {
		return zero
	}
	c, ok := a.Capabilities[uri]
	if !ok {
		return zero
	}
	typed, ok := c.(C)
	if !ok {
		return zero
	}
	return typed
}

// unmarshalCapabilities deserializes raw JSON capabilities using the registry.
func unmarshalCapabilities(raw map[URI]json.RawMessage) (map[URI]Capability, error) {
	result := make(map[URI]Capability)
	for uri, data := range raw {
		registered, ok := capabilityRegistry[uri]
		if !ok {
			continue
		}
		inst := registered.New()
		if err := json.Unmarshal(data, inst); err != nil {
			return nil, fmt.Errorf("unmarshal capability %s: %w", uri, err)
		}
		result[uri] = inst
	}
	return result, nil
}

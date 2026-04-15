package jmap

// CoreCapability represents the urn:ietf:params:jmap:core capability
// (RFC 8620 Section 2).
type CoreCapability struct {
	// MaxSizeUpload is the maximum file size in bytes for uploads.
	MaxSizeUpload uint64 `json:"maxSizeUpload"`

	// MaxConcurrentUpload is the max number of concurrent upload requests.
	MaxConcurrentUpload uint64 `json:"maxConcurrentUpload"`

	// MaxSizeRequest is the max size in bytes the server accepts for a request.
	MaxSizeRequest uint64 `json:"maxSizeRequest"`

	// MaxConcurrentRequests is the max number of concurrent API requests.
	MaxConcurrentRequests uint64 `json:"maxConcurrentRequests"`

	// MaxCallsInRequest is the max number of method calls in a single request.
	MaxCallsInRequest uint64 `json:"maxCallsInRequest"`

	// MaxObjectsInGet is the max number of objects in a /get call.
	MaxObjectsInGet uint64 `json:"maxObjectsInGet"`

	// MaxObjectsInSet is the max number of objects in a /set call.
	MaxObjectsInSet uint64 `json:"maxObjectsInSet"`

	// CollationAlgorithms lists the supported collation algorithms.
	CollationAlgorithms []CollationAlgo `json:"collationAlgorithms"`
}

// URI implements Capability.
func (c *CoreCapability) URI() URI { return CoreURI }

// New implements Capability.
func (c *CoreCapability) New() Capability { return &CoreCapability{} }

// Echo is the Core/echo method (RFC 8620 Section 4). The server echoes
// the data back unchanged. Useful for testing connectivity.
type Echo struct {
	// Data can contain any JSON-serializable fields.
	Data map[string]any `json:"-"`
}

// Name implements Method.
func (e *Echo) Name() string { return "Core/echo" }

// Requires implements Method.
func (e *Echo) Requires() []URI { return []URI{CoreURI} }

// EchoResponse is the response to Core/echo.
type EchoResponse struct {
	Data map[string]any `json:"-"`
}

// Name implements MethodResponse.
func (e *EchoResponse) Name() string { return "Core/echo" }

// RegisterCore registers the Core capability and Core/echo method.
// Must be called before using these types.
func RegisterCore() {
	RegisterCapability(&CoreCapability{})
	RegisterMethod("Core/echo", func() MethodResponse { return &EchoResponse{} })
}

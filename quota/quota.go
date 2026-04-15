// Package quota implements JMAP Quotas (RFC 9425).
package quota

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Capability represents the urn:ietf:params:jmap:quota capability
// (RFC 9425). It has no configuration fields.
type Capability struct{}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return jmap.QuotaURI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// Quota represents a JMAP Quota object (RFC 9425 Section 2).
type Quota struct {
	// ID is the server-assigned identifier for this quota.
	ID jmap.ID `json:"id"`

	// ResourceType is the resource being limited: "count" or "octets".
	ResourceType string `json:"resourceType"`

	// Used is the current usage of the resource.
	Used uint64 `json:"used"`

	// HardLimit is the absolute maximum usage allowed.
	HardLimit uint64 `json:"hardLimit"`

	// Scope is "account" or "global".
	Scope string `json:"scope"`

	// Name is a human-readable description of the quota.
	Name string `json:"name"`

	// Description is an optional longer description of the quota.
	Description *string `json:"description,omitempty"`

	// Types lists the data types this quota applies to, e.g. ["Mail", "Calendar"].
	Types []string `json:"types,omitempty"`

	// WarnLimit is the usage level at which a warning should be issued.
	WarnLimit *uint64 `json:"warnLimit,omitempty"`

	// SoftLimit is the usage level at which the server may start rejecting.
	SoftLimit *uint64 `json:"softLimit,omitempty"`
}

// Filter is a filter for Quota/query (RFC 9425 Section 3).
type Filter struct {
	// Name filters by quota name (substring match).
	Name *string `json:"name,omitempty"`

	// Scope filters by scope value.
	Scope *string `json:"scope,omitempty"`

	// ResourceType filters by resource type.
	ResourceType *string `json:"resourceType,omitempty"`
}

// Sort defines the sort order for Quota/query results.
type Sort struct {
	// Property is the Quota property to sort by.
	Property string `json:"property"`

	// IsAscending controls sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// Register registers the Quota capability and all Quota methods.
// Must be called before using these types.
func Register() {
	jmap.RegisterCapability(&Capability{})
	jmap.RegisterMethod("Quota/get", func() jmap.MethodResponse { return &GetResponse{} })
	jmap.RegisterMethod("Quota/changes", func() jmap.MethodResponse { return &ChangesResponse{} })
	jmap.RegisterMethod("Quota/query", func() jmap.MethodResponse { return &QueryResponse{} })
	jmap.RegisterMethod("Quota/queryChanges", func() jmap.MethodResponse { return &QueryChangesResponse{} })
}

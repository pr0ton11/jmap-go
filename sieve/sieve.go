// Package sieve implements JMAP Sieve Scripts (RFC 9661).
package sieve

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Capability represents the urn:ietf:params:jmap:sieve capability
// (RFC 9661 Section 2).
type Capability struct {
	// Implementation is the name of the server's Sieve implementation.
	Implementation string `json:"implementation"`

	// MaxSizeScript is the maximum size of a Sieve script in octets.
	MaxSizeScript uint64 `json:"maxSizeScript"`

	// MaxNumberScripts is the maximum number of Sieve scripts allowed.
	MaxNumberScripts uint64 `json:"maxNumberScripts"`

	// MaxNumberRedirects is the maximum number of redirect actions.
	MaxNumberRedirects uint64 `json:"maxNumberRedirects"`

	// SieveExtensions lists the supported Sieve extensions.
	SieveExtensions []string `json:"sieveExtensions"`

	// NotificationMethods lists the supported notification method URIs.
	NotificationMethods []string `json:"notificationMethods,omitempty"`

	// ExternalLists lists the supported external list URIs.
	ExternalLists []string `json:"externalLists,omitempty"`
}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return jmap.SieveURI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// Script represents a JMAP Script object (RFC 9661 Section 3).
type Script struct {
	// ID is the server-assigned identifier for this script.
	ID jmap.ID `json:"id,omitempty"`

	// Name is the user-visible name of the script.
	Name *string `json:"name,omitempty"`

	// BlobID is the identifier for the blob containing the script content.
	BlobID *jmap.ID `json:"blobId,omitempty"`

	// IsActive indicates whether this script is the active script.
	IsActive bool `json:"isActive,omitempty"`
}

// ScriptFilter is a filter for Script/query (RFC 9661 Section 4).
type ScriptFilter struct {
	// Name filters by script name (substring match).
	Name *string `json:"name,omitempty"`

	// IsActive filters by active status.
	IsActive *bool `json:"isActive,omitempty"`
}

// ScriptSort defines the sort order for Script/query results.
type ScriptSort struct {
	// Property is the Script property to sort by.
	Property string `json:"property"`

	// IsAscending controls sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// Register registers the Script capability and all Script methods.
// Must be called before using these types.
func Register() {
	jmap.RegisterCapability(&Capability{})
	jmap.RegisterMethod("SieveScript/get", func() jmap.MethodResponse { return &ScriptGetResponse{} })
	jmap.RegisterMethod("SieveScript/set", func() jmap.MethodResponse { return &ScriptSetResponse{} })
	jmap.RegisterMethod("SieveScript/query", func() jmap.MethodResponse { return &ScriptQueryResponse{} })
	jmap.RegisterMethod("SieveScript/validate", func() jmap.MethodResponse { return &ScriptValidateResponse{} })
}

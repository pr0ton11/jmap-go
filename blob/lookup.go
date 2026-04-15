package blob

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Lookup is the Blob/lookup method (RFC 9404 Section 4.3).
type Lookup struct {
	// AccountID is the account to search in.
	AccountID jmap.ID `json:"accountId"`

	// TypeNames lists the object types to search for blob references.
	TypeNames []string `json:"typeNames"`

	// IDs is the list of blob identifiers to look up.
	IDs []jmap.ID `json:"ids"`
}

// Name implements jmap.Method.
func (m *Lookup) Name() string { return "Blob/lookup" }

// Requires implements jmap.Method.
func (m *Lookup) Requires() []jmap.URI { return []jmap.URI{jmap.BlobURI} }

// LookupResponse is the response to Blob/lookup (RFC 9404 Section 4.3).
type LookupResponse struct {
	// AccountID is the account that was searched.
	AccountID jmap.ID `json:"accountId"`

	// List contains the lookup results for each found blob.
	List []*LookupResult `json:"list,omitempty"`

	// NotFound lists blob IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *LookupResponse) Name() string { return "Blob/lookup" }

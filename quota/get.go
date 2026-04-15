package quota

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Get is the Quota/get method (RFC 9425 Section 2.1).
type Get struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Quota IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *Get) Name() string { return "Quota/get" }

// Requires implements jmap.Method.
func (m *Get) Requires() []jmap.URI { return []jmap.URI{jmap.QuotaURI} }

// GetResponse is the response to Quota/get.
type GetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Quota objects.
	List []*Quota `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *GetResponse) Name() string { return "Quota/get" }

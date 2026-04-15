package sieve

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ScriptGet is the Script/get method (RFC 9661 Section 4).
type ScriptGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Script IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *ScriptGet) Name() string { return "SieveScript/get" }

// Requires implements jmap.Method.
func (m *ScriptGet) Requires() []jmap.URI { return []jmap.URI{jmap.SieveURI} }

// ScriptGetResponse is the response to Script/get.
type ScriptGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Script objects.
	List []*Script `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *ScriptGetResponse) Name() string { return "SieveScript/get" }

package quota

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Changes is the Quota/changes method (RFC 9425 Section 2.2).
type Changes struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state string from a previous response.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changed IDs to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *Changes) Name() string { return "Quota/changes" }

// Requires implements jmap.Method.
func (m *Changes) Requires() []jmap.URI { return []jmap.URI{jmap.QuotaURI} }

// ChangesResponse is the response to Quota/changes.
type ChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state string supplied by the client.
	OldState string `json:"oldState"`

	// NewState is the current state string after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates if there are more changes to fetch.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of quotas created since the old state.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of quotas updated since the old state.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of quotas destroyed since the old state.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *ChangesResponse) Name() string { return "Quota/changes" }

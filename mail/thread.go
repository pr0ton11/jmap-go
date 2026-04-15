package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Thread represents a JMAP Thread object (RFC 8621 Section 3).
type Thread struct {
	// ID is the server-assigned identifier for this thread.
	ID jmap.ID `json:"id"`

	// EmailIDs is the list of Email IDs in this thread, sorted by date.
	EmailIDs []jmap.ID `json:"emailIds"`
}

// ThreadGet is the Thread/get method (RFC 8621 Section 3.1).
type ThreadGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Thread IDs to retrieve.
	IDs []jmap.ID `json:"ids,omitempty"`
}

// Name implements jmap.Method.
func (m *ThreadGet) Name() string { return "Thread/get" }

// Requires implements jmap.Method.
func (m *ThreadGet) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// ThreadGetResponse is the response to Thread/get.
type ThreadGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Thread objects.
	List []*Thread `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *ThreadGetResponse) Name() string { return "Thread/get" }

// ThreadChanges is the Thread/changes method (RFC 8621 Section 3.2).
type ThreadChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state string from a previous response.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changed IDs to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *ThreadChanges) Name() string { return "Thread/changes" }

// Requires implements jmap.Method.
func (m *ThreadChanges) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// ThreadChangesResponse is the response to Thread/changes.
type ThreadChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state string supplied by the client.
	OldState string `json:"oldState"`

	// NewState is the current state string after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates if there are more changes to fetch.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of threads created since the old state.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of threads updated since the old state.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of threads destroyed since the old state.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *ThreadChangesResponse) Name() string { return "Thread/changes" }

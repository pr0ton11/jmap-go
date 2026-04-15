package calendar

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ParticipantIdentity represents a JMAP ParticipantIdentity object
// (draft-ietf-jmap-calendars-26 Section 5).
type ParticipantIdentity struct {
	// ID is the server-assigned identifier.
	ID jmap.ID `json:"id,omitempty"`

	// Name is the display name of this identity.
	Name string `json:"name"`

	// SendTo maps delivery methods (e.g. "imip") to URIs.
	SendTo map[string]string `json:"sendTo"`
}

// ParticipantIdentityGet retrieves ParticipantIdentity objects
// (draft-ietf-jmap-calendars-26 Section 5.1).
type ParticipantIdentityGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of ParticipantIdentity IDs to retrieve.
	// If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *ParticipantIdentityGet) Name() string { return "ParticipantIdentity/get" }

// Requires implements jmap.Method.
func (m *ParticipantIdentityGet) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// ParticipantIdentityGetResponse is the response to ParticipantIdentity/get.
type ParticipantIdentityGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested ParticipantIdentity objects.
	List []*ParticipantIdentity `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *ParticipantIdentityGetResponse) Name() string { return "ParticipantIdentity/get" }

// ParticipantIdentityChanges retrieves changes to ParticipantIdentities
// since a given state (draft-ietf-jmap-calendars-26 Section 5.2).
type ParticipantIdentityChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *ParticipantIdentityChanges) Name() string { return "ParticipantIdentity/changes" }

// Requires implements jmap.Method.
func (m *ParticipantIdentityChanges) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// ParticipantIdentityChangesResponse is the response to
// ParticipantIdentity/changes.
type ParticipantIdentityChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of ParticipantIdentities that were created.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of ParticipantIdentities that were updated.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of ParticipantIdentities that were destroyed.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *ParticipantIdentityChangesResponse) Name() string { return "ParticipantIdentity/changes" }

// ParticipantIdentitySet creates, updates, or destroys
// ParticipantIdentities (draft-ietf-jmap-calendars-26 Section 5.3).
type ParticipantIdentitySet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to ParticipantIdentity objects to create.
	Create map[jmap.ID]*ParticipantIdentity `json:"create,omitempty"`

	// Update maps ParticipantIdentity IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of ParticipantIdentity IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *ParticipantIdentitySet) Name() string { return "ParticipantIdentity/set" }

// Requires implements jmap.Method.
func (m *ParticipantIdentitySet) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// ParticipantIdentitySetResponse is the response to ParticipantIdentity/set.
type ParticipantIdentitySetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created ParticipantIdentity objects.
	Created map[jmap.ID]*ParticipantIdentity `json:"created,omitempty"`

	// Updated maps ParticipantIdentity IDs to updated objects.
	Updated map[jmap.ID]*ParticipantIdentity `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed ParticipantIdentities.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps ParticipantIdentity IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps ParticipantIdentity IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ParticipantIdentitySetResponse) Name() string { return "ParticipantIdentity/set" }

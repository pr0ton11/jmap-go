package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Identity represents a JMAP Identity object (RFC 8621 Section 6).
type Identity struct {
	// ID is the server-assigned identifier for this identity.
	ID jmap.ID `json:"id,omitempty"`

	// Name is the display name for this identity.
	Name string `json:"name"`

	// Email is the email address for this identity.
	Email string `json:"email"`

	// ReplyTo is the default Reply-To addresses.
	ReplyTo []*EmailAddress `json:"replyTo,omitempty"`

	// BCC is the default BCC addresses.
	BCC []*EmailAddress `json:"bcc,omitempty"`

	// TextSignature is the default plain-text signature.
	TextSignature *string `json:"textSignature,omitempty"`

	// HTMLSignature is the default HTML signature.
	HTMLSignature *string `json:"htmlSignature,omitempty"`

	// MayDelete indicates whether this identity may be deleted.
	MayDelete bool `json:"mayDelete"`
}

// IdentityGet is the Identity/get method (RFC 8621 Section 6.1).
type IdentityGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Identity IDs to retrieve.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *IdentityGet) Name() string { return "Identity/get" }

// Requires implements jmap.Method.
func (m *IdentityGet) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// IdentityGetResponse is the response to Identity/get.
type IdentityGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Identity objects.
	List []*Identity `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *IdentityGetResponse) Name() string { return "Identity/get" }

// IdentityChanges is the Identity/changes method (RFC 8621 Section 6.2).
type IdentityChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state string from a previous response.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changed IDs to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *IdentityChanges) Name() string { return "Identity/changes" }

// Requires implements jmap.Method.
func (m *IdentityChanges) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// IdentityChangesResponse is the response to Identity/changes.
type IdentityChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state string supplied by the client.
	OldState string `json:"oldState"`

	// NewState is the current state string after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates if there are more changes to fetch.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of identities created since the old state.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of identities updated since the old state.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of identities destroyed since the old state.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *IdentityChangesResponse) Name() string { return "Identity/changes" }

// IdentitySet is the Identity/set method (RFC 8621 Section 6.3).
type IdentitySet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Identity objects to create.
	Create map[jmap.ID]*Identity `json:"create,omitempty"`

	// Update maps Identity IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Identity IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *IdentitySet) Name() string { return "Identity/set" }

// Requires implements jmap.Method.
func (m *IdentitySet) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// IdentitySetResponse is the response to Identity/set.
type IdentitySetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Identity objects.
	Created map[jmap.ID]*Identity `json:"created,omitempty"`

	// Updated maps Identity IDs to updated Identity objects.
	Updated map[jmap.ID]*Identity `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Identities.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Identity IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Identity IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *IdentitySetResponse) Name() string { return "Identity/set" }

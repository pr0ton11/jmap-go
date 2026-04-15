package sharing

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ShareNotificationGet retrieves ShareNotification objects
// (RFC 9670 Section 4).
type ShareNotificationGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of ShareNotification IDs to retrieve.
	// If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *ShareNotificationGet) Name() string { return "ShareNotification/get" }

// Requires implements jmap.Method.
func (m *ShareNotificationGet) Requires() []jmap.URI { return []jmap.URI{jmap.ShareNotificationURI} }

// ShareNotificationGetResponse is the response to ShareNotification/get.
type ShareNotificationGetResponse struct {
	// State is the current state string for this type.
	State string `json:"state"`

	// List contains the requested ShareNotification objects.
	List []*ShareNotification `json:"list,omitempty"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ShareNotificationGetResponse) Name() string { return "ShareNotification/get" }

// ShareNotificationChanges retrieves changes to ShareNotifications since
// a given state (RFC 9670 Section 4).
type ShareNotificationChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *ShareNotificationChanges) Name() string { return "ShareNotification/changes" }

// Requires implements jmap.Method.
func (m *ShareNotificationChanges) Requires() []jmap.URI {
	return []jmap.URI{jmap.ShareNotificationURI}
}

// ShareNotificationChangesResponse is the response to
// ShareNotification/changes.
type ShareNotificationChangesResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of ShareNotifications that were created.
	Created []jmap.ID `json:"created,omitempty"`

	// Updated contains IDs of ShareNotifications that were updated.
	Updated []jmap.ID `json:"updated,omitempty"`

	// Destroyed contains IDs of ShareNotifications that were destroyed.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ShareNotificationChangesResponse) Name() string { return "ShareNotification/changes" }

// ShareNotificationSet destroys ShareNotification objects
// (RFC 9670 Section 4). ShareNotifications can only be destroyed,
// not created or updated by clients.
type ShareNotificationSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Destroy is a list of ShareNotification IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *ShareNotificationSet) Name() string { return "ShareNotification/set" }

// Requires implements jmap.Method.
func (m *ShareNotificationSet) Requires() []jmap.URI {
	return []jmap.URI{jmap.ShareNotificationURI}
}

// ShareNotificationSetResponse is the response to ShareNotification/set.
type ShareNotificationSetResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Destroyed contains IDs of destroyed ShareNotifications.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotDestroyed maps ShareNotification IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ShareNotificationSetResponse) Name() string { return "ShareNotification/set" }

// Package sharing implements the JMAP Sharing protocol (RFC 9670),
// providing Principal and ShareNotification data types and methods.
package sharing

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Capability represents the urn:ietf:params:jmap:principals
// capability (RFC 9670 Section 2).
type Capability struct{}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return jmap.SharingURI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// ShareNotificationCapability represents the
// urn:ietf:params:jmap:principals:owner capability (RFC 9670 Section 2).
type ShareNotificationCapability struct{}

// URI implements jmap.Capability.
func (c *ShareNotificationCapability) URI() jmap.URI { return jmap.ShareNotificationURI }

// New implements jmap.Capability.
func (c *ShareNotificationCapability) New() jmap.Capability { return &ShareNotificationCapability{} }

// Principal represents a JMAP Principal object (RFC 9670 Section 3).
// A Principal represents an individual, group, resource, location, or
// other entity in a collaborative system.
type Principal struct {
	// ID is the server-assigned identifier.
	ID jmap.ID `json:"id"`

	// Type is the kind of principal: "individual", "group", "resource",
	// "location", or "other".
	Type string `json:"type"`

	// Name is the display name of the principal.
	Name string `json:"name"`

	// Description is a longer description of the principal.
	Description *string `json:"description,omitempty"`

	// Email is the email address of the principal.
	Email *string `json:"email,omitempty"`

	// TimeZone is the IANA time zone identifier for the principal.
	TimeZone *string `json:"timeZone,omitempty"`

	// Capabilities maps capability URIs to capability-specific data.
	Capabilities map[jmap.URI]any `json:"capabilities,omitempty"`

	// Accounts maps account IDs to their access details.
	Accounts map[jmap.ID]*PrincipalAccountAccess `json:"accounts,omitempty"`
}

// PrincipalAccountAccess describes a principal's access to an account.
type PrincipalAccountAccess struct {
	// AccountID is the ID of the account.
	AccountID jmap.ID `json:"accountId"`

	// IsPersonal indicates whether this is the principal's own account.
	IsPersonal bool `json:"isPersonal"`

	// IsReadOnly indicates whether the principal has read-only access.
	IsReadOnly bool `json:"isReadOnly"`
}

// PrincipalFilter is the filter criteria for Principal/query.
type PrincipalFilter struct {
	// Email filters by the principal's email address.
	Email *string `json:"email,omitempty"`

	// Name filters by the principal's name.
	Name *string `json:"name,omitempty"`

	// Type filters by the principal type.
	Type *string `json:"type,omitempty"`

	// TimeZone filters by the principal's time zone.
	TimeZone *string `json:"timeZone,omitempty"`
}

// PrincipalSort defines the sort criteria for Principal/query.
type PrincipalSort struct {
	// Property is the property name to sort by.
	Property string `json:"property"`

	// IsAscending determines the sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// ShareNotification represents a notification about a sharing change
// (RFC 9670 Section 4).
type ShareNotification struct {
	// ID is the server-assigned identifier.
	ID jmap.ID `json:"id"`

	// Type is always "ShareNotification".
	Type string `json:"@type"`

	// Created is the UTC date the notification was created.
	Created string `json:"created"`

	// ChangedBy identifies who made the sharing change.
	ChangedBy *ShareNotificationSender `json:"changedBy,omitempty"`

	// ObjectType is the data type of the shared object.
	ObjectType string `json:"objectType"`

	// ObjectAccountID is the account ID containing the shared object.
	ObjectAccountID jmap.ID `json:"objectAccountId"`

	// ObjectID is the ID of the shared object.
	ObjectID jmap.ID `json:"objectId"`

	// Name is the name of the shared object.
	Name string `json:"name"`

	// OldRights maps right names to their previous boolean values.
	OldRights map[string]bool `json:"oldRights,omitempty"`

	// NewRights maps right names to their new boolean values.
	NewRights map[string]bool `json:"newRights,omitempty"`
}

// ShareNotificationSender identifies who made a sharing change.
type ShareNotificationSender struct {
	// Name is the display name of the sender.
	Name string `json:"name"`

	// Email is the email address of the sender.
	Email *string `json:"email,omitempty"`

	// PrincipalID is the principal ID of the sender.
	PrincipalID *jmap.ID `json:"principalId,omitempty"`
}

// Register registers all sharing capabilities and methods with the
// jmap package. Must be called before using sharing types.
func Register() {
	jmap.RegisterCapability(&Capability{})
	jmap.RegisterCapability(&ShareNotificationCapability{})

	jmap.RegisterMethod("Principal/get", func() jmap.MethodResponse { return &PrincipalGetResponse{} })
	jmap.RegisterMethod("Principal/changes", func() jmap.MethodResponse { return &PrincipalChangesResponse{} })
	jmap.RegisterMethod("Principal/set", func() jmap.MethodResponse { return &PrincipalSetResponse{} })
	jmap.RegisterMethod("Principal/query", func() jmap.MethodResponse { return &PrincipalQueryResponse{} })
	jmap.RegisterMethod("Principal/queryChanges", func() jmap.MethodResponse { return &PrincipalQueryChangesResponse{} })

	jmap.RegisterMethod("ShareNotification/get", func() jmap.MethodResponse { return &ShareNotificationGetResponse{} })
	jmap.RegisterMethod("ShareNotification/changes", func() jmap.MethodResponse { return &ShareNotificationChangesResponse{} })
	jmap.RegisterMethod("ShareNotification/set", func() jmap.MethodResponse { return &ShareNotificationSetResponse{} })
}

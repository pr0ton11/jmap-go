package contacts

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// AddressBook represents a JMAP AddressBook object (RFC 9610 Section 3).
type AddressBook struct {
	// ID is the server-assigned identifier.
	ID jmap.ID `json:"id,omitempty"`

	// Name is the display name of the address book.
	Name string `json:"name"`

	// Description is an optional longer description of the address book.
	Description *string `json:"description,omitempty"`

	// SortOrder defines the sort order among address books.
	SortOrder uint32 `json:"sortOrder,omitempty"`

	// IsDefault indicates whether this is the default address book.
	IsDefault bool `json:"isDefault,omitempty"`

	// IsSubscribed indicates whether the user has subscribed to this
	// address book.
	IsSubscribed bool `json:"isSubscribed,omitempty"`

	// ShareWith maps principal IDs to their sharing rights.
	ShareWith map[jmap.ID]*ShareRights `json:"shareWith,omitempty"`

	// MyRights is the current user's sharing rights for this address book.
	MyRights *ShareRights `json:"myRights,omitempty"`
}

// ShareRights defines the sharing permissions for an address book.
type ShareRights struct {
	// MayRead indicates whether the principal may read items.
	MayRead bool `json:"mayRead"`

	// MayWrite indicates whether the principal may create, update,
	// or destroy items.
	MayWrite bool `json:"mayWrite"`

	// MayAdmin indicates whether the principal may modify sharing.
	MayAdmin bool `json:"mayAdmin"`

	// MayDelete indicates whether the principal may delete the address book.
	MayDelete bool `json:"mayDelete"`
}

// AddressBookGet retrieves AddressBook objects (RFC 9610 Section 3).
type AddressBookGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of AddressBook IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *AddressBookGet) Name() string { return "AddressBook/get" }

// Requires implements jmap.Method.
func (m *AddressBookGet) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// AddressBookGetResponse is the response to AddressBook/get.
type AddressBookGetResponse struct {
	// State is the current state string for this type.
	State string `json:"state"`

	// List contains the requested AddressBook objects.
	List []*AddressBook `json:"list,omitempty"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *AddressBookGetResponse) Name() string { return "AddressBook/get" }

// AddressBookChanges retrieves changes to AddressBooks since a given state
// (RFC 9610 Section 3).
type AddressBookChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *AddressBookChanges) Name() string { return "AddressBook/changes" }

// Requires implements jmap.Method.
func (m *AddressBookChanges) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// AddressBookChangesResponse is the response to AddressBook/changes.
type AddressBookChangesResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of AddressBooks that were created.
	Created []jmap.ID `json:"created,omitempty"`

	// Updated contains IDs of AddressBooks that were updated.
	Updated []jmap.ID `json:"updated,omitempty"`

	// Destroyed contains IDs of AddressBooks that were destroyed.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *AddressBookChangesResponse) Name() string { return "AddressBook/changes" }

// AddressBookSet creates, updates, or destroys AddressBooks
// (RFC 9610 Section 3).
type AddressBookSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to AddressBook objects to create.
	Create map[jmap.ID]*AddressBook `json:"create,omitempty"`

	// Update maps AddressBook IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of AddressBook IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *AddressBookSet) Name() string { return "AddressBook/set" }

// Requires implements jmap.Method.
func (m *AddressBookSet) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// AddressBookSetResponse is the response to AddressBook/set.
type AddressBookSetResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created AddressBook objects.
	Created map[jmap.ID]*AddressBook `json:"created,omitempty"`

	// Updated maps AddressBook IDs to updated AddressBook objects.
	Updated map[jmap.ID]*AddressBook `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed AddressBooks.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps AddressBook IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps AddressBook IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *AddressBookSetResponse) Name() string { return "AddressBook/set" }

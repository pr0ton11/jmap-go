package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Mailbox represents a JMAP Mailbox object (RFC 8621 Section 2).
type Mailbox struct {
	// ID is the server-assigned identifier for this mailbox.
	ID jmap.ID `json:"id,omitempty"`

	// Name is the user-visible name of the mailbox.
	Name string `json:"name"`

	// ParentID is the ID of the parent mailbox, or nil for top-level.
	ParentID *jmap.ID `json:"parentId"`

	// Role is the role of the mailbox, e.g. "inbox", "drafts", etc.
	Role *string `json:"role"`

	// SortOrder defines the sort position among sibling mailboxes.
	SortOrder uint32 `json:"sortOrder"`

	// TotalEmails is the total number of emails in the mailbox.
	TotalEmails uint64 `json:"totalEmails"`

	// UnreadEmails is the number of unread emails in the mailbox.
	UnreadEmails uint64 `json:"unreadEmails"`

	// TotalThreads is the total number of threads in the mailbox.
	TotalThreads uint64 `json:"totalThreads"`

	// UnreadThreads is the number of unread threads in the mailbox.
	UnreadThreads uint64 `json:"unreadThreads"`

	// MyRights describes the access rights for the current user.
	MyRights *MailboxRights `json:"myRights,omitempty"`

	// IsSubscribed indicates whether the mailbox is subscribed to.
	IsSubscribed bool `json:"isSubscribed"`
}

// MailboxRights represents the rights a user has on a mailbox.
type MailboxRights struct {
	MayReadItems   bool `json:"mayReadItems"`
	MayAddItems    bool `json:"mayAddItems"`
	MayRemoveItems bool `json:"mayRemoveItems"`
	MaySetSeen     bool `json:"maySetSeen"`
	MaySetKeywords bool `json:"maySetKeywords"`
	MayCreateChild bool `json:"mayCreateChild"`
	MayRename      bool `json:"mayRename"`
	MayDelete      bool `json:"mayDelete"`
	MaySubmit      bool `json:"maySubmit"`
}

// MailboxFilter is a filter for Mailbox/query (RFC 8621 Section 2.4).
type MailboxFilter struct {
	// ParentID filters by parent mailbox. Nil matches top-level.
	ParentID *jmap.ID `json:"parentId,omitempty"`

	// Name filters by mailbox name (case-insensitive substring match).
	Name *string `json:"name,omitempty"`

	// Role filters by mailbox role.
	Role *string `json:"role,omitempty"`

	// HasAnyRole filters by whether the mailbox has any role.
	HasAnyRole *bool `json:"hasAnyRole,omitempty"`

	// IsSubscribed filters by subscription status.
	IsSubscribed *bool `json:"isSubscribed,omitempty"`
}

// MailboxSort defines the sort order for Mailbox/query results.
type MailboxSort struct {
	// Property is the Mailbox property to sort by.
	Property string `json:"property"`

	// IsAscending controls sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// MailboxGet is the Mailbox/get method (RFC 8621 Section 2.1).
type MailboxGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Mailbox IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *MailboxGet) Name() string { return "Mailbox/get" }

// Requires implements jmap.Method.
func (m *MailboxGet) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// MailboxGetResponse is the response to Mailbox/get.
type MailboxGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Mailbox objects.
	List []*Mailbox `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *MailboxGetResponse) Name() string { return "Mailbox/get" }

// MailboxChanges is the Mailbox/changes method (RFC 8621 Section 2.2).
type MailboxChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state string from a previous response.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changed IDs to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *MailboxChanges) Name() string { return "Mailbox/changes" }

// Requires implements jmap.Method.
func (m *MailboxChanges) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// MailboxChangesResponse is the response to Mailbox/changes.
type MailboxChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state string supplied by the client.
	OldState string `json:"oldState"`

	// NewState is the current state string after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates if there are more changes to fetch.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of mailboxes created since the old state.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of mailboxes updated since the old state.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of mailboxes destroyed since the old state.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *MailboxChangesResponse) Name() string { return "Mailbox/changes" }

// MailboxSet is the Mailbox/set method (RFC 8621 Section 2.5).
type MailboxSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Mailbox objects to create.
	Create map[jmap.ID]*Mailbox `json:"create,omitempty"`

	// Update maps Mailbox IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Mailbox IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`

	// OnDestroyRemoveEmails, if true, removes emails that are only in
	// destroyed mailboxes rather than returning an error.
	OnDestroyRemoveEmails bool `json:"onDestroyRemoveEmails,omitempty"`
}

// Name implements jmap.Method.
func (m *MailboxSet) Name() string { return "Mailbox/set" }

// Requires implements jmap.Method.
func (m *MailboxSet) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// MailboxSetResponse is the response to Mailbox/set.
type MailboxSetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Mailbox objects.
	Created map[jmap.ID]*Mailbox `json:"created,omitempty"`

	// Updated maps Mailbox IDs to updated Mailbox objects.
	Updated map[jmap.ID]*Mailbox `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Mailboxes.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Mailbox IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Mailbox IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *MailboxSetResponse) Name() string { return "Mailbox/set" }

// MailboxQuery is the Mailbox/query method (RFC 8621 Section 2.4).
type MailboxQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *MailboxFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*MailboxSort `json:"sort,omitempty"`

	// Position is the zero-based index of the first result to return.
	Position int64 `json:"position,omitempty"`

	// Anchor is the ID of an item to use as the position reference.
	Anchor *jmap.ID `json:"anchor,omitempty"`

	// AnchorOffset is the offset from the anchor to the first result.
	AnchorOffset int64 `json:"anchorOffset,omitempty"`

	// Limit is the maximum number of results to return.
	Limit *uint64 `json:"limit,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`

	// SortAsTree arranges results as a tree sorted by the given sort.
	SortAsTree bool `json:"sortAsTree,omitempty"`

	// FilterAsTree only includes mailboxes whose ancestors also match.
	FilterAsTree bool `json:"filterAsTree,omitempty"`
}

// Name implements jmap.Method.
func (m *MailboxQuery) Name() string { return "Mailbox/query" }

// Requires implements jmap.Method.
func (m *MailboxQuery) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// MailboxQueryResponse is the response to Mailbox/query.
type MailboxQueryResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// QueryState is the current state of the query.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates if the server supports queryChanges.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result returned.
	Position uint64 `json:"position"`

	// IDs contains the IDs of the matching Mailbox objects.
	IDs []jmap.ID `json:"ids"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit that was applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *MailboxQueryResponse) Name() string { return "Mailbox/query" }

// MailboxQueryChanges is the Mailbox/queryChanges method (RFC 8621 Section 2.6).
type MailboxQueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *MailboxFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*MailboxSort `json:"sort,omitempty"`

	// SinceQueryState is the query state from a previous Mailbox/query.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits changes to those up to and including this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *MailboxQueryChanges) Name() string { return "Mailbox/queryChanges" }

// Requires implements jmap.Method.
func (m *MailboxQueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// MailboxQueryChangesResponse is the response to Mailbox/queryChanges.
type MailboxQueryChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldQueryState is the query state supplied by the client.
	OldQueryState string `json:"oldQueryState"`

	// NewQueryState is the current query state.
	NewQueryState string `json:"newQueryState"`

	// Removed contains IDs removed from the query results.
	Removed []jmap.ID `json:"removed"`

	// Added contains items added to the query results with their positions.
	Added []jmap.AddedItem `json:"added"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *MailboxQueryChangesResponse) Name() string { return "Mailbox/queryChanges" }

package contacts

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ContactCard represents a JMAP ContactCard object (RFC 9610 Section 4),
// using the JSContact Card data model (RFC 9553).
type ContactCard struct {
	// ID is the server-assigned identifier.
	ID jmap.ID `json:"id,omitempty"`

	// AddressBookIDs maps AddressBook IDs to true for each address book
	// containing this card.
	AddressBookIDs map[jmap.ID]bool `json:"addressBookIds,omitempty"`

	// UID is the globally unique identifier for this card.
	UID string `json:"uid,omitempty"`

	// Kind is the kind of entity: "individual", "group", "org",
	// "location", "device", "application".
	Kind *string `json:"kind,omitempty"`

	// Updated is the timestamp when the card was last updated.
	Updated *string `json:"updated,omitempty"`

	// Created is the timestamp when the card was created.
	Created *string `json:"created,omitempty"`

	// Language is the default language of the card.
	Language *string `json:"language,omitempty"`

	// Members maps UIDs to true for group members (when Kind is "group").
	Members map[string]bool `json:"members,omitempty"`

	// Name is the list of name components.
	Name []*NameComponent `json:"name,omitempty"`

	// FullName is the full name as a single string.
	FullName *string `json:"fullName,omitempty"`

	// NickNames maps IDs to nickname objects.
	NickNames map[string]*NickName `json:"nickNames,omitempty"`

	// Organizations maps IDs to organization objects.
	Organizations map[string]*Organization `json:"organizations,omitempty"`

	// Titles maps IDs to title or role objects.
	Titles map[string]*Title `json:"titles,omitempty"`

	// Emails maps IDs to email address objects.
	Emails map[string]*EmailAddress `json:"emails,omitempty"`

	// Phones maps IDs to phone number objects.
	Phones map[string]*Phone `json:"phones,omitempty"`

	// OnlineServices maps IDs to online service objects.
	OnlineServices map[string]*OnlineService `json:"onlineServices,omitempty"`

	// PreferredLanguages maps IDs to language preference objects.
	PreferredLanguages map[string]*LanguagePref `json:"preferredLanguages,omitempty"`

	// Addresses maps IDs to postal address objects.
	Addresses map[string]*Address `json:"addresses,omitempty"`

	// CryptoKeys maps IDs to cryptographic key objects.
	CryptoKeys map[string]*CryptoKey `json:"cryptoKeys,omitempty"`

	// Anniversaries maps IDs to anniversary objects.
	Anniversaries map[string]*Anniversary `json:"anniversaries,omitempty"`

	// PersonalInfo maps IDs to personal information objects.
	PersonalInfo map[string]*PersonalInfo `json:"personalInfo,omitempty"`

	// Notes maps IDs to note objects.
	Notes map[string]*Note `json:"notes,omitempty"`

	// Keywords maps keyword strings to true.
	Keywords map[string]bool `json:"keywords,omitempty"`
}

// ContactCardFilter defines filter criteria for ContactCard/query
// (RFC 9610 Section 4).
type ContactCardFilter struct {
	// InAddressBook filters by address book ID.
	InAddressBook *jmap.ID `json:"inAddressBook,omitempty"`

	// UID filters by the card UID.
	UID *string `json:"uid,omitempty"`

	// HasMember filters group cards by member UID.
	HasMember *string `json:"hasMember,omitempty"`

	// Kind filters by the card kind.
	Kind *string `json:"kind,omitempty"`

	// Email filters by email address (substring match).
	Email *string `json:"email,omitempty"`

	// Phone filters by phone number (substring match).
	Phone *string `json:"phone,omitempty"`

	// Name filters by name (substring match).
	Name *string `json:"name,omitempty"`

	// Text filters by any text property (full-text search).
	Text *string `json:"text,omitempty"`
}

// ContactCardSort defines sort criteria for ContactCard/query.
type ContactCardSort struct {
	// Property is the property name to sort by.
	Property string `json:"property"`

	// IsAscending determines the sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// ContactCardGet retrieves ContactCard objects (RFC 9610 Section 4).
type ContactCardGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of ContactCard IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *ContactCardGet) Name() string { return "ContactCard/get" }

// Requires implements jmap.Method.
func (m *ContactCardGet) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// ContactCardGetResponse is the response to ContactCard/get.
type ContactCardGetResponse struct {
	// State is the current state string for this type.
	State string `json:"state"`

	// List contains the requested ContactCard objects.
	List []*ContactCard `json:"list,omitempty"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ContactCardGetResponse) Name() string { return "ContactCard/get" }

// ContactCardChanges retrieves changes to ContactCards since a given state
// (RFC 9610 Section 4).
type ContactCardChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *ContactCardChanges) Name() string { return "ContactCard/changes" }

// Requires implements jmap.Method.
func (m *ContactCardChanges) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// ContactCardChangesResponse is the response to ContactCard/changes.
type ContactCardChangesResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of ContactCards that were created.
	Created []jmap.ID `json:"created,omitempty"`

	// Updated contains IDs of ContactCards that were updated.
	Updated []jmap.ID `json:"updated,omitempty"`

	// Destroyed contains IDs of ContactCards that were destroyed.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ContactCardChangesResponse) Name() string { return "ContactCard/changes" }

// ContactCardSet creates, updates, or destroys ContactCards
// (RFC 9610 Section 4).
type ContactCardSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to ContactCard objects to create.
	Create map[jmap.ID]*ContactCard `json:"create,omitempty"`

	// Update maps ContactCard IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of ContactCard IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *ContactCardSet) Name() string { return "ContactCard/set" }

// Requires implements jmap.Method.
func (m *ContactCardSet) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// ContactCardSetResponse is the response to ContactCard/set.
type ContactCardSetResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created ContactCard objects.
	Created map[jmap.ID]*ContactCard `json:"created,omitempty"`

	// Updated maps ContactCard IDs to updated ContactCard objects.
	Updated map[jmap.ID]*ContactCard `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed ContactCards.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps ContactCard IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps ContactCard IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ContactCardSetResponse) Name() string { return "ContactCard/set" }

// ContactCardQuery searches for ContactCard IDs matching criteria
// (RFC 9610 Section 4).
type ContactCardQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies the criteria to filter by.
	Filter *ContactCardFilter `json:"filter,omitempty"`

	// Sort specifies the sort order.
	Sort []*ContactCardSort `json:"sort,omitempty"`

	// Position is the zero-based index of the first result to return.
	Position *int64 `json:"position,omitempty"`

	// Anchor is an ID to use as the position reference.
	Anchor *jmap.ID `json:"anchor,omitempty"`

	// AnchorOffset is the offset from the anchor position.
	AnchorOffset *int64 `json:"anchorOffset,omitempty"`

	// Limit is the maximum number of results to return.
	Limit *uint64 `json:"limit,omitempty"`

	// CalculateTotal requests the server to calculate the total count.
	CalculateTotal *bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *ContactCardQuery) Name() string { return "ContactCard/query" }

// Requires implements jmap.Method.
func (m *ContactCardQuery) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// ContactCardQueryResponse is the response to ContactCard/query.
type ContactCardQueryResponse struct {
	// QueryState is the current query state.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates whether the server supports
	// ContactCard/queryChanges for this query.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result.
	Position uint64 `json:"position"`

	// IDs contains the matching ContactCard IDs.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Total is the total number of matching results, if calculated.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ContactCardQueryResponse) Name() string { return "ContactCard/query" }

// ContactCardQueryChanges retrieves changes to a previous ContactCard/query
// result (RFC 9610 Section 4).
type ContactCardQueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies the criteria used in the original query.
	Filter *ContactCardFilter `json:"filter,omitempty"`

	// Sort specifies the sort order used in the original query.
	Sort []*ContactCardSort `json:"sort,omitempty"`

	// SinceQueryState is the query state to compare against.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits results to changes up to this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server to calculate the total count.
	CalculateTotal *bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *ContactCardQueryChanges) Name() string { return "ContactCard/queryChanges" }

// Requires implements jmap.Method.
func (m *ContactCardQueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// ContactCardQueryChangesResponse is the response to
// ContactCard/queryChanges.
type ContactCardQueryChangesResponse struct {
	// OldQueryState is the previous query state.
	OldQueryState string `json:"oldQueryState"`

	// NewQueryState is the new query state.
	NewQueryState string `json:"newQueryState"`

	// Removed contains IDs removed from the query results.
	Removed []jmap.ID `json:"removed,omitempty"`

	// Added contains items added to the query results.
	Added []jmap.AddedItem `json:"added,omitempty"`

	// Total is the total number of results, if calculated.
	Total *uint64 `json:"total,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ContactCardQueryChangesResponse) Name() string { return "ContactCard/queryChanges" }

// ContactCardCopy copies ContactCards from one account to another
// (RFC 9610 Section 4).
type ContactCardCopy struct {
	// FromAccountID is the source account.
	FromAccountID jmap.ID `json:"fromAccountId"`

	// IfFromInState only copies if the source account state matches.
	IfFromInState *string `json:"ifFromInState,omitempty"`

	// AccountID is the destination account.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only copies if the destination account state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to ContactCard objects describing the copy.
	Create map[jmap.ID]*ContactCard `json:"create,omitempty"`

	// OnSuccessDestroyOriginal destroys the original after a successful copy.
	OnSuccessDestroyOriginal *bool `json:"onSuccessDestroyOriginal,omitempty"`

	// DestroyFromIfInState only destroys the original if the source state
	// matches.
	DestroyFromIfInState *string `json:"destroyFromIfInState,omitempty"`
}

// Name implements jmap.Method.
func (m *ContactCardCopy) Name() string { return "ContactCard/copy" }

// Requires implements jmap.Method.
func (m *ContactCardCopy) Requires() []jmap.URI { return []jmap.URI{jmap.ContactsURI} }

// ContactCardCopyResponse is the response to ContactCard/copy.
type ContactCardCopyResponse struct {
	// FromAccountID is the source account.
	FromAccountID jmap.ID `json:"fromAccountId"`

	// AccountID is the destination account.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state of the destination account before the copy.
	OldState string `json:"oldState"`

	// NewState is the state of the destination account after the copy.
	NewState string `json:"newState"`

	// Created maps creation IDs to created ContactCard objects.
	Created map[jmap.ID]*ContactCard `json:"created,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ContactCardCopyResponse) Name() string { return "ContactCard/copy" }

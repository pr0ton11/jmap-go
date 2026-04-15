package calendar

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// EventGet retrieves Event objects
// (draft-ietf-jmap-calendars-26 Section 4.1).
type EventGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Event IDs to retrieve.
	// If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *EventGet) Name() string { return "CalendarEvent/get" }

// Requires implements jmap.Method.
func (m *EventGet) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// EventGetResponse is the response to CalendarEvent/get.
type EventGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Event objects.
	List []*Event `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *EventGetResponse) Name() string { return "CalendarEvent/get" }

// EventChanges retrieves changes to Events since a given
// state (draft-ietf-jmap-calendars-26 Section 4.2).
type EventChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *EventChanges) Name() string { return "CalendarEvent/changes" }

// Requires implements jmap.Method.
func (m *EventChanges) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// EventChangesResponse is the response to CalendarEvent/changes.
type EventChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of Events that were created.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of Events that were updated.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of Events that were destroyed.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *EventChangesResponse) Name() string { return "CalendarEvent/changes" }

// EventSet creates, updates, or destroys Events
// (draft-ietf-jmap-calendars-26 Section 4.3).
type EventSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Event objects to create.
	Create map[jmap.ID]*Event `json:"create,omitempty"`

	// Update maps Event IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Event IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *EventSet) Name() string { return "CalendarEvent/set" }

// Requires implements jmap.Method.
func (m *EventSet) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// EventSetResponse is the response to CalendarEvent/set.
type EventSetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Event objects.
	Created map[jmap.ID]*Event `json:"created,omitempty"`

	// Updated maps Event IDs to updated Event objects.
	Updated map[jmap.ID]*Event `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Events.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Event IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Event IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EventSetResponse) Name() string { return "CalendarEvent/set" }

// EventFilter defines filter criteria for CalendarEvent/query
// (draft-ietf-jmap-calendars-26 Section 4.4).
type EventFilter struct {
	// InCalendar filters events by calendar ID.
	InCalendar *jmap.ID `json:"inCalendar,omitempty"`

	// UID filters events by UID.
	UID *string `json:"uid,omitempty"`

	// After filters events starting at or after this date-time.
	After *string `json:"after,omitempty"`

	// Before filters events starting before this date-time.
	Before *string `json:"before,omitempty"`

	// Text filters events containing this text in any text property.
	Text *string `json:"text,omitempty"`

	// Title filters events containing this text in the title.
	Title *string `json:"title,omitempty"`

	// Description filters events containing this text in the description.
	Description *string `json:"description,omitempty"`

	// Location filters events containing this text in any location.
	Location *string `json:"location,omitempty"`

	// Owner filters events by owner name or email.
	Owner *string `json:"owner,omitempty"`

	// AttendedBy filters events attended by this name or email.
	AttendedBy *string `json:"attendedBy,omitempty"`
}

// EventSort defines the sort order for CalendarEvent/query results.
type EventSort struct {
	// Property is the Event property to sort by.
	Property string `json:"property"`

	// IsAscending controls sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// EventQuery searches for Event IDs matching criteria
// (draft-ietf-jmap-calendars-26 Section 4.4).
type EventQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies the criteria to filter by.
	Filter *EventFilter `json:"filter,omitempty"`

	// Sort specifies the sort order.
	Sort []*EventSort `json:"sort,omitempty"`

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
}

// Name implements jmap.Method.
func (m *EventQuery) Name() string { return "CalendarEvent/query" }

// Requires implements jmap.Method.
func (m *EventQuery) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// EventQueryResponse is the response to CalendarEvent/query.
type EventQueryResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// QueryState is the current state of the query.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates if the server supports queryChanges.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result returned.
	Position uint64 `json:"position"`

	// IDs contains the IDs of the matching Event objects.
	IDs []jmap.ID `json:"ids"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit that was applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EventQueryResponse) Name() string { return "CalendarEvent/query" }

// EventQueryChanges retrieves changes to a previous
// CalendarEvent/query result (draft-ietf-jmap-calendars-26 Section 4.5).
type EventQueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies the criteria used in the original query.
	Filter *EventFilter `json:"filter,omitempty"`

	// Sort specifies the sort order used in the original query.
	Sort []*EventSort `json:"sort,omitempty"`

	// SinceQueryState is the query state from a previous query response.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits changes to those up to and including this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *EventQueryChanges) Name() string { return "CalendarEvent/queryChanges" }

// Requires implements jmap.Method.
func (m *EventQueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// EventQueryChangesResponse is the response to
// CalendarEvent/queryChanges.
type EventQueryChangesResponse struct {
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
func (r *EventQueryChangesResponse) Name() string { return "CalendarEvent/queryChanges" }

// EventCopy copies Events between accounts
// (draft-ietf-jmap-calendars-26 Section 4.6).
type EventCopy struct {
	// FromAccountID is the source account ID.
	FromAccountID jmap.ID `json:"fromAccountId"`

	// IfFromInState only copies if the source account state matches.
	IfFromInState *string `json:"ifFromInState,omitempty"`

	// AccountID is the destination account ID.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only copies if the destination account state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Event objects to copy.
	Create map[jmap.ID]*Event `json:"create,omitempty"`

	// OnSuccessDestroyOriginal destroys the original event after
	// successful copy.
	OnSuccessDestroyOriginal bool `json:"onSuccessDestroyOriginal,omitempty"`

	// DestroyFromIfInState only destroys originals if the source
	// account state matches.
	DestroyFromIfInState *string `json:"destroyFromIfInState,omitempty"`
}

// Name implements jmap.Method.
func (m *EventCopy) Name() string { return "CalendarEvent/copy" }

// Requires implements jmap.Method.
func (m *EventCopy) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// EventCopyResponse is the response to CalendarEvent/copy.
type EventCopyResponse struct {
	// FromAccountID is the source account ID.
	FromAccountID jmap.ID `json:"fromAccountId"`

	// AccountID is the destination account ID.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Event objects.
	Created map[jmap.ID]*Event `json:"created,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EventCopyResponse) Name() string { return "CalendarEvent/copy" }

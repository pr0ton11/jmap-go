// Package calendar implements the JMAP Calendars protocol
// (draft-ietf-jmap-calendars-26), providing Calendar, Event,
// and ParticipantIdentity data types and methods.
package calendar

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// CalendarsCapability represents the urn:ietf:params:jmap:calendars
// capability (draft-ietf-jmap-calendars-26 Section 2).
type CalendarsCapability struct {
	// MaxCalendarsPerEvent is the maximum number of calendars an event
	// may belong to. 0 means no limit.
	MaxCalendarsPerEvent uint64 `json:"maxCalendarsPerEvent,omitempty"`

	// MinDateTime is the earliest date-time the server supports.
	MinDateTime *string `json:"minDateTime,omitempty"`

	// MaxDateTime is the latest date-time the server supports.
	MaxDateTime *string `json:"maxDateTime,omitempty"`

	// MaxExpandedQueryDuration is the maximum duration for expanded queries.
	MaxExpandedQueryDuration *string `json:"maxExpandedQueryDuration,omitempty"`

	// MaxParticipantsPerEvent is the maximum number of participants per event.
	MaxParticipantsPerEvent *uint64 `json:"maxParticipantsPerEvent,omitempty"`

	// MayCreateCalendar indicates whether the user may create calendars.
	MayCreateCalendar bool `json:"mayCreateCalendar,omitempty"`
}

// URI implements jmap.Capability.
func (c *CalendarsCapability) URI() jmap.URI { return jmap.CalendarsURI }

// New implements jmap.Capability.
func (c *CalendarsCapability) New() jmap.Capability { return &CalendarsCapability{} }

// Calendar represents a JMAP Calendar object
// (draft-ietf-jmap-calendars-26 Section 3).
type Calendar struct {
	// ID is the server-assigned identifier for this calendar.
	ID jmap.ID `json:"id,omitempty"`

	// Name is the display name of the calendar.
	Name string `json:"name"`

	// Description is an optional longer description of the calendar.
	Description *string `json:"description,omitempty"`

	// Color is a CSS color value for the calendar.
	Color *string `json:"color,omitempty"`

	// SortOrder determines the display order of the calendar.
	SortOrder uint32 `json:"sortOrder,omitempty"`

	// IsDefault indicates whether this is the default calendar.
	IsDefault bool `json:"isDefault,omitempty"`

	// IsSubscribed indicates whether the user has subscribed to this calendar.
	IsSubscribed bool `json:"isSubscribed,omitempty"`

	// IncludeInAvailability controls free/busy inclusion:
	// "all", "attending", or "none".
	IncludeInAvailability *string `json:"includeInAvailability,omitempty"`

	// DefaultAlertsWithTime maps alert IDs to Alert objects for
	// timed events.
	DefaultAlertsWithTime map[string]*Alert `json:"defaultAlertsWithTime,omitempty"`

	// DefaultAlertsWithoutTime maps alert IDs to Alert objects for
	// all-day events.
	DefaultAlertsWithoutTime map[string]*Alert `json:"defaultAlertsWithoutTime,omitempty"`

	// TimeZone is the IANA time zone identifier for this calendar.
	TimeZone *string `json:"timeZone,omitempty"`

	// ShareWith maps principal IDs to their calendar sharing rights.
	ShareWith map[jmap.ID]*ShareRights `json:"shareWith,omitempty"`

	// MyRights is the current user's rights on this calendar.
	MyRights *ShareRights `json:"myRights,omitempty"`
}

// ShareRights defines the sharing rights for a calendar.
type ShareRights struct {
	// MayReadFreeBusy allows reading free/busy information.
	MayReadFreeBusy bool `json:"mayReadFreeBusy"`

	// MayReadItems allows reading calendar event details.
	MayReadItems bool `json:"mayReadItems"`

	// MayWriteAll allows writing all events in the calendar.
	MayWriteAll bool `json:"mayWriteAll"`

	// MayWriteOwn allows writing events owned by the user.
	MayWriteOwn bool `json:"mayWriteOwn"`

	// MayUpdatePrivate allows updating private properties of events.
	MayUpdatePrivate bool `json:"mayUpdatePrivate"`

	// MayRSVP allows updating RSVP status on events.
	MayRSVP bool `json:"mayRSVP"`

	// MayAdmin allows administering the calendar (e.g. sharing).
	MayAdmin bool `json:"mayAdmin"`

	// MayDelete allows deleting the calendar.
	MayDelete bool `json:"mayDelete"`
}

// Get retrieves Calendar objects
// (draft-ietf-jmap-calendars-26 Section 3.1).
type Get struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Calendar IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *Get) Name() string { return "Calendar/get" }

// Requires implements jmap.Method.
func (m *Get) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// GetResponse is the response to Calendar/get.
type GetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Calendar objects.
	List []*Calendar `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *GetResponse) Name() string { return "Calendar/get" }

// Changes retrieves changes to Calendars since a given state
// (draft-ietf-jmap-calendars-26 Section 3.2).
type Changes struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *Changes) Name() string { return "Calendar/changes" }

// Requires implements jmap.Method.
func (m *Changes) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// ChangesResponse is the response to Calendar/changes.
type ChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of Calendars that were created.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of Calendars that were updated.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of Calendars that were destroyed.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *ChangesResponse) Name() string { return "Calendar/changes" }

// Set creates, updates, or destroys Calendars
// (draft-ietf-jmap-calendars-26 Section 3.3).
type Set struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Calendar objects to create.
	Create map[jmap.ID]*Calendar `json:"create,omitempty"`

	// Update maps Calendar IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Calendar IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *Set) Name() string { return "Calendar/set" }

// Requires implements jmap.Method.
func (m *Set) Requires() []jmap.URI { return []jmap.URI{jmap.CalendarsURI} }

// SetResponse is the response to Calendar/set.
type SetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Calendar objects.
	Created map[jmap.ID]*Calendar `json:"created,omitempty"`

	// Updated maps Calendar IDs to updated Calendar objects.
	Updated map[jmap.ID]*Calendar `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Calendars.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Calendar IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Calendar IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *SetResponse) Name() string { return "Calendar/set" }

// Register registers the Calendars capability and all Calendar,
// Event, and ParticipantIdentity methods. Must be called
// before using these types.
func Register() {
	jmap.RegisterCapability(&CalendarsCapability{})

	// Calendar methods
	jmap.RegisterMethod("Calendar/get", func() jmap.MethodResponse { return &GetResponse{} })
	jmap.RegisterMethod("Calendar/changes", func() jmap.MethodResponse { return &ChangesResponse{} })
	jmap.RegisterMethod("Calendar/set", func() jmap.MethodResponse { return &SetResponse{} })

	// Event methods
	jmap.RegisterMethod("CalendarEvent/get", func() jmap.MethodResponse { return &EventGetResponse{} })
	jmap.RegisterMethod("CalendarEvent/changes", func() jmap.MethodResponse { return &EventChangesResponse{} })
	jmap.RegisterMethod("CalendarEvent/set", func() jmap.MethodResponse { return &EventSetResponse{} })
	jmap.RegisterMethod("CalendarEvent/query", func() jmap.MethodResponse { return &EventQueryResponse{} })
	jmap.RegisterMethod("CalendarEvent/queryChanges", func() jmap.MethodResponse { return &EventQueryChangesResponse{} })
	jmap.RegisterMethod("CalendarEvent/copy", func() jmap.MethodResponse { return &EventCopyResponse{} })

	// ParticipantIdentity methods
	jmap.RegisterMethod("ParticipantIdentity/get", func() jmap.MethodResponse { return &ParticipantIdentityGetResponse{} })
	jmap.RegisterMethod("ParticipantIdentity/changes", func() jmap.MethodResponse { return &ParticipantIdentityChangesResponse{} })
	jmap.RegisterMethod("ParticipantIdentity/set", func() jmap.MethodResponse { return &ParticipantIdentitySetResponse{} })
}

package calendar

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Event represents a JSCalendar Event or Task object
// (draft-ietf-calext-jscalendarbis-15, draft-ietf-jmap-calendars-26 Section 4).
type Event struct {
	// ID is the server-assigned identifier for this event.
	ID jmap.ID `json:"id,omitempty"`

	// CalendarIDs maps calendar IDs to boolean true for each calendar
	// this event belongs to.
	CalendarIDs map[jmap.ID]bool `json:"calendarIds,omitempty"`

	// UID is the globally unique identifier for this event (iCalendar UID).
	UID string `json:"uid,omitempty"`

	// Type is the JSCalendar object type: "Event" or "Task".
	Type string `json:"@type,omitempty"`

	// Updated is the date-time this event was last updated (UTC).
	Updated *string `json:"updated,omitempty"`

	// Created is the date-time this event was created (UTC).
	Created *string `json:"created,omitempty"`

	// Title is the summary/title of the event.
	Title *string `json:"title,omitempty"`

	// Description is the free-text description of the event.
	Description *string `json:"description,omitempty"`

	// DescriptionContentType is the MIME type of the description.
	DescriptionContentType *string `json:"descriptionContentType,omitempty"`

	// Start is the date-time the event starts, e.g. "2024-01-15T10:00:00".
	Start *string `json:"start,omitempty"`

	// TimeZone is the IANA time zone for the start property.
	TimeZone *string `json:"timeZone,omitempty"`

	// Duration is the length of the event, e.g. "PT1H".
	Duration *string `json:"duration,omitempty"`

	// ShowWithoutTime indicates the event should be displayed as all-day.
	ShowWithoutTime bool `json:"showWithoutTime,omitempty"`

	// Status is the event status: "confirmed", "tentative", or "cancelled".
	Status *string `json:"status,omitempty"`

	// FreeBusyStatus controls how this event affects free/busy.
	FreeBusyStatus *string `json:"freeBusyStatus,omitempty"`

	// Priority is the event priority (0-9, 0 = undefined).
	Priority *int `json:"priority,omitempty"`

	// Privacy is the privacy level: "public", "private", or "secret".
	Privacy *string `json:"privacy,omitempty"`

	// Sequence is the revision sequence number.
	Sequence *uint64 `json:"sequence,omitempty"`

	// Locations maps location IDs to Location objects.
	Locations map[string]*Location `json:"locations,omitempty"`

	// VirtualLocations maps virtual location IDs to VirtualLocation objects.
	VirtualLocations map[string]*VirtualLocation `json:"virtualLocations,omitempty"`

	// Links maps link IDs to Link objects.
	Links map[string]*Link `json:"links,omitempty"`

	// Keywords maps keyword strings to boolean true.
	Keywords map[string]bool `json:"keywords,omitempty"`

	// Categories maps category names to boolean true.
	Categories map[string]bool `json:"categories,omitempty"`

	// Color is a CSS color value for the event.
	Color *string `json:"color,omitempty"`

	// RecurrenceRules defines the recurrence pattern for the event.
	RecurrenceRules []*RecurrenceRule `json:"recurrenceRules,omitempty"`

	// RecurrenceOverrides maps recurrence instance dates to overridden
	// Event objects.
	RecurrenceOverrides map[string]*Event `json:"recurrenceOverrides,omitempty"`

	// ExcludedRecurrenceRules defines patterns for excluded recurrence dates.
	ExcludedRecurrenceRules []*RecurrenceRule `json:"excludedRecurrenceRules,omitempty"`

	// Participants maps participant IDs to Participant objects.
	Participants map[string]*Participant `json:"participants,omitempty"`

	// ReplyTo maps method strings (e.g. "imip") to URIs for RSVP replies.
	ReplyTo map[string]string `json:"replyTo,omitempty"`

	// Alerts maps alert IDs to Alert objects.
	Alerts map[string]*Alert `json:"alerts,omitempty"`

	// UseDefaultAlerts indicates whether to use the calendar's default alerts.
	UseDefaultAlerts bool `json:"useDefaultAlerts,omitempty"`

	// Method is the scheduling method (e.g. "request", "reply").
	Method *string `json:"method,omitempty"`

	// ProdID is the product identifier that created this event.
	ProdID *string `json:"prodId,omitempty"`
}

// Location represents a physical location for a calendar event
// (draft-ietf-calext-jscalendarbis-15 Section 4.4.1).
type Location struct {
	// Name is the human-readable name of the location.
	Name *string `json:"name,omitempty"`

	// Description is a longer description of the location.
	Description *string `json:"description,omitempty"`

	// RelativeTo defines the relation to the event start time.
	RelativeTo *string `json:"relativeTo,omitempty"`

	// TimeZone is the IANA time zone of the location.
	TimeZone *string `json:"timeZone,omitempty"`

	// Coordinates is the geographic coordinates (RFC 5870 geo: URI).
	Coordinates *string `json:"coordinates,omitempty"`

	// Links maps link IDs to Link objects for this location.
	Links map[string]*Link `json:"links,omitempty"`
}

// VirtualLocation represents a virtual/online location for a calendar event
// (draft-ietf-calext-jscalendarbis-15 Section 4.4.2).
type VirtualLocation struct {
	// Name is the human-readable name of the virtual location.
	Name *string `json:"name,omitempty"`

	// URI is the connection URI for the virtual location.
	URI string `json:"uri"`

	// Description is a longer description of the virtual location.
	Description *string `json:"description,omitempty"`

	// Features maps feature names to boolean true, e.g. "audio", "video".
	Features map[string]bool `json:"features,omitempty"`
}

// Link represents a link associated with a calendar event
// (draft-ietf-calext-jscalendarbis-15 Section 4.5.1).
type Link struct {
	// Href is the URI of the link.
	Href string `json:"href"`

	// ContentType is the MIME type of the linked resource.
	ContentType *string `json:"contentType,omitempty"`

	// Size is the size in octets of the linked resource.
	Size *uint64 `json:"size,omitempty"`

	// Rel is the relation type of the link (e.g. "icon", "enclosure").
	Rel *string `json:"rel,omitempty"`

	// Display indicates how to present the link: "badge", "graphic",
	// "fullsize", or "thumbnail".
	Display *string `json:"display,omitempty"`

	// Title is a human-readable description of the link.
	Title *string `json:"title,omitempty"`
}

// RecurrenceRule defines a recurrence pattern
// (draft-ietf-calext-jscalendarbis-15 Section 4.3.1).
type RecurrenceRule struct {
	// Frequency is the recurrence frequency: "yearly", "monthly",
	// "weekly", "daily", "hourly", "minutely", or "secondly".
	Frequency string `json:"frequency"`

	// Interval is the interval between recurrences.
	Interval *uint64 `json:"interval,omitempty"`

	// RScale is the calendar scale to use (default "gregorian").
	RScale *string `json:"rscale,omitempty"`

	// Skip defines behavior when a date does not exist: "omit",
	// "backward", or "forward".
	Skip *string `json:"skip,omitempty"`

	// FirstDayOfWeek is the first day of the week for weekly rules.
	FirstDayOfWeek *string `json:"firstDayOfWeek,omitempty"`

	// ByDay restricts recurrence by day of the week.
	ByDay []*NDay `json:"byDay,omitempty"`

	// ByMonthDay restricts recurrence by day of the month.
	ByMonthDay []int `json:"byMonthDay,omitempty"`

	// ByMonth restricts recurrence by month.
	ByMonth []string `json:"byMonth,omitempty"`

	// ByYearDay restricts recurrence by day of the year.
	ByYearDay []int `json:"byYearDay,omitempty"`

	// ByWeekNo restricts recurrence by week number.
	ByWeekNo []int `json:"byWeekNo,omitempty"`

	// ByHour restricts recurrence by hour.
	ByHour []uint `json:"byHour,omitempty"`

	// ByMinute restricts recurrence by minute.
	ByMinute []uint `json:"byMinute,omitempty"`

	// BySecond restricts recurrence by second.
	BySecond []uint `json:"bySecond,omitempty"`

	// BySetPosition restricts recurrence by position within the set.
	BySetPosition []int `json:"bySetPosition,omitempty"`

	// Count is the maximum number of occurrences.
	Count *uint64 `json:"count,omitempty"`

	// Until is the end date-time for the recurrence.
	Until *string `json:"until,omitempty"`
}

// NDay represents a day within a recurrence rule, optionally with
// an nth-of-period qualifier.
type NDay struct {
	// Day is the day of the week: "mo", "tu", "we", "th", "fr", "sa", "su".
	Day string `json:"day"`

	// NthOfPeriod restricts to the nth occurrence within the period.
	NthOfPeriod *int `json:"nthOfPeriod,omitempty"`
}

// Participant represents a participant of a calendar event
// (draft-ietf-calext-jscalendarbis-15 Section 4.6.1).
type Participant struct {
	// Type is the participant type, e.g. "individual", "group".
	Type string `json:"@type,omitempty"`

	// Name is the display name of the participant.
	Name string `json:"name"`

	// Email is the email address of the participant.
	Email *string `json:"email,omitempty"`

	// SendTo maps delivery methods (e.g. "imip") to URIs.
	SendTo map[string]string `json:"sendTo,omitempty"`

	// Kind is the kind of entity: "individual", "group", "resource",
	// "location", or "other".
	Kind *string `json:"kind,omitempty"`

	// Roles maps role names to boolean true, e.g. "attendee", "chair".
	Roles map[string]bool `json:"roles,omitempty"`

	// ParticipationStatus is the participation status:
	// "needs-action", "accepted", "declined", "tentative", "delegated".
	ParticipationStatus *string `json:"participationStatus,omitempty"`

	// ParticipationComment is a comment about the participation status.
	ParticipationComment *string `json:"participationComment,omitempty"`

	// ExpectReply indicates whether a reply is expected from this participant.
	ExpectReply bool `json:"expectReply,omitempty"`

	// ScheduleSequence is the sequence number for scheduling messages.
	ScheduleSequence *uint64 `json:"scheduleSequence,omitempty"`

	// ScheduleUpdated is the date-time of the last scheduling update.
	ScheduleUpdated *string `json:"scheduleUpdated,omitempty"`

	// ScheduleAgent indicates who sends scheduling messages:
	// "server", "client", or "none".
	ScheduleAgent *string `json:"scheduleAgent,omitempty"`

	// ScheduleForceSend forces sending a scheduling message even when
	// normally not needed: "request", "reply".
	ScheduleForceSend *string `json:"scheduleForceSend,omitempty"`

	// InvitedBy is the participant ID of the person who invited this
	// participant.
	InvitedBy *string `json:"invitedBy,omitempty"`

	// DelegatedTo maps participant IDs to boolean true for delegation.
	DelegatedTo map[string]bool `json:"delegatedTo,omitempty"`

	// DelegatedFrom maps participant IDs to boolean true for delegation.
	DelegatedFrom map[string]bool `json:"delegatedFrom,omitempty"`

	// MemberOf maps group participant IDs to boolean true.
	MemberOf map[string]bool `json:"memberOf,omitempty"`

	// Links maps link IDs to Link objects for this participant.
	Links map[string]*Link `json:"links,omitempty"`
}

// Alert represents an alert/reminder for a calendar event
// (draft-ietf-calext-jscalendarbis-15 Section 4.7.1).
type Alert struct {
	// Trigger defines when the alert fires.
	Trigger *AlertTrigger `json:"trigger,omitempty"`

	// Action is the alert action: "display" or "email".
	Action string `json:"action"`

	// RelatedTo maps alert IDs to Relation objects.
	RelatedTo map[string]*Relation `json:"relatedTo,omitempty"`

	// Acknowledged is the date-time this alert was acknowledged (UTC).
	Acknowledged *string `json:"acknowledged,omitempty"`
}

// AlertTrigger defines when an alert fires
// (draft-ietf-calext-jscalendarbis-15 Section 4.7.2).
type AlertTrigger struct {
	// Type is the trigger type: "OffsetTrigger" or "AbsoluteTrigger".
	Type string `json:"@type"`

	// Offset is the duration offset from the event start or end.
	// Used when Type is "OffsetTrigger".
	Offset *string `json:"offset,omitempty"`

	// RelativeTo indicates what the offset is relative to:
	// "start" or "end". Used when Type is "OffsetTrigger".
	RelativeTo *string `json:"relativeTo,omitempty"`

	// When is the absolute date-time for the trigger.
	// Used when Type is "AbsoluteTrigger".
	When *string `json:"when,omitempty"`
}

// Relation represents a relationship to another object
// (draft-ietf-calext-jscalendarbis-15 Section 4.1.1).
type Relation struct {
	// Relation maps relation type strings to boolean true,
	// e.g. "first", "next", "child", "parent".
	Relation map[string]bool `json:"relation,omitempty"`
}

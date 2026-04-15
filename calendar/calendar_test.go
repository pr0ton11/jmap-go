package calendar

import (
	"encoding/json"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

func init() {
	Register()
}

// TestCalendarsCapability verifies the capability URI and New factory.
func TestCalendarsCapability(t *testing.T) {
	c := &CalendarsCapability{}

	if got := c.URI(); got != jmap.CalendarsURI {
		t.Errorf("CalendarsCapability.URI() = %q, want %q", got, jmap.CalendarsURI)
	}

	newCap := c.New()
	if _, ok := newCap.(*CalendarsCapability); !ok {
		t.Errorf("CalendarsCapability.New() returned %T, want *CalendarsCapability", newCap)
	}
}

// TestCalendarsCapabilityJSON tests JSON round-trip of CalendarsCapability.
func TestCalendarsCapabilityJSON(t *testing.T) {
	maxPart := uint64(100)
	c := &CalendarsCapability{
		MaxCalendarsPerEvent:     5,
		MinDateTime:              new("1970-01-01T00:00:00"),
		MaxDateTime:              new("2100-12-31T23:59:59"),
		MaxExpandedQueryDuration: new("P365D"),
		MaxParticipantsPerEvent:  &maxPart,
		MayCreateCalendar:        true,
	}

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded CalendarsCapability
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.MaxCalendarsPerEvent != 5 {
		t.Errorf("MaxCalendarsPerEvent = %d, want 5", decoded.MaxCalendarsPerEvent)
	}
	if decoded.MinDateTime == nil || *decoded.MinDateTime != "1970-01-01T00:00:00" {
		t.Errorf("MinDateTime = %v, want 1970-01-01T00:00:00", decoded.MinDateTime)
	}
	if decoded.MaxParticipantsPerEvent == nil || *decoded.MaxParticipantsPerEvent != 100 {
		t.Errorf("MaxParticipantsPerEvent = %v, want 100", decoded.MaxParticipantsPerEvent)
	}
	if !decoded.MayCreateCalendar {
		t.Error("MayCreateCalendar should be true")
	}
}

// TestCalendarJSON tests JSON round-trip for a Calendar object.
func TestCalendarJSON(t *testing.T) {
	desc := "Work meetings"
	color := "#0000FF"
	tz := "America/New_York"
	avail := "all"
	offset := "-PT15M"

	cal := &Calendar{
		ID:                    "cal-1",
		Name:                  "Work",
		Description:           &desc,
		Color:                 &color,
		SortOrder:             1,
		IsDefault:             true,
		IsSubscribed:          true,
		IncludeInAvailability: &avail,
		TimeZone:              &tz,
		DefaultAlertsWithTime: map[string]*Alert{
			"alert-1": {
				Trigger: &AlertTrigger{
					Type:       "OffsetTrigger",
					Offset:     &offset,
					RelativeTo: new("start"),
				},
				Action: "display",
			},
		},
		ShareWith: map[jmap.ID]*ShareRights{
			"user-2": {
				MayReadFreeBusy:  true,
				MayReadItems:     true,
				MayWriteAll:      false,
				MayWriteOwn:      true,
				MayUpdatePrivate: true,
				MayRSVP:          true,
				MayAdmin:         false,
				MayDelete:        false,
			},
		},
		MyRights: &ShareRights{
			MayReadFreeBusy:  true,
			MayReadItems:     true,
			MayWriteAll:      true,
			MayWriteOwn:      true,
			MayUpdatePrivate: true,
			MayRSVP:          true,
			MayAdmin:         true,
			MayDelete:        true,
		},
	}

	data, err := json.Marshal(cal)
	if err != nil {
		t.Fatalf("Marshal Calendar: %v", err)
	}

	var decoded Calendar
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal Calendar: %v", err)
	}

	if decoded.ID != "cal-1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "cal-1")
	}
	if decoded.Name != "Work" {
		t.Errorf("Name = %q, want %q", decoded.Name, "Work")
	}
	if decoded.Description == nil || *decoded.Description != desc {
		t.Errorf("Description = %v, want %q", decoded.Description, desc)
	}
	if !decoded.IsDefault {
		t.Error("IsDefault should be true")
	}
	if decoded.DefaultAlertsWithTime == nil {
		t.Fatal("DefaultAlertsWithTime should not be nil")
	}
	alert := decoded.DefaultAlertsWithTime["alert-1"]
	if alert == nil || alert.Action != "display" {
		t.Errorf("DefaultAlertsWithTime[alert-1] = %v, want display alert", alert)
	}
	if decoded.ShareWith == nil || decoded.ShareWith["user-2"] == nil {
		t.Fatal("ShareWith[user-2] should not be nil")
	}
	if !decoded.ShareWith["user-2"].MayReadFreeBusy {
		t.Error("ShareWith[user-2].MayReadFreeBusy should be true")
	}
	if decoded.MyRights == nil || !decoded.MyRights.MayAdmin {
		t.Error("MyRights.MayAdmin should be true")
	}
}

// TestCalendarOmitEmpty ensures optional fields are omitted when nil/zero.
func TestCalendarOmitEmpty(t *testing.T) {
	cal := &Calendar{
		Name: "Minimal",
	}

	data, err := json.Marshal(cal)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	for _, key := range []string{"id", "description", "color", "sortOrder",
		"isDefault", "isSubscribed", "includeInAvailability",
		"defaultAlertsWithTime", "defaultAlertsWithoutTime",
		"timeZone", "shareWith", "myRights"} {
		if _, ok := raw[key]; ok {
			t.Errorf("expected %q to be omitted, but it was present", key)
		}
	}

	// "name" should be present
	if _, ok := raw["name"]; !ok {
		t.Error("expected 'name' to be present")
	}
}

// TestCalendarMethodNames verifies all Calendar method Name() and Requires().
func TestCalendarMethodNames(t *testing.T) {
	tests := []struct {
		method   jmap.Method
		wantName string
	}{
		{&Get{}, "Calendar/get"},
		{&Changes{}, "Calendar/changes"},
		{&Set{}, "Calendar/set"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != jmap.CalendarsURI {
				t.Errorf("Requires() = %v, want [%s]", requires, jmap.CalendarsURI)
			}
		})
	}
}

// TestCalendarResponseNames verifies all Calendar response Name().
func TestCalendarResponseNames(t *testing.T) {
	tests := []struct {
		resp     jmap.MethodResponse
		wantName string
	}{
		{&GetResponse{}, "Calendar/get"},
		{&ChangesResponse{}, "Calendar/changes"},
		{&SetResponse{}, "Calendar/set"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.resp.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

// TestCalendarEventJSON tests JSON round-trip for an Event.
func TestCalendarEventJSON(t *testing.T) {
	seq := uint64(1)
	prio := 5

	event := &Event{
		ID:          "ev-1",
		CalendarIDs: map[jmap.ID]bool{"cal-1": true},
		UID:         "uid-12345@example.com",
		Type:        "Event",
		Title:       new("Team Standup"),
		Description: new("Daily standup meeting"),
		Start:       new("2024-01-15T10:00:00"),
		TimeZone:    new("America/New_York"),
		Duration:    new("PT30M"),
		Status:      new("confirmed"),
		Priority:    &prio,
		Privacy:     new("public"),
		Sequence:    &seq,
		Locations: map[string]*Location{
			"loc-1": {
				Name:        new("Conference Room A"),
				Description: new("Building 1, Floor 3"),
				Coordinates: new("geo:40.7128,-74.0060"),
			},
		},
		VirtualLocations: map[string]*VirtualLocation{
			"vloc-1": {
				Name: new("Zoom Meeting"),
				URI:  "https://zoom.us/j/123456",
				Features: map[string]bool{
					"audio": true,
					"video": true,
				},
			},
		},
		Keywords:   map[string]bool{"standup": true, "daily": true},
		Categories: map[string]bool{"meetings": true},
		Participants: map[string]*Participant{
			"p-1": {
				Name:                "Alice",
				Email:               new("alice@example.com"),
				SendTo:              map[string]string{"imip": "mailto:alice@example.com"},
				Roles:               map[string]bool{"attendee": true},
				ParticipationStatus: new("accepted"),
			},
		},
		ReplyTo: map[string]string{"imip": "mailto:organizer@example.com"},
		Alerts: map[string]*Alert{
			"a-1": {
				Trigger: &AlertTrigger{
					Type:       "OffsetTrigger",
					Offset:     new("-PT10M"),
					RelativeTo: new("start"),
				},
				Action: "display",
			},
		},
		RecurrenceRules: []*RecurrenceRule{
			{
				Frequency: "weekly",
				ByDay: []*NDay{
					{Day: "mo"},
					{Day: "we"},
					{Day: "fr"},
				},
			},
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal Event: %v", err)
	}

	var decoded Event
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal Event: %v", err)
	}

	if decoded.ID != "ev-1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "ev-1")
	}
	if decoded.UID != "uid-12345@example.com" {
		t.Errorf("UID = %q, want %q", decoded.UID, "uid-12345@example.com")
	}
	if decoded.Type != "Event" {
		t.Errorf("Type = %q, want %q", decoded.Type, "Event")
	}
	if decoded.Title == nil || *decoded.Title != "Team Standup" {
		t.Errorf("Title = %v, want %q", decoded.Title, "Team Standup")
	}
	if decoded.Start == nil || *decoded.Start != "2024-01-15T10:00:00" {
		t.Errorf("Start = %v, want %q", decoded.Start, "2024-01-15T10:00:00")
	}
	if decoded.Priority == nil || *decoded.Priority != 5 {
		t.Errorf("Priority = %v, want 5", decoded.Priority)
	}
	if decoded.Sequence == nil || *decoded.Sequence != 1 {
		t.Errorf("Sequence = %v, want 1", decoded.Sequence)
	}

	// Locations
	if decoded.Locations == nil || decoded.Locations["loc-1"] == nil {
		t.Fatal("Locations[loc-1] should not be nil")
	}
	if decoded.Locations["loc-1"].Name == nil || *decoded.Locations["loc-1"].Name != "Conference Room A" {
		t.Errorf("Locations[loc-1].Name = %v, want Conference Room A", decoded.Locations["loc-1"].Name)
	}

	// VirtualLocations
	if decoded.VirtualLocations == nil || decoded.VirtualLocations["vloc-1"] == nil {
		t.Fatal("VirtualLocations[vloc-1] should not be nil")
	}
	if decoded.VirtualLocations["vloc-1"].URI != "https://zoom.us/j/123456" {
		t.Errorf("VirtualLocations[vloc-1].URI = %q", decoded.VirtualLocations["vloc-1"].URI)
	}

	// Participants
	if decoded.Participants == nil || decoded.Participants["p-1"] == nil {
		t.Fatal("Participants[p-1] should not be nil")
	}
	if decoded.Participants["p-1"].Name != "Alice" {
		t.Errorf("Participants[p-1].Name = %q, want Alice", decoded.Participants["p-1"].Name)
	}

	// RecurrenceRules
	if len(decoded.RecurrenceRules) != 1 {
		t.Fatalf("RecurrenceRules len = %d, want 1", len(decoded.RecurrenceRules))
	}
	if decoded.RecurrenceRules[0].Frequency != "weekly" {
		t.Errorf("RecurrenceRules[0].Frequency = %q, want weekly", decoded.RecurrenceRules[0].Frequency)
	}
	if len(decoded.RecurrenceRules[0].ByDay) != 3 {
		t.Errorf("RecurrenceRules[0].ByDay len = %d, want 3", len(decoded.RecurrenceRules[0].ByDay))
	}

	// Alerts
	if decoded.Alerts == nil || decoded.Alerts["a-1"] == nil {
		t.Fatal("Alerts[a-1] should not be nil")
	}
	if decoded.Alerts["a-1"].Action != "display" {
		t.Errorf("Alerts[a-1].Action = %q, want display", decoded.Alerts["a-1"].Action)
	}
}

// TestCalendarEventMethodNames verifies all CalendarEvent method Name()
// and Requires().
func TestCalendarEventMethodNames(t *testing.T) {
	tests := []struct {
		method   jmap.Method
		wantName string
	}{
		{&EventGet{}, "CalendarEvent/get"},
		{&EventChanges{}, "CalendarEvent/changes"},
		{&EventSet{}, "CalendarEvent/set"},
		{&EventQuery{}, "CalendarEvent/query"},
		{&EventQueryChanges{}, "CalendarEvent/queryChanges"},
		{&EventCopy{}, "CalendarEvent/copy"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != jmap.CalendarsURI {
				t.Errorf("Requires() = %v, want [%s]", requires, jmap.CalendarsURI)
			}
		})
	}
}

// TestCalendarEventResponseNames verifies all CalendarEvent response Name().
func TestCalendarEventResponseNames(t *testing.T) {
	tests := []struct {
		resp     jmap.MethodResponse
		wantName string
	}{
		{&EventGetResponse{}, "CalendarEvent/get"},
		{&EventChangesResponse{}, "CalendarEvent/changes"},
		{&EventSetResponse{}, "CalendarEvent/set"},
		{&EventQueryResponse{}, "CalendarEvent/query"},
		{&EventQueryChangesResponse{}, "CalendarEvent/queryChanges"},
		{&EventCopyResponse{}, "CalendarEvent/copy"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.resp.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

// TestParticipantIdentityJSON tests JSON round-trip for ParticipantIdentity.
func TestParticipantIdentityJSON(t *testing.T) {
	pi := &ParticipantIdentity{
		ID:   "pi-1",
		Name: "Alice Smith",
		SendTo: map[string]string{
			"imip": "mailto:alice@example.com",
		},
	}

	data, err := json.Marshal(pi)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ParticipantIdentity
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.ID != "pi-1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "pi-1")
	}
	if decoded.Name != "Alice Smith" {
		t.Errorf("Name = %q, want %q", decoded.Name, "Alice Smith")
	}
	if decoded.SendTo == nil || decoded.SendTo["imip"] != "mailto:alice@example.com" {
		t.Errorf("SendTo = %v, want {imip: mailto:alice@example.com}", decoded.SendTo)
	}
}

// TestParticipantIdentityMethodNames verifies all ParticipantIdentity
// method Name() and Requires().
func TestParticipantIdentityMethodNames(t *testing.T) {
	tests := []struct {
		method   jmap.Method
		wantName string
	}{
		{&ParticipantIdentityGet{}, "ParticipantIdentity/get"},
		{&ParticipantIdentityChanges{}, "ParticipantIdentity/changes"},
		{&ParticipantIdentitySet{}, "ParticipantIdentity/set"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != jmap.CalendarsURI {
				t.Errorf("Requires() = %v, want [%s]", requires, jmap.CalendarsURI)
			}
		})
	}
}

// TestParticipantIdentityResponseNames verifies all ParticipantIdentity
// response Name().
func TestParticipantIdentityResponseNames(t *testing.T) {
	tests := []struct {
		resp     jmap.MethodResponse
		wantName string
	}{
		{&ParticipantIdentityGetResponse{}, "ParticipantIdentity/get"},
		{&ParticipantIdentityChangesResponse{}, "ParticipantIdentity/changes"},
		{&ParticipantIdentitySetResponse{}, "ParticipantIdentity/set"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.resp.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

// TestEventFilterJSON tests JSON round-trip of EventFilter.
func TestEventFilterJSON(t *testing.T) {
	calID := jmap.ID("cal-1")
	f := &EventFilter{
		InCalendar:  &calID,
		UID:         new("uid-123"),
		After:       new("2024-01-01T00:00:00"),
		Before:      new("2024-12-31T23:59:59"),
		Text:        new("standup"),
		Title:       new("Team"),
		Description: new("daily"),
		Location:    new("Room A"),
		Owner:       new("alice"),
		AttendedBy:  new("bob"),
	}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EventFilter
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.InCalendar == nil || *decoded.InCalendar != "cal-1" {
		t.Errorf("InCalendar = %v, want cal-1", decoded.InCalendar)
	}
	if decoded.UID == nil || *decoded.UID != "uid-123" {
		t.Errorf("UID = %v, want uid-123", decoded.UID)
	}
	if decoded.After == nil || *decoded.After != "2024-01-01T00:00:00" {
		t.Errorf("After = %v, want 2024-01-01T00:00:00", decoded.After)
	}
	if decoded.Text == nil || *decoded.Text != "standup" {
		t.Errorf("Text = %v, want standup", decoded.Text)
	}
}

// TestEventFilterOmitEmpty ensures EventFilter omits nil fields.
func TestEventFilterOmitEmpty(t *testing.T) {
	f := &EventFilter{}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if string(data) != "{}" {
		t.Errorf("empty EventFilter = %s, want {}", string(data))
	}
}

// TestEventSortJSON tests JSON round-trip of EventSort.
func TestEventSortJSON(t *testing.T) {
	asc := false
	s := &EventSort{
		Property:    "start",
		IsAscending: &asc,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EventSort
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Property != "start" {
		t.Errorf("Property = %q, want start", decoded.Property)
	}
	if decoded.IsAscending == nil || *decoded.IsAscending != false {
		t.Errorf("IsAscending = %v, want false", decoded.IsAscending)
	}
}

// TestEventCopyJSON tests JSON round-trip of EventCopy.
func TestEventCopyJSON(t *testing.T) {
	m := &EventCopy{
		FromAccountID:            "acct-source",
		IfFromInState:            new("s1"),
		AccountID:                "acct-dest",
		IfInState:                new("s2"),
		OnSuccessDestroyOriginal: true,
		DestroyFromIfInState:     new("s1"),
		Create: map[jmap.ID]*Event{
			"new-1": {
				CalendarIDs: map[jmap.ID]bool{"cal-dest": true},
			},
		},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EventCopy
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.FromAccountID != "acct-source" {
		t.Errorf("FromAccountID = %q, want acct-source", decoded.FromAccountID)
	}
	if decoded.AccountID != "acct-dest" {
		t.Errorf("AccountID = %q, want acct-dest", decoded.AccountID)
	}
	if !decoded.OnSuccessDestroyOriginal {
		t.Error("OnSuccessDestroyOriginal should be true")
	}
	if decoded.DestroyFromIfInState == nil || *decoded.DestroyFromIfInState != "s1" {
		t.Errorf("DestroyFromIfInState = %v, want s1", decoded.DestroyFromIfInState)
	}
}

// TestRecurrenceRuleJSON tests JSON round-trip of a complex RecurrenceRule.
func TestRecurrenceRuleJSON(t *testing.T) {
	interval := uint64(2)
	count := uint64(10)
	rule := &RecurrenceRule{
		Frequency:      "monthly",
		Interval:       &interval,
		RScale:         new("gregorian"),
		Skip:           new("omit"),
		FirstDayOfWeek: new("mo"),
		ByDay: []*NDay{
			{Day: "fr", NthOfPeriod: new(2)},
		},
		ByMonthDay:    []int{15, 30},
		ByMonth:       []string{"1", "6"},
		ByHour:        []uint{9, 17},
		ByMinute:      []uint{0, 30},
		BySecond:      []uint{0},
		BySetPosition: []int{-1},
		Count:         &count,
	}

	data, err := json.Marshal(rule)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded RecurrenceRule
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Frequency != "monthly" {
		t.Errorf("Frequency = %q, want monthly", decoded.Frequency)
	}
	if decoded.Interval == nil || *decoded.Interval != 2 {
		t.Errorf("Interval = %v, want 2", decoded.Interval)
	}
	if len(decoded.ByDay) != 1 || decoded.ByDay[0].Day != "fr" {
		t.Errorf("ByDay = %v, want [{fr 2}]", decoded.ByDay)
	}
	if decoded.ByDay[0].NthOfPeriod == nil || *decoded.ByDay[0].NthOfPeriod != 2 {
		t.Errorf("ByDay[0].NthOfPeriod = %v, want 2", decoded.ByDay[0].NthOfPeriod)
	}
	if len(decoded.ByMonthDay) != 2 || decoded.ByMonthDay[0] != 15 {
		t.Errorf("ByMonthDay = %v, want [15, 30]", decoded.ByMonthDay)
	}
	if decoded.Count == nil || *decoded.Count != 10 {
		t.Errorf("Count = %v, want 10", decoded.Count)
	}
}

// TestAlertTriggerJSON tests JSON round-trip of AlertTrigger variants.
func TestAlertTriggerJSON(t *testing.T) {
	t.Run("OffsetTrigger", func(t *testing.T) {
		trigger := &AlertTrigger{
			Type:       "OffsetTrigger",
			Offset:     new("-PT15M"),
			RelativeTo: new("start"),
		}

		data, err := json.Marshal(trigger)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}

		var decoded AlertTrigger
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}

		if decoded.Type != "OffsetTrigger" {
			t.Errorf("Type = %q, want OffsetTrigger", decoded.Type)
		}
		if decoded.Offset == nil || *decoded.Offset != "-PT15M" {
			t.Errorf("Offset = %v, want -PT15M", decoded.Offset)
		}
	})

	t.Run("AbsoluteTrigger", func(t *testing.T) {
		trigger := &AlertTrigger{
			Type: "AbsoluteTrigger",
			When: new("2024-01-15T09:45:00Z"),
		}

		data, err := json.Marshal(trigger)
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}

		var decoded AlertTrigger
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}

		if decoded.Type != "AbsoluteTrigger" {
			t.Errorf("Type = %q, want AbsoluteTrigger", decoded.Type)
		}
		if decoded.When == nil || *decoded.When != "2024-01-15T09:45:00Z" {
			t.Errorf("When = %v, want 2024-01-15T09:45:00Z", decoded.When)
		}
	})
}

// TestLinkJSON tests JSON round-trip of Link.
func TestLinkJSON(t *testing.T) {
	size := uint64(1024)
	link := &Link{
		Href:        "https://example.com/file.pdf",
		ContentType: new("application/pdf"),
		Size:        &size,
		Rel:         new("enclosure"),
		Display:     new("badge"),
		Title:       new("Meeting notes"),
	}

	data, err := json.Marshal(link)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Link
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Href != "https://example.com/file.pdf" {
		t.Errorf("Href = %q", decoded.Href)
	}
	if decoded.Size == nil || *decoded.Size != 1024 {
		t.Errorf("Size = %v, want 1024", decoded.Size)
	}
}

// TestEventSetJSON tests JSON round-trip of EventSet.
func TestEventSetJSON(t *testing.T) {
	m := &EventSet{
		AccountID: "acct1",
		IfInState: new("s1"),
		Create: map[jmap.ID]*Event{
			"new-1": {
				CalendarIDs: map[jmap.ID]bool{"cal-1": true},
				Title:       new("New Event"),
				Start:       new("2024-06-01T14:00:00"),
				Duration:    new("PT1H"),
			},
		},
		Destroy: []jmap.ID{"ev-old"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EventSet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.AccountID != "acct1" {
		t.Errorf("AccountID = %q, want acct1", decoded.AccountID)
	}
	if decoded.IfInState == nil || *decoded.IfInState != "s1" {
		t.Errorf("IfInState = %v, want s1", decoded.IfInState)
	}
	if decoded.Create == nil || decoded.Create["new-1"] == nil {
		t.Fatal("Create[new-1] should not be nil")
	}
	if len(decoded.Destroy) != 1 || decoded.Destroy[0] != "ev-old" {
		t.Errorf("Destroy = %v, want [ev-old]", decoded.Destroy)
	}
}

// TestEventQueryJSON tests JSON round-trip of EventQuery.
func TestEventQueryJSON(t *testing.T) {
	calID := jmap.ID("cal-1")
	asc := true
	limit := uint64(20)
	m := &EventQuery{
		AccountID: "acct1",
		Filter:    &EventFilter{InCalendar: &calID},
		Sort:      []*EventSort{{Property: "start", IsAscending: &asc}},
		Limit:     &limit,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EventQuery
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Filter == nil || decoded.Filter.InCalendar == nil || *decoded.Filter.InCalendar != "cal-1" {
		t.Errorf("Filter.InCalendar = %v, want cal-1", decoded.Filter)
	}
	if len(decoded.Sort) != 1 || decoded.Sort[0].Property != "start" {
		t.Errorf("Sort = %v", decoded.Sort)
	}
}

// TestRecurrenceOverridesJSON tests Event with recurrence overrides.
func TestRecurrenceOverridesJSON(t *testing.T) {
	event := &Event{
		ID:    "ev-recur",
		UID:   "recur-uid@example.com",
		Type:  "Event",
		Title: new("Weekly Meeting"),
		Start: new("2024-01-01T09:00:00"),
		RecurrenceRules: []*RecurrenceRule{
			{Frequency: "weekly"},
		},
		RecurrenceOverrides: map[string]*Event{
			"2024-01-08T09:00:00": {
				Title: new("Weekly Meeting (Rescheduled)"),
				Start: new("2024-01-08T10:00:00"),
			},
		},
		ExcludedRecurrenceRules: []*RecurrenceRule{
			{Frequency: "yearly", ByMonth: []string{"12"}},
		},
	}

	data, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Event
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.RecurrenceOverrides == nil {
		t.Fatal("RecurrenceOverrides should not be nil")
	}
	override := decoded.RecurrenceOverrides["2024-01-08T09:00:00"]
	if override == nil {
		t.Fatal("RecurrenceOverrides[2024-01-08T09:00:00] should not be nil")
	}
	if override.Title == nil || *override.Title != "Weekly Meeting (Rescheduled)" {
		t.Errorf("override.Title = %v", override.Title)
	}

	if len(decoded.ExcludedRecurrenceRules) != 1 {
		t.Fatalf("ExcludedRecurrenceRules len = %d, want 1", len(decoded.ExcludedRecurrenceRules))
	}
}

// TestRelationJSON tests JSON round-trip of Relation.
func TestRelationJSON(t *testing.T) {
	r := &Relation{
		Relation: map[string]bool{"parent": true, "first": true},
	}

	data, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Relation
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if !decoded.Relation["parent"] {
		t.Error("Relation[parent] should be true")
	}
	if !decoded.Relation["first"] {
		t.Error("Relation[first] should be true")
	}
}

// TestInterfaceCompliance verifies compile-time interface satisfaction.
func TestInterfaceCompliance(_ *testing.T) {
	// Capability
	var _ jmap.Capability = (*CalendarsCapability)(nil)

	// Calendar methods
	var _ jmap.Method = (*Get)(nil)
	var _ jmap.Method = (*Changes)(nil)
	var _ jmap.Method = (*Set)(nil)
	var _ jmap.MethodResponse = (*GetResponse)(nil)
	var _ jmap.MethodResponse = (*ChangesResponse)(nil)
	var _ jmap.MethodResponse = (*SetResponse)(nil)

	// Event methods
	var _ jmap.Method = (*EventGet)(nil)
	var _ jmap.Method = (*EventChanges)(nil)
	var _ jmap.Method = (*EventSet)(nil)
	var _ jmap.Method = (*EventQuery)(nil)
	var _ jmap.Method = (*EventQueryChanges)(nil)
	var _ jmap.Method = (*EventCopy)(nil)
	var _ jmap.MethodResponse = (*EventGetResponse)(nil)
	var _ jmap.MethodResponse = (*EventChangesResponse)(nil)
	var _ jmap.MethodResponse = (*EventSetResponse)(nil)
	var _ jmap.MethodResponse = (*EventQueryResponse)(nil)
	var _ jmap.MethodResponse = (*EventQueryChangesResponse)(nil)
	var _ jmap.MethodResponse = (*EventCopyResponse)(nil)

	// ParticipantIdentity methods
	var _ jmap.Method = (*ParticipantIdentityGet)(nil)
	var _ jmap.Method = (*ParticipantIdentityChanges)(nil)
	var _ jmap.Method = (*ParticipantIdentitySet)(nil)
	var _ jmap.MethodResponse = (*ParticipantIdentityGetResponse)(nil)
	var _ jmap.MethodResponse = (*ParticipantIdentityChangesResponse)(nil)
	var _ jmap.MethodResponse = (*ParticipantIdentitySetResponse)(nil)
}

// TestRegisterIdempotent ensures Register can be called multiple times safely.
func TestRegisterIdempotent(_ *testing.T) {
	Register()
	Register()
}

package sharing

import (
	"encoding/json"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

// --- Capability tests ---

func TestCapability(t *testing.T) {
	c := &Capability{}
	if c.URI() != jmap.SharingURI {
		t.Errorf("URI() = %q, want %q", c.URI(), jmap.SharingURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*Capability); !ok {
		t.Errorf("New() type = %T, want *Capability", newCap)
	}
}

func TestShareNotificationCapability(t *testing.T) {
	c := &ShareNotificationCapability{}
	if c.URI() != jmap.ShareNotificationURI {
		t.Errorf("URI() = %q, want %q", c.URI(), jmap.ShareNotificationURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*ShareNotificationCapability); !ok {
		t.Errorf("New() type = %T, want *ShareNotificationCapability", newCap)
	}
}

// --- Principal data type tests ---

func TestPrincipalJSON(t *testing.T) {
	desc := "A test user"
	email := "alice@example.com"
	tz := "America/New_York"

	p := &Principal{
		ID:          jmap.ID("p1"),
		Type:        "individual",
		Name:        "Alice",
		Description: &desc,
		Email:       &email,
		TimeZone:    &tz,
		Accounts: map[jmap.ID]*PrincipalAccountAccess{
			jmap.ID("acc1"): {
				AccountID:  jmap.ID("acc1"),
				IsPersonal: true,
				IsReadOnly: false,
			},
		},
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Principal
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.ID != "p1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "p1")
	}
	if decoded.Type != "individual" {
		t.Errorf("Type = %q, want %q", decoded.Type, "individual")
	}
	if decoded.Name != "Alice" {
		t.Errorf("Name = %q, want %q", decoded.Name, "Alice")
	}
	if decoded.Description == nil || *decoded.Description != "A test user" {
		t.Errorf("Description = %v", decoded.Description)
	}
	if decoded.Email == nil || *decoded.Email != "alice@example.com" {
		t.Errorf("Email = %v", decoded.Email)
	}
	if decoded.TimeZone == nil || *decoded.TimeZone != "America/New_York" {
		t.Errorf("TimeZone = %v", decoded.TimeZone)
	}
	if acc, ok := decoded.Accounts[jmap.ID("acc1")]; !ok {
		t.Error("acc1 not in Accounts")
	} else {
		if acc.AccountID != "acc1" {
			t.Errorf("AccountID = %q", acc.AccountID)
		}
		if !acc.IsPersonal {
			t.Error("IsPersonal should be true")
		}
		if acc.IsReadOnly {
			t.Error("IsReadOnly should be false")
		}
	}
}

func TestPrincipalJSONOmitempty(t *testing.T) {
	p := &Principal{
		ID:   jmap.ID("p2"),
		Type: "group",
		Name: "Admins",
	}

	data, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	for _, field := range []string{"description", "email", "timeZone", "capabilities", "accounts"} {
		if _, ok := raw[field]; ok {
			t.Errorf("field %q should be omitted when nil/empty", field)
		}
	}
}

func TestPrincipalFilterJSON(t *testing.T) {
	email := "bob@example.com"
	f := &PrincipalFilter{Email: &email}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalFilter
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Email == nil || *decoded.Email != "bob@example.com" {
		t.Errorf("Email = %v", decoded.Email)
	}
	if decoded.Name != nil {
		t.Errorf("Name should be nil, got %v", decoded.Name)
	}
}

func TestPrincipalSortJSON(t *testing.T) {
	asc := true
	s := &PrincipalSort{Property: "name", IsAscending: &asc}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalSort
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Property != "name" {
		t.Errorf("Property = %q", decoded.Property)
	}
	if decoded.IsAscending == nil || !*decoded.IsAscending {
		t.Error("IsAscending should be true")
	}
}

// --- Principal method tests ---

func TestPrincipalGetMethod(t *testing.T) {
	m := &PrincipalGet{}
	if m.Name() != "Principal/get" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.SharingURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestPrincipalGetResponseName(t *testing.T) {
	r := &PrincipalGetResponse{}
	if r.Name() != "Principal/get" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestPrincipalChangesMethod(t *testing.T) {
	m := &PrincipalChanges{}
	if m.Name() != "Principal/changes" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.SharingURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestPrincipalChangesResponseName(t *testing.T) {
	r := &PrincipalChangesResponse{}
	if r.Name() != "Principal/changes" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestPrincipalSetMethod(t *testing.T) {
	m := &PrincipalSet{}
	if m.Name() != "Principal/set" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.SharingURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestPrincipalSetResponseName(t *testing.T) {
	r := &PrincipalSetResponse{}
	if r.Name() != "Principal/set" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestPrincipalQueryMethod(t *testing.T) {
	m := &PrincipalQuery{}
	if m.Name() != "Principal/query" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.SharingURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestPrincipalQueryResponseName(t *testing.T) {
	r := &PrincipalQueryResponse{}
	if r.Name() != "Principal/query" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestPrincipalQueryChangesMethod(t *testing.T) {
	m := &PrincipalQueryChanges{}
	if m.Name() != "Principal/queryChanges" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.SharingURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestPrincipalQueryChangesResponseName(t *testing.T) {
	r := &PrincipalQueryChangesResponse{}
	if r.Name() != "Principal/queryChanges" {
		t.Errorf("Name() = %q", r.Name())
	}
}

// --- Principal method JSON round-trip tests ---

func TestPrincipalGetJSON(t *testing.T) {
	m := &PrincipalGet{
		AccountID:  jmap.ID("acc1"),
		IDs:        []jmap.ID{"p1", "p2"},
		Properties: []string{"name", "email"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalGet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.AccountID != "acc1" {
		t.Errorf("AccountID = %q", decoded.AccountID)
	}
	if len(decoded.IDs) != 2 {
		t.Errorf("IDs len = %d", len(decoded.IDs))
	}
	if len(decoded.Properties) != 2 {
		t.Errorf("Properties len = %d", len(decoded.Properties))
	}
}

func TestPrincipalChangesJSON(t *testing.T) {
	maxVal := uint64(50)
	m := &PrincipalChanges{
		AccountID:  jmap.ID("acc1"),
		SinceState: "state1",
		MaxChanges: &maxVal,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalChanges
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.SinceState != "state1" {
		t.Errorf("SinceState = %q", decoded.SinceState)
	}
	if decoded.MaxChanges == nil || *decoded.MaxChanges != 50 {
		t.Errorf("MaxChanges = %v", decoded.MaxChanges)
	}
}

func TestPrincipalChangesResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"hasMoreChanges": true,
		"created": ["p1"],
		"updated": ["p2"],
		"destroyed": ["p3"]
	}`

	var r PrincipalChangesResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.OldState != "s1" {
		t.Errorf("OldState = %q", r.OldState)
	}
	if r.NewState != "s2" {
		t.Errorf("NewState = %q", r.NewState)
	}
	if !r.HasMoreChanges {
		t.Error("HasMoreChanges should be true")
	}
	if len(r.Created) != 1 || r.Created[0] != "p1" {
		t.Errorf("Created = %v", r.Created)
	}
	if len(r.Updated) != 1 || r.Updated[0] != "p2" {
		t.Errorf("Updated = %v", r.Updated)
	}
	if len(r.Destroyed) != 1 || r.Destroyed[0] != "p3" {
		t.Errorf("Destroyed = %v", r.Destroyed)
	}
}

func TestPrincipalSetJSON(t *testing.T) {
	state := "state1"
	m := &PrincipalSet{
		AccountID: jmap.ID("acc1"),
		IfInState: &state,
		Destroy:   []jmap.ID{"p1"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalSet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.IfInState == nil || *decoded.IfInState != "state1" {
		t.Errorf("IfInState = %v", decoded.IfInState)
	}
	if len(decoded.Destroy) != 1 {
		t.Errorf("Destroy len = %d", len(decoded.Destroy))
	}
}

func TestPrincipalSetResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"destroyed": ["p1"],
		"notDestroyed": {
			"p2": {"type": "notFound"}
		}
	}`

	var r PrincipalSetResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.OldState != "s1" {
		t.Errorf("OldState = %q", r.OldState)
	}
	if r.NewState != "s2" {
		t.Errorf("NewState = %q", r.NewState)
	}
	if len(r.Destroyed) != 1 {
		t.Errorf("Destroyed len = %d", len(r.Destroyed))
	}
	if se, ok := r.NotDestroyed[jmap.ID("p2")]; !ok {
		t.Error("p2 not in NotDestroyed")
	} else if se.Type != "notFound" {
		t.Errorf("SetError.Type = %q", se.Type)
	}
}

func TestPrincipalQueryJSON(t *testing.T) {
	email := "alice@example.com"
	pos := int64(0)
	limit := uint64(10)
	calc := true

	m := &PrincipalQuery{
		AccountID:      jmap.ID("acc1"),
		Filter:         &PrincipalFilter{Email: &email},
		Position:       &pos,
		Limit:          &limit,
		CalculateTotal: &calc,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalQuery
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Filter == nil || decoded.Filter.Email == nil || *decoded.Filter.Email != "alice@example.com" {
		t.Error("Filter.Email mismatch")
	}
	if decoded.Limit == nil || *decoded.Limit != 10 {
		t.Errorf("Limit = %v", decoded.Limit)
	}
}

func TestPrincipalQueryResponseJSON(t *testing.T) {
	total := uint64(42)
	jsonStr := `{
		"queryState": "qs1",
		"canCalculateChanges": true,
		"position": 0,
		"ids": ["p1", "p2"],
		"total": 42
	}`

	var r PrincipalQueryResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.QueryState != "qs1" {
		t.Errorf("QueryState = %q", r.QueryState)
	}
	if !r.CanCalculateChanges {
		t.Error("CanCalculateChanges should be true")
	}
	if len(r.IDs) != 2 {
		t.Errorf("IDs len = %d", len(r.IDs))
	}
	if r.Total == nil || *r.Total != total {
		t.Errorf("Total = %v", r.Total)
	}
}

func TestPrincipalQueryChangesJSON(t *testing.T) {
	m := &PrincipalQueryChanges{
		AccountID:       jmap.ID("acc1"),
		SinceQueryState: "qs1",
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PrincipalQueryChanges
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.SinceQueryState != "qs1" {
		t.Errorf("SinceQueryState = %q", decoded.SinceQueryState)
	}
}

func TestPrincipalQueryChangesResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldQueryState": "qs1",
		"newQueryState": "qs2",
		"removed": ["p1"],
		"added": [{"id": "p3", "index": 5}],
		"total": 100
	}`

	var r PrincipalQueryChangesResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.OldQueryState != "qs1" {
		t.Errorf("OldQueryState = %q", r.OldQueryState)
	}
	if r.NewQueryState != "qs2" {
		t.Errorf("NewQueryState = %q", r.NewQueryState)
	}
	if len(r.Removed) != 1 || r.Removed[0] != "p1" {
		t.Errorf("Removed = %v", r.Removed)
	}
	if len(r.Added) != 1 || r.Added[0].ID != "p3" || r.Added[0].Index != 5 {
		t.Errorf("Added = %v", r.Added)
	}
	total := uint64(100)
	if r.Total == nil || *r.Total != total {
		t.Errorf("Total = %v", r.Total)
	}
}

// --- ShareNotification data type tests ---

func TestShareNotificationJSON(t *testing.T) {
	email := "bob@example.com"
	principalID := jmap.ID("p2")

	sn := &ShareNotification{
		ID:              jmap.ID("sn1"),
		Type:            "ShareNotification",
		Created:         "2024-01-15T10:30:00Z",
		ChangedBy:       &ShareNotificationSender{Name: "Bob", Email: &email, PrincipalID: &principalID},
		ObjectType:      "Mailbox",
		ObjectAccountID: jmap.ID("acc1"),
		ObjectID:        jmap.ID("mb1"),
		Name:            "Inbox",
		OldRights:       map[string]bool{"mayRead": true},
		NewRights:       map[string]bool{"mayRead": true, "mayWrite": true},
	}

	data, err := json.Marshal(sn)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ShareNotification
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.ID != "sn1" {
		t.Errorf("ID = %q", decoded.ID)
	}
	if decoded.Type != "ShareNotification" {
		t.Errorf("Type = %q", decoded.Type)
	}
	if decoded.Created != "2024-01-15T10:30:00Z" {
		t.Errorf("Created = %q", decoded.Created)
	}
	if decoded.ChangedBy == nil || decoded.ChangedBy.Name != "Bob" {
		t.Error("ChangedBy.Name mismatch")
	}
	if decoded.ChangedBy.Email == nil || *decoded.ChangedBy.Email != "bob@example.com" {
		t.Error("ChangedBy.Email mismatch")
	}
	if decoded.ChangedBy.PrincipalID == nil || *decoded.ChangedBy.PrincipalID != "p2" {
		t.Error("ChangedBy.PrincipalID mismatch")
	}
	if decoded.ObjectType != "Mailbox" {
		t.Errorf("ObjectType = %q", decoded.ObjectType)
	}
	if decoded.ObjectAccountID != "acc1" {
		t.Errorf("ObjectAccountID = %q", decoded.ObjectAccountID)
	}
	if decoded.ObjectID != "mb1" {
		t.Errorf("ObjectID = %q", decoded.ObjectID)
	}
	if decoded.Name != "Inbox" {
		t.Errorf("Name = %q", decoded.Name)
	}
	if !decoded.OldRights["mayRead"] {
		t.Error("OldRights[mayRead] should be true")
	}
	if !decoded.NewRights["mayWrite"] {
		t.Error("NewRights[mayWrite] should be true")
	}
}

func TestShareNotificationJSONOmitempty(t *testing.T) {
	sn := &ShareNotification{
		ID:              jmap.ID("sn1"),
		Type:            "ShareNotification",
		Created:         "2024-01-15T10:30:00Z",
		ObjectType:      "Mailbox",
		ObjectAccountID: jmap.ID("acc1"),
		ObjectID:        jmap.ID("mb1"),
		Name:            "Inbox",
	}

	data, err := json.Marshal(sn)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	for _, field := range []string{"changedBy", "oldRights", "newRights"} {
		if _, ok := raw[field]; ok {
			t.Errorf("field %q should be omitted when nil/empty", field)
		}
	}
}

func TestShareNotificationAtTypeTag(t *testing.T) {
	jsonStr := `{
		"id": "sn1",
		"@type": "ShareNotification",
		"created": "2024-01-15T10:30:00Z",
		"objectType": "Mailbox",
		"objectAccountId": "acc1",
		"objectId": "mb1",
		"name": "Inbox"
	}`

	var sn ShareNotification
	if err := json.Unmarshal([]byte(jsonStr), &sn); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if sn.Type != "ShareNotification" {
		t.Errorf("Type = %q, want %q", sn.Type, "ShareNotification")
	}

	// Verify @type is serialized correctly
	data, err := json.Marshal(sn)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	if _, ok := raw["@type"]; !ok {
		t.Error("@type field missing from marshaled JSON")
	}
}

// --- ShareNotification method tests ---

func TestShareNotificationGetMethod(t *testing.T) {
	m := &ShareNotificationGet{}
	if m.Name() != "ShareNotification/get" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ShareNotificationURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestShareNotificationGetResponseName(t *testing.T) {
	r := &ShareNotificationGetResponse{}
	if r.Name() != "ShareNotification/get" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestShareNotificationChangesMethod(t *testing.T) {
	m := &ShareNotificationChanges{}
	if m.Name() != "ShareNotification/changes" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ShareNotificationURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestShareNotificationChangesResponseName(t *testing.T) {
	r := &ShareNotificationChangesResponse{}
	if r.Name() != "ShareNotification/changes" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestShareNotificationSetMethod(t *testing.T) {
	m := &ShareNotificationSet{}
	if m.Name() != "ShareNotification/set" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ShareNotificationURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestShareNotificationSetResponseName(t *testing.T) {
	r := &ShareNotificationSetResponse{}
	if r.Name() != "ShareNotification/set" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestShareNotificationSetDestroyOnly(t *testing.T) {
	state := "state1"
	m := &ShareNotificationSet{
		AccountID: jmap.ID("acc1"),
		IfInState: &state,
		Destroy:   []jmap.ID{"sn1", "sn2"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	// Verify no create or update fields
	if _, ok := raw["create"]; ok {
		t.Error("ShareNotificationSet should not have create field")
	}
	if _, ok := raw["update"]; ok {
		t.Error("ShareNotificationSet should not have update field")
	}
	if _, ok := raw["destroy"]; !ok {
		t.Error("ShareNotificationSet should have destroy field")
	}
}

func TestShareNotificationSetResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"destroyed": ["sn1"],
		"notDestroyed": {
			"sn2": {"type": "notFound"}
		}
	}`

	var r ShareNotificationSetResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.OldState != "s1" {
		t.Errorf("OldState = %q", r.OldState)
	}
	if r.NewState != "s2" {
		t.Errorf("NewState = %q", r.NewState)
	}
	if len(r.Destroyed) != 1 || r.Destroyed[0] != "sn1" {
		t.Errorf("Destroyed = %v", r.Destroyed)
	}
	if se, ok := r.NotDestroyed[jmap.ID("sn2")]; !ok {
		t.Error("sn2 not in NotDestroyed")
	} else if se.Type != "notFound" {
		t.Errorf("SetError.Type = %q", se.Type)
	}
}

func TestShareNotificationGetJSON(t *testing.T) {
	m := &ShareNotificationGet{
		AccountID:  jmap.ID("acc1"),
		IDs:        []jmap.ID{"sn1", "sn2"},
		Properties: []string{"id", "name", "created"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ShareNotificationGet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.AccountID != "acc1" {
		t.Errorf("AccountID = %q", decoded.AccountID)
	}
	if len(decoded.IDs) != 2 {
		t.Errorf("IDs len = %d", len(decoded.IDs))
	}
	if len(decoded.Properties) != 3 {
		t.Errorf("Properties len = %d", len(decoded.Properties))
	}
}

func TestShareNotificationChangesJSON(t *testing.T) {
	maxVal := uint64(25)
	m := &ShareNotificationChanges{
		AccountID:  jmap.ID("acc1"),
		SinceState: "state1",
		MaxChanges: &maxVal,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ShareNotificationChanges
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.SinceState != "state1" {
		t.Errorf("SinceState = %q", decoded.SinceState)
	}
	if decoded.MaxChanges == nil || *decoded.MaxChanges != 25 {
		t.Errorf("MaxChanges = %v", decoded.MaxChanges)
	}
}

func TestShareNotificationChangesResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"hasMoreChanges": false,
		"created": ["sn1"],
		"updated": [],
		"destroyed": ["sn2"]
	}`

	var r ShareNotificationChangesResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.OldState != "s1" {
		t.Errorf("OldState = %q", r.OldState)
	}
	if r.NewState != "s2" {
		t.Errorf("NewState = %q", r.NewState)
	}
	if r.HasMoreChanges {
		t.Error("HasMoreChanges should be false")
	}
	if len(r.Created) != 1 || r.Created[0] != "sn1" {
		t.Errorf("Created = %v", r.Created)
	}
	if len(r.Destroyed) != 1 || r.Destroyed[0] != "sn2" {
		t.Errorf("Destroyed = %v", r.Destroyed)
	}
}

// --- Register tests ---

func TestRegister(_ *testing.T) {
	Register()

	// Verify by calling Register again (idempotent, no panic)
	Register()
}

func TestPrincipalGetResponseJSON(t *testing.T) {
	jsonStr := `{
		"state": "s1",
		"list": [
			{
				"id": "p1",
				"type": "individual",
				"name": "Alice"
			}
		],
		"notFound": ["p99"]
	}`

	var r PrincipalGetResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.State != "s1" {
		t.Errorf("State = %q", r.State)
	}
	if len(r.List) != 1 || r.List[0].Name != "Alice" {
		t.Errorf("List = %v", r.List)
	}
	if len(r.NotFound) != 1 || r.NotFound[0] != "p99" {
		t.Errorf("NotFound = %v", r.NotFound)
	}
}

func TestShareNotificationGetResponseJSON(t *testing.T) {
	jsonStr := `{
		"state": "s1",
		"list": [
			{
				"id": "sn1",
				"@type": "ShareNotification",
				"created": "2024-01-15T10:30:00Z",
				"objectType": "Mailbox",
				"objectAccountId": "acc1",
				"objectId": "mb1",
				"name": "Inbox"
			}
		],
		"notFound": []
	}`

	var r ShareNotificationGetResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.State != "s1" {
		t.Errorf("State = %q", r.State)
	}
	if len(r.List) != 1 || r.List[0].Name != "Inbox" {
		t.Errorf("List = %v", r.List)
	}
}

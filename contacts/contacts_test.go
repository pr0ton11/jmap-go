package contacts

import (
	"encoding/json"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

// --- Capability tests ---

func TestCapability(t *testing.T) {
	c := &Capability{}
	if c.URI() != jmap.ContactsURI {
		t.Errorf("URI() = %q, want %q", c.URI(), jmap.ContactsURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*Capability); !ok {
		t.Errorf("New() type = %T, want *Capability", newCap)
	}
}

// --- Register tests ---

func TestRegister(_ *testing.T) {
	Register()

	// Verify by calling Register again (idempotent, no panic)
	Register()
}

// --- AddressBook data type tests ---

func TestAddressBookJSON(t *testing.T) {
	desc := "Personal contacts"

	ab := &AddressBook{
		ID:           jmap.ID("ab1"),
		Name:         "Contacts",
		Description:  &desc,
		SortOrder:    1,
		IsDefault:    true,
		IsSubscribed: true,
		ShareWith: map[jmap.ID]*ShareRights{
			jmap.ID("user2"): {
				MayRead:   true,
				MayWrite:  false,
				MayAdmin:  false,
				MayDelete: false,
			},
		},
		MyRights: &ShareRights{
			MayRead:   true,
			MayWrite:  true,
			MayAdmin:  true,
			MayDelete: true,
		},
	}

	data, err := json.Marshal(ab)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded AddressBook
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.ID != "ab1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "ab1")
	}
	if decoded.Name != "Contacts" {
		t.Errorf("Name = %q, want %q", decoded.Name, "Contacts")
	}
	if decoded.Description == nil || *decoded.Description != "Personal contacts" {
		t.Errorf("Description = %v", decoded.Description)
	}
	if decoded.SortOrder != 1 {
		t.Errorf("SortOrder = %d, want 1", decoded.SortOrder)
	}
	if !decoded.IsDefault {
		t.Error("IsDefault should be true")
	}
	if !decoded.IsSubscribed {
		t.Error("IsSubscribed should be true")
	}
	if sr, ok := decoded.ShareWith[jmap.ID("user2")]; !ok {
		t.Error("user2 not in ShareWith")
	} else {
		if !sr.MayRead {
			t.Error("MayRead should be true")
		}
		if sr.MayWrite {
			t.Error("MayWrite should be false")
		}
	}
	if decoded.MyRights == nil {
		t.Fatal("MyRights should not be nil")
	}
	if !decoded.MyRights.MayAdmin {
		t.Error("MyRights.MayAdmin should be true")
	}
}

func TestAddressBookJSONOmitempty(t *testing.T) {
	ab := &AddressBook{
		Name: "Contacts",
	}

	data, err := json.Marshal(ab)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	for _, field := range []string{"id", "description", "sortOrder", "isDefault", "isSubscribed", "shareWith", "myRights"} {
		if _, ok := raw[field]; ok {
			t.Errorf("field %q should be omitted when zero/nil", field)
		}
	}
}

func TestShareRightsJSON(t *testing.T) {
	sr := &ShareRights{
		MayRead:   true,
		MayWrite:  false,
		MayAdmin:  true,
		MayDelete: false,
	}

	data, err := json.Marshal(sr)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ShareRights
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if !decoded.MayRead {
		t.Error("MayRead should be true")
	}
	if decoded.MayWrite {
		t.Error("MayWrite should be false")
	}
	if !decoded.MayAdmin {
		t.Error("MayAdmin should be true")
	}
	if decoded.MayDelete {
		t.Error("MayDelete should be false")
	}
}

// --- AddressBook method tests ---

func TestAddressBookGetMethod(t *testing.T) {
	m := &AddressBookGet{}
	if m.Name() != "AddressBook/get" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestAddressBookGetResponseName(t *testing.T) {
	r := &AddressBookGetResponse{}
	if r.Name() != "AddressBook/get" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestAddressBookChangesMethod(t *testing.T) {
	m := &AddressBookChanges{}
	if m.Name() != "AddressBook/changes" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestAddressBookChangesResponseName(t *testing.T) {
	r := &AddressBookChangesResponse{}
	if r.Name() != "AddressBook/changes" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestAddressBookSetMethod(t *testing.T) {
	m := &AddressBookSet{}
	if m.Name() != "AddressBook/set" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestAddressBookSetResponseName(t *testing.T) {
	r := &AddressBookSetResponse{}
	if r.Name() != "AddressBook/set" {
		t.Errorf("Name() = %q", r.Name())
	}
}

// --- AddressBook method JSON round-trip tests ---

func TestAddressBookGetJSON(t *testing.T) {
	m := &AddressBookGet{
		AccountID:  jmap.ID("acc1"),
		IDs:        []jmap.ID{"ab1", "ab2"},
		Properties: []string{"name", "description"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded AddressBookGet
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

func TestAddressBookGetResponseJSON(t *testing.T) {
	jsonStr := `{
		"state": "s1",
		"list": [
			{
				"id": "ab1",
				"name": "Personal",
				"isDefault": true
			}
		],
		"notFound": ["ab99"]
	}`

	var r AddressBookGetResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.State != "s1" {
		t.Errorf("State = %q", r.State)
	}
	if len(r.List) != 1 || r.List[0].Name != "Personal" {
		t.Errorf("List = %v", r.List)
	}
	if len(r.NotFound) != 1 || r.NotFound[0] != "ab99" {
		t.Errorf("NotFound = %v", r.NotFound)
	}
}

func TestAddressBookChangesJSON(t *testing.T) {
	maxVal := uint64(50)
	m := &AddressBookChanges{
		AccountID:  jmap.ID("acc1"),
		SinceState: "state1",
		MaxChanges: &maxVal,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded AddressBookChanges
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

func TestAddressBookChangesResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"hasMoreChanges": true,
		"created": ["ab1"],
		"updated": ["ab2"],
		"destroyed": ["ab3"]
	}`

	var r AddressBookChangesResponse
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
	if len(r.Created) != 1 || r.Created[0] != "ab1" {
		t.Errorf("Created = %v", r.Created)
	}
	if len(r.Updated) != 1 || r.Updated[0] != "ab2" {
		t.Errorf("Updated = %v", r.Updated)
	}
	if len(r.Destroyed) != 1 || r.Destroyed[0] != "ab3" {
		t.Errorf("Destroyed = %v", r.Destroyed)
	}
}

func TestAddressBookSetJSON(t *testing.T) {
	state := "state1"
	m := &AddressBookSet{
		AccountID: jmap.ID("acc1"),
		IfInState: &state,
		Destroy:   []jmap.ID{"ab1"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded AddressBookSet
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

func TestAddressBookSetResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"destroyed": ["ab1"],
		"notDestroyed": {
			"ab2": {"type": "notFound"}
		}
	}`

	var r AddressBookSetResponse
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
	if se, ok := r.NotDestroyed[jmap.ID("ab2")]; !ok {
		t.Error("ab2 not in NotDestroyed")
	} else if se.Type != "notFound" {
		t.Errorf("SetError.Type = %q", se.Type)
	}
}

// --- JSContact sub-type tests ---

func TestNameComponentJSON(t *testing.T) {
	phonetic := "jon"
	nc := &NameComponent{Type: "given", Value: "John", Phonetic: &phonetic}

	data, err := json.Marshal(nc)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded NameComponent
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Type != "given" {
		t.Errorf("Type = %q", decoded.Type)
	}
	if decoded.Value != "John" {
		t.Errorf("Value = %q", decoded.Value)
	}
	if decoded.Phonetic == nil || *decoded.Phonetic != "jon" {
		t.Errorf("Phonetic = %v", decoded.Phonetic)
	}
}

func TestNickNameJSON(t *testing.T) {
	nn := &NickName{
		Name:     "Johnny",
		Contexts: map[string]bool{"private": true},
	}

	data, err := json.Marshal(nn)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded NickName
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Name != "Johnny" {
		t.Errorf("Name = %q", decoded.Name)
	}
	if !decoded.Contexts["private"] {
		t.Error("Contexts[private] should be true")
	}
}

func TestOrganizationJSON(t *testing.T) {
	sortAs := "Engineering"
	org := &Organization{
		Name: "Acme Inc.",
		Units: []*OrgUnit{
			{Name: "Engineering", SortAs: &sortAs},
		},
	}

	data, err := json.Marshal(org)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Organization
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Name != "Acme Inc." {
		t.Errorf("Name = %q", decoded.Name)
	}
	if len(decoded.Units) != 1 || decoded.Units[0].Name != "Engineering" {
		t.Errorf("Units = %v", decoded.Units)
	}
	if decoded.Units[0].SortAs == nil || *decoded.Units[0].SortAs != "Engineering" {
		t.Errorf("Units[0].SortAs = %v", decoded.Units[0].SortAs)
	}
}

func TestTitleJSON(t *testing.T) {
	orgID := "org1"
	ti := &Title{Type: "title", Name: "CEO", OrganizationID: &orgID}

	data, err := json.Marshal(ti)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Title
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Type != "title" {
		t.Errorf("Type = %q", decoded.Type)
	}
	if decoded.Name != "CEO" {
		t.Errorf("Name = %q", decoded.Name)
	}
	if decoded.OrganizationID == nil || *decoded.OrganizationID != "org1" {
		t.Errorf("OrganizationID = %v", decoded.OrganizationID)
	}
}

func TestEmailAddressJSON(t *testing.T) {
	pref := uint32(1)
	label := "Personal"
	ea := &EmailAddress{
		Address:  "john@example.com",
		Contexts: map[string]bool{"private": true},
		Pref:     &pref,
		Label:    &label,
	}

	data, err := json.Marshal(ea)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded EmailAddress
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Address != "john@example.com" {
		t.Errorf("Address = %q", decoded.Address)
	}
	if !decoded.Contexts["private"] {
		t.Error("Contexts[private] should be true")
	}
	if decoded.Pref == nil || *decoded.Pref != 1 {
		t.Errorf("Pref = %v", decoded.Pref)
	}
	if decoded.Label == nil || *decoded.Label != "Personal" {
		t.Errorf("Label = %v", decoded.Label)
	}
}

func TestPhoneJSON(t *testing.T) {
	pref := uint32(1)
	label := "Mobile"
	ph := &Phone{
		Number:   "+1234567890",
		Features: map[string]bool{"voice": true, "text": true},
		Contexts: map[string]bool{"work": true},
		Pref:     &pref,
		Label:    &label,
	}

	data, err := json.Marshal(ph)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Phone
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Number != "+1234567890" {
		t.Errorf("Number = %q", decoded.Number)
	}
	if !decoded.Features["voice"] {
		t.Error("Features[voice] should be true")
	}
	if !decoded.Features["text"] {
		t.Error("Features[text] should be true")
	}
	if !decoded.Contexts["work"] {
		t.Error("Contexts[work] should be true")
	}
	if decoded.Pref == nil || *decoded.Pref != 1 {
		t.Errorf("Pref = %v", decoded.Pref)
	}
	if decoded.Label == nil || *decoded.Label != "Mobile" {
		t.Errorf("Label = %v", decoded.Label)
	}
}

func TestOnlineServiceJSON(t *testing.T) {
	pref := uint32(2)
	label := "Twitter"
	os := &OnlineService{
		URI:      "https://twitter.com/johndoe",
		Type:     "twitter",
		Label:    &label,
		Pref:     &pref,
		Contexts: map[string]bool{"private": true},
	}

	data, err := json.Marshal(os)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded OnlineService
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.URI != "https://twitter.com/johndoe" {
		t.Errorf("URI = %q", decoded.URI)
	}
	if decoded.Type != "twitter" {
		t.Errorf("Type = %q", decoded.Type)
	}
	if decoded.Label == nil || *decoded.Label != "Twitter" {
		t.Errorf("Label = %v", decoded.Label)
	}
	if decoded.Pref == nil || *decoded.Pref != 2 {
		t.Errorf("Pref = %v", decoded.Pref)
	}
}

func TestLanguagePrefJSON(t *testing.T) {
	pref := uint32(1)
	lp := &LanguagePref{
		Language: "en",
		Contexts: map[string]bool{"work": true},
		Pref:     &pref,
	}

	data, err := json.Marshal(lp)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded LanguagePref
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Language != "en" {
		t.Errorf("Language = %q", decoded.Language)
	}
	if !decoded.Contexts["work"] {
		t.Error("Contexts[work] should be true")
	}
	if decoded.Pref == nil || *decoded.Pref != 1 {
		t.Errorf("Pref = %v", decoded.Pref)
	}
}

func TestAddressJSON(t *testing.T) {
	cc := "US"
	coords := "geo:37.77,-122.42"
	tz := "America/Los_Angeles"
	pref := uint32(1)
	sep := "\n"
	full := "123 Main St, San Francisco, CA 94102, US"

	addr := &Address{
		Components: []*AddressComponent{
			{Type: "street", Value: "123 Main St"},
			{Type: "locality", Value: "San Francisco"},
			{Type: "region", Value: "CA"},
			{Type: "postcode", Value: "94102"},
			{Type: "country", Value: "US"},
		},
		CountryCode:      &cc,
		Coordinates:      &coords,
		TimeZone:         &tz,
		Contexts:         map[string]bool{"work": true},
		Pref:             &pref,
		IsOrdered:        true,
		DefaultSeparator: &sep,
		FullAddress:      &full,
	}

	data, err := json.Marshal(addr)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Address
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if len(decoded.Components) != 5 {
		t.Errorf("Components len = %d", len(decoded.Components))
	}
	if decoded.Components[0].Type != "street" {
		t.Errorf("Components[0].Type = %q", decoded.Components[0].Type)
	}
	if decoded.Components[0].Value != "123 Main St" {
		t.Errorf("Components[0].Value = %q", decoded.Components[0].Value)
	}
	if decoded.CountryCode == nil || *decoded.CountryCode != "US" {
		t.Errorf("CountryCode = %v", decoded.CountryCode)
	}
	if decoded.Coordinates == nil || *decoded.Coordinates != "geo:37.77,-122.42" {
		t.Errorf("Coordinates = %v", decoded.Coordinates)
	}
	if !decoded.IsOrdered {
		t.Error("IsOrdered should be true")
	}
	if decoded.FullAddress == nil || *decoded.FullAddress != full {
		t.Errorf("FullAddress = %v", decoded.FullAddress)
	}
}

func TestCryptoKeyJSON(t *testing.T) {
	uri := "https://keys.example.com/key1.pub"
	pref := uint32(1)
	ck := &CryptoKey{
		URI:      &uri,
		Contexts: map[string]bool{"work": true},
		Pref:     &pref,
	}

	data, err := json.Marshal(ck)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded CryptoKey
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.URI == nil || *decoded.URI != "https://keys.example.com/key1.pub" {
		t.Errorf("URI = %v", decoded.URI)
	}
	if !decoded.Contexts["work"] {
		t.Error("Contexts[work] should be true")
	}
	if decoded.Pref == nil || *decoded.Pref != 1 {
		t.Errorf("Pref = %v", decoded.Pref)
	}
}

func TestAnniversaryJSON(t *testing.T) {
	place := "New York"
	ann := &Anniversary{
		Type:  "birth",
		Date:  "1990-06-15",
		Place: &place,
	}

	data, err := json.Marshal(ann)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Anniversary
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Type != "birth" {
		t.Errorf("Type = %q", decoded.Type)
	}
	if decoded.Date != "1990-06-15" {
		t.Errorf("Date = %q", decoded.Date)
	}
	if decoded.Place == nil || *decoded.Place != "New York" {
		t.Errorf("Place = %v", decoded.Place)
	}
}

func TestPersonalInfoJSON(t *testing.T) {
	level := "high"
	pi := &PersonalInfo{
		Type:  "expertise",
		Value: "Go programming",
		Level: &level,
	}

	data, err := json.Marshal(pi)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded PersonalInfo
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Type != "expertise" {
		t.Errorf("Type = %q", decoded.Type)
	}
	if decoded.Value != "Go programming" {
		t.Errorf("Value = %q", decoded.Value)
	}
	if decoded.Level == nil || *decoded.Level != "high" {
		t.Errorf("Level = %v", decoded.Level)
	}
}

func TestNoteJSON(t *testing.T) {
	created := "2024-01-15T10:30:00Z"
	name := "Alice"
	uri := "mailto:alice@example.com"
	n := &Note{
		Note:    "Important contact",
		Created: &created,
		Author:  &Author{Name: &name, URI: &uri},
	}

	data, err := json.Marshal(n)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded Note
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Note != "Important contact" {
		t.Errorf("Note = %q", decoded.Note)
	}
	if decoded.Created == nil || *decoded.Created != "2024-01-15T10:30:00Z" {
		t.Errorf("Created = %v", decoded.Created)
	}
	if decoded.Author == nil {
		t.Fatal("Author should not be nil")
	}
	if decoded.Author.Name == nil || *decoded.Author.Name != "Alice" {
		t.Errorf("Author.Name = %v", decoded.Author.Name)
	}
	if decoded.Author.URI == nil || *decoded.Author.URI != "mailto:alice@example.com" {
		t.Errorf("Author.URI = %v", decoded.Author.URI)
	}
}

// --- ContactCard data type tests ---

func TestContactCardJSON(t *testing.T) {
	kind := "individual"
	updated := "2024-06-15T12:00:00Z"
	created := "2024-01-01T00:00:00Z"
	lang := "en"
	fullName := "John Doe"

	card := &ContactCard{
		ID:             jmap.ID("cc1"),
		AddressBookIDs: map[jmap.ID]bool{jmap.ID("ab1"): true},
		UID:            "urn:uuid:12345",
		Kind:           &kind,
		Updated:        &updated,
		Created:        &created,
		Language:       &lang,
		FullName:       &fullName,
		Name: []*NameComponent{
			{Type: "given", Value: "John"},
			{Type: "surname", Value: "Doe"},
		},
		Emails: map[string]*EmailAddress{
			"e1": {Address: "john@example.com"},
		},
		Phones: map[string]*Phone{
			"p1": {Number: "+1234567890"},
		},
		Keywords: map[string]bool{"vip": true},
	}

	data, err := json.Marshal(card)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCard
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.ID != "cc1" {
		t.Errorf("ID = %q", decoded.ID)
	}
	if !decoded.AddressBookIDs[jmap.ID("ab1")] {
		t.Error("AddressBookIDs[ab1] should be true")
	}
	if decoded.UID != "urn:uuid:12345" {
		t.Errorf("UID = %q", decoded.UID)
	}
	if decoded.Kind == nil || *decoded.Kind != "individual" {
		t.Errorf("Kind = %v", decoded.Kind)
	}
	if decoded.FullName == nil || *decoded.FullName != "John Doe" {
		t.Errorf("FullName = %v", decoded.FullName)
	}
	if len(decoded.Name) != 2 {
		t.Errorf("Name len = %d", len(decoded.Name))
	}
	if e, ok := decoded.Emails["e1"]; !ok || e.Address != "john@example.com" {
		t.Error("Emails[e1] mismatch")
	}
	if p, ok := decoded.Phones["p1"]; !ok || p.Number != "+1234567890" {
		t.Error("Phones[p1] mismatch")
	}
	if !decoded.Keywords["vip"] {
		t.Error("Keywords[vip] should be true")
	}
}

func TestContactCardJSONOmitempty(t *testing.T) {
	card := &ContactCard{}

	data, err := json.Marshal(card)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	for _, field := range []string{
		"id", "addressBookIds", "uid", "kind", "updated", "created",
		"language", "members", "name", "fullName", "nickNames",
		"organizations", "titles", "emails", "phones", "onlineServices",
		"preferredLanguages", "addresses", "cryptoKeys", "anniversaries",
		"personalInfo", "notes", "keywords",
	} {
		if _, ok := raw[field]; ok {
			t.Errorf("field %q should be omitted when zero/nil", field)
		}
	}
}

func TestContactCardFullJSON(t *testing.T) {
	jsonStr := `{
		"id": "cc1",
		"addressBookIds": {"ab1": true},
		"uid": "urn:uuid:12345",
		"kind": "individual",
		"updated": "2024-06-15T12:00:00Z",
		"created": "2024-01-01T00:00:00Z",
		"language": "en",
		"members": {"urn:uuid:99999": true},
		"name": [{"type": "given", "value": "Jane"}],
		"fullName": "Jane Smith",
		"nickNames": {"n1": {"name": "JJ"}},
		"organizations": {"o1": {"name": "Corp", "units": [{"name": "IT"}]}},
		"titles": {"t1": {"type": "title", "name": "Manager"}},
		"emails": {"e1": {"address": "jane@example.com", "contexts": {"work": true}}},
		"phones": {"p1": {"number": "+9876543210", "features": {"voice": true}}},
		"onlineServices": {"os1": {"uri": "https://example.com", "type": "website"}},
		"preferredLanguages": {"l1": {"language": "de"}},
		"addresses": {"a1": {"components": [{"type": "locality", "value": "Berlin"}], "countryCode": "DE"}},
		"cryptoKeys": {"k1": {"uri": "https://keys.example.com/key.pub"}},
		"anniversaries": {"ann1": {"type": "birth", "date": "1985-03-20"}},
		"personalInfo": {"pi1": {"type": "hobby", "value": "Photography"}},
		"notes": {"note1": {"note": "Met at conference"}},
		"keywords": {"colleague": true}
	}`

	var card ContactCard
	if err := json.Unmarshal([]byte(jsonStr), &card); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if card.ID != "cc1" {
		t.Errorf("ID = %q", card.ID)
	}
	if !card.Members["urn:uuid:99999"] {
		t.Error("Members should contain urn:uuid:99999")
	}
	if len(card.Name) != 1 || card.Name[0].Value != "Jane" {
		t.Error("Name mismatch")
	}
	if nn, ok := card.NickNames["n1"]; !ok || nn.Name != "JJ" {
		t.Error("NickNames[n1] mismatch")
	}
	if org, ok := card.Organizations["o1"]; !ok || org.Name != "Corp" {
		t.Error("Organizations[o1] mismatch")
	}
	if org := card.Organizations["o1"]; len(org.Units) != 1 || org.Units[0].Name != "IT" {
		t.Error("Organizations[o1].Units mismatch")
	}
	if ti, ok := card.Titles["t1"]; !ok || ti.Name != "Manager" {
		t.Error("Titles[t1] mismatch")
	}
	if e, ok := card.Emails["e1"]; !ok || e.Address != "jane@example.com" {
		t.Error("Emails[e1] mismatch")
	}
	if e := card.Emails["e1"]; !e.Contexts["work"] {
		t.Error("Emails[e1].Contexts[work] should be true")
	}
	if p, ok := card.Phones["p1"]; !ok || p.Number != "+9876543210" {
		t.Error("Phones[p1] mismatch")
	}
	if p := card.Phones["p1"]; !p.Features["voice"] {
		t.Error("Phones[p1].Features[voice] should be true")
	}
	if os, ok := card.OnlineServices["os1"]; !ok || os.URI != "https://example.com" {
		t.Error("OnlineServices[os1] mismatch")
	}
	if lp, ok := card.PreferredLanguages["l1"]; !ok || lp.Language != "de" {
		t.Error("PreferredLanguages[l1] mismatch")
	}
	if a, ok := card.Addresses["a1"]; !ok || *a.CountryCode != "DE" {
		t.Error("Addresses[a1] mismatch")
	}
	if a := card.Addresses["a1"]; len(a.Components) != 1 || a.Components[0].Value != "Berlin" {
		t.Error("Addresses[a1].Components mismatch")
	}
	if ck, ok := card.CryptoKeys["k1"]; !ok || *ck.URI != "https://keys.example.com/key.pub" {
		t.Error("CryptoKeys[k1] mismatch")
	}
	if ann, ok := card.Anniversaries["ann1"]; !ok || ann.Date != "1985-03-20" {
		t.Error("Anniversaries[ann1] mismatch")
	}
	if pi, ok := card.PersonalInfo["pi1"]; !ok || pi.Value != "Photography" {
		t.Error("PersonalInfo[pi1] mismatch")
	}
	if n, ok := card.Notes["note1"]; !ok || n.Note != "Met at conference" {
		t.Error("Notes[note1] mismatch")
	}
	if !card.Keywords["colleague"] {
		t.Error("Keywords[colleague] should be true")
	}
}

// --- ContactCard method tests ---

func TestContactCardGetMethod(t *testing.T) {
	m := &ContactCardGet{}
	if m.Name() != "ContactCard/get" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestContactCardGetResponseName(t *testing.T) {
	r := &ContactCardGetResponse{}
	if r.Name() != "ContactCard/get" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestContactCardChangesMethod(t *testing.T) {
	m := &ContactCardChanges{}
	if m.Name() != "ContactCard/changes" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestContactCardChangesResponseName(t *testing.T) {
	r := &ContactCardChangesResponse{}
	if r.Name() != "ContactCard/changes" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestContactCardSetMethod(t *testing.T) {
	m := &ContactCardSet{}
	if m.Name() != "ContactCard/set" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestContactCardSetResponseName(t *testing.T) {
	r := &ContactCardSetResponse{}
	if r.Name() != "ContactCard/set" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestContactCardQueryMethod(t *testing.T) {
	m := &ContactCardQuery{}
	if m.Name() != "ContactCard/query" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestContactCardQueryResponseName(t *testing.T) {
	r := &ContactCardQueryResponse{}
	if r.Name() != "ContactCard/query" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestContactCardQueryChangesMethod(t *testing.T) {
	m := &ContactCardQueryChanges{}
	if m.Name() != "ContactCard/queryChanges" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestContactCardQueryChangesResponseName(t *testing.T) {
	r := &ContactCardQueryChangesResponse{}
	if r.Name() != "ContactCard/queryChanges" {
		t.Errorf("Name() = %q", r.Name())
	}
}

func TestContactCardCopyMethod(t *testing.T) {
	m := &ContactCardCopy{}
	if m.Name() != "ContactCard/copy" {
		t.Errorf("Name() = %q", m.Name())
	}
	if len(m.Requires()) != 1 || m.Requires()[0] != jmap.ContactsURI {
		t.Errorf("Requires() = %v", m.Requires())
	}
}

func TestContactCardCopyResponseName(t *testing.T) {
	r := &ContactCardCopyResponse{}
	if r.Name() != "ContactCard/copy" {
		t.Errorf("Name() = %q", r.Name())
	}
}

// --- ContactCard method JSON round-trip tests ---

func TestContactCardGetJSON(t *testing.T) {
	m := &ContactCardGet{
		AccountID:  jmap.ID("acc1"),
		IDs:        []jmap.ID{"cc1", "cc2"},
		Properties: []string{"fullName", "emails"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardGet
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

func TestContactCardGetResponseJSON(t *testing.T) {
	jsonStr := `{
		"state": "s1",
		"list": [
			{
				"id": "cc1",
				"uid": "urn:uuid:12345",
				"fullName": "John Doe"
			}
		],
		"notFound": ["cc99"]
	}`

	var r ContactCardGetResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.State != "s1" {
		t.Errorf("State = %q", r.State)
	}
	if len(r.List) != 1 || *r.List[0].FullName != "John Doe" {
		t.Error("List mismatch")
	}
	if len(r.NotFound) != 1 || r.NotFound[0] != "cc99" {
		t.Errorf("NotFound = %v", r.NotFound)
	}
}

func TestContactCardChangesJSON(t *testing.T) {
	maxVal := uint64(100)
	m := &ContactCardChanges{
		AccountID:  jmap.ID("acc1"),
		SinceState: "state1",
		MaxChanges: &maxVal,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardChanges
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.SinceState != "state1" {
		t.Errorf("SinceState = %q", decoded.SinceState)
	}
	if decoded.MaxChanges == nil || *decoded.MaxChanges != 100 {
		t.Errorf("MaxChanges = %v", decoded.MaxChanges)
	}
}

func TestContactCardChangesResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"hasMoreChanges": false,
		"created": ["cc1"],
		"updated": ["cc2"],
		"destroyed": ["cc3"]
	}`

	var r ContactCardChangesResponse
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
	if len(r.Created) != 1 || r.Created[0] != "cc1" {
		t.Errorf("Created = %v", r.Created)
	}
	if len(r.Updated) != 1 || r.Updated[0] != "cc2" {
		t.Errorf("Updated = %v", r.Updated)
	}
	if len(r.Destroyed) != 1 || r.Destroyed[0] != "cc3" {
		t.Errorf("Destroyed = %v", r.Destroyed)
	}
}

func TestContactCardSetJSON(t *testing.T) {
	state := "state1"
	m := &ContactCardSet{
		AccountID: jmap.ID("acc1"),
		IfInState: &state,
		Destroy:   []jmap.ID{"cc1"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardSet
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

func TestContactCardSetResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldState": "s1",
		"newState": "s2",
		"destroyed": ["cc1"],
		"notDestroyed": {
			"cc2": {"type": "notFound"}
		}
	}`

	var r ContactCardSetResponse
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
	if se, ok := r.NotDestroyed[jmap.ID("cc2")]; !ok {
		t.Error("cc2 not in NotDestroyed")
	} else if se.Type != "notFound" {
		t.Errorf("SetError.Type = %q", se.Type)
	}
}

func TestContactCardQueryJSON(t *testing.T) {
	abID := jmap.ID("ab1")
	email := "john@example.com"
	pos := int64(0)
	limit := uint64(10)
	calc := true

	m := &ContactCardQuery{
		AccountID: jmap.ID("acc1"),
		Filter: &ContactCardFilter{
			InAddressBook: &abID,
			Email:         &email,
		},
		Position:       &pos,
		Limit:          &limit,
		CalculateTotal: &calc,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardQuery
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Filter == nil {
		t.Fatal("Filter should not be nil")
	}
	if decoded.Filter.InAddressBook == nil || *decoded.Filter.InAddressBook != "ab1" {
		t.Error("Filter.InAddressBook mismatch")
	}
	if decoded.Filter.Email == nil || *decoded.Filter.Email != "john@example.com" {
		t.Error("Filter.Email mismatch")
	}
	if decoded.Limit == nil || *decoded.Limit != 10 {
		t.Errorf("Limit = %v", decoded.Limit)
	}
}

func TestContactCardQueryResponseJSON(t *testing.T) {
	jsonStr := `{
		"queryState": "qs1",
		"canCalculateChanges": true,
		"position": 0,
		"ids": ["cc1", "cc2"],
		"total": 42
	}`

	var r ContactCardQueryResponse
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
	total := uint64(42)
	if r.Total == nil || *r.Total != total {
		t.Errorf("Total = %v", r.Total)
	}
}

func TestContactCardQueryChangesJSON(t *testing.T) {
	m := &ContactCardQueryChanges{
		AccountID:       jmap.ID("acc1"),
		SinceQueryState: "qs1",
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardQueryChanges
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.SinceQueryState != "qs1" {
		t.Errorf("SinceQueryState = %q", decoded.SinceQueryState)
	}
}

func TestContactCardQueryChangesResponseJSON(t *testing.T) {
	jsonStr := `{
		"oldQueryState": "qs1",
		"newQueryState": "qs2",
		"removed": ["cc1"],
		"added": [{"id": "cc3", "index": 5}],
		"total": 100
	}`

	var r ContactCardQueryChangesResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.OldQueryState != "qs1" {
		t.Errorf("OldQueryState = %q", r.OldQueryState)
	}
	if r.NewQueryState != "qs2" {
		t.Errorf("NewQueryState = %q", r.NewQueryState)
	}
	if len(r.Removed) != 1 || r.Removed[0] != "cc1" {
		t.Errorf("Removed = %v", r.Removed)
	}
	if len(r.Added) != 1 || r.Added[0].ID != "cc3" || r.Added[0].Index != 5 {
		t.Errorf("Added = %v", r.Added)
	}
	total := uint64(100)
	if r.Total == nil || *r.Total != total {
		t.Errorf("Total = %v", r.Total)
	}
}

func TestContactCardCopyJSON(t *testing.T) {
	fromState := "fs1"
	toState := "ts1"
	destroy := true
	destroyState := "ds1"

	m := &ContactCardCopy{
		FromAccountID:            jmap.ID("acc1"),
		IfFromInState:            &fromState,
		AccountID:                jmap.ID("acc2"),
		IfInState:                &toState,
		Create:                   map[jmap.ID]*ContactCard{jmap.ID("cc1"): {UID: "urn:uuid:12345"}},
		OnSuccessDestroyOriginal: &destroy,
		DestroyFromIfInState:     &destroyState,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardCopy
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.FromAccountID != "acc1" {
		t.Errorf("FromAccountID = %q", decoded.FromAccountID)
	}
	if decoded.AccountID != "acc2" {
		t.Errorf("AccountID = %q", decoded.AccountID)
	}
	if decoded.IfFromInState == nil || *decoded.IfFromInState != "fs1" {
		t.Errorf("IfFromInState = %v", decoded.IfFromInState)
	}
	if decoded.IfInState == nil || *decoded.IfInState != "ts1" {
		t.Errorf("IfInState = %v", decoded.IfInState)
	}
	if decoded.OnSuccessDestroyOriginal == nil || !*decoded.OnSuccessDestroyOriginal {
		t.Error("OnSuccessDestroyOriginal should be true")
	}
	if decoded.DestroyFromIfInState == nil || *decoded.DestroyFromIfInState != "ds1" {
		t.Errorf("DestroyFromIfInState = %v", decoded.DestroyFromIfInState)
	}
	if cc, ok := decoded.Create[jmap.ID("cc1")]; !ok || cc.UID != "urn:uuid:12345" {
		t.Error("Create[cc1] mismatch")
	}
}

func TestContactCardCopyResponseJSON(t *testing.T) {
	jsonStr := `{
		"fromAccountId": "acc1",
		"accountId": "acc2",
		"oldState": "s1",
		"newState": "s2",
		"created": {
			"cc1": {
				"id": "cc-new-1",
				"uid": "urn:uuid:12345"
			}
		},
		"notCreated": {
			"cc2": {"type": "notFound"}
		}
	}`

	var r ContactCardCopyResponse
	if err := json.Unmarshal([]byte(jsonStr), &r); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if r.FromAccountID != "acc1" {
		t.Errorf("FromAccountID = %q", r.FromAccountID)
	}
	if r.AccountID != "acc2" {
		t.Errorf("AccountID = %q", r.AccountID)
	}
	if r.OldState != "s1" {
		t.Errorf("OldState = %q", r.OldState)
	}
	if r.NewState != "s2" {
		t.Errorf("NewState = %q", r.NewState)
	}
	if cc, ok := r.Created[jmap.ID("cc1")]; !ok || cc.ID != "cc-new-1" {
		t.Error("Created[cc1] mismatch")
	}
	if se, ok := r.NotCreated[jmap.ID("cc2")]; !ok || se.Type != "notFound" {
		t.Error("NotCreated[cc2] mismatch")
	}
}

// --- ContactCardFilter and Sort tests ---

func TestContactCardFilterJSON(t *testing.T) {
	abID := jmap.ID("ab1")
	uid := "urn:uuid:12345"
	member := "urn:uuid:99999"
	kind := "individual"
	email := "test@example.com"
	phone := "+1234567890"
	name := "John"
	text := "engineer"

	f := &ContactCardFilter{
		InAddressBook: &abID,
		UID:           &uid,
		HasMember:     &member,
		Kind:          &kind,
		Email:         &email,
		Phone:         &phone,
		Name:          &name,
		Text:          &text,
	}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardFilter
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.InAddressBook == nil || *decoded.InAddressBook != "ab1" {
		t.Errorf("InAddressBook = %v", decoded.InAddressBook)
	}
	if decoded.UID == nil || *decoded.UID != "urn:uuid:12345" {
		t.Errorf("UID = %v", decoded.UID)
	}
	if decoded.HasMember == nil || *decoded.HasMember != "urn:uuid:99999" {
		t.Errorf("HasMember = %v", decoded.HasMember)
	}
	if decoded.Kind == nil || *decoded.Kind != "individual" {
		t.Errorf("Kind = %v", decoded.Kind)
	}
	if decoded.Email == nil || *decoded.Email != "test@example.com" {
		t.Errorf("Email = %v", decoded.Email)
	}
	if decoded.Phone == nil || *decoded.Phone != "+1234567890" {
		t.Errorf("Phone = %v", decoded.Phone)
	}
	if decoded.Name == nil || *decoded.Name != "John" {
		t.Errorf("Name = %v", decoded.Name)
	}
	if decoded.Text == nil || *decoded.Text != "engineer" {
		t.Errorf("Text = %v", decoded.Text)
	}
}

func TestContactCardFilterOmitempty(t *testing.T) {
	f := &ContactCardFilter{}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw error: %v", err)
	}

	for _, field := range []string{"inAddressBook", "uid", "hasMember", "kind", "email", "phone", "name", "text"} {
		if _, ok := raw[field]; ok {
			t.Errorf("field %q should be omitted when nil", field)
		}
	}
}

func TestContactCardSortJSON(t *testing.T) {
	asc := true
	s := &ContactCardSort{Property: "fullName", IsAscending: &asc}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var decoded ContactCardSort
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}

	if decoded.Property != "fullName" {
		t.Errorf("Property = %q", decoded.Property)
	}
	if decoded.IsAscending == nil || !*decoded.IsAscending {
		t.Error("IsAscending should be true")
	}
}

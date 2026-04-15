package sieve

import (
	"encoding/json"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

func init() {
	Register()
}

// TestCapability verifies the capability URI and New factory.
func TestCapability(t *testing.T) {
	c := &Capability{}

	if got := c.URI(); got != jmap.SieveURI {
		t.Errorf("Capability.URI() = %q, want %q", got, jmap.SieveURI)
	}

	newCap := c.New()
	if _, ok := newCap.(*Capability); !ok {
		t.Errorf("Capability.New() returned %T, want *Capability", newCap)
	}
}

// TestCapabilityJSON tests JSON round-trip for Capability.
func TestCapabilityJSON(t *testing.T) {
	c := &Capability{
		Implementation:      "Example Sieve v1.0",
		MaxSizeScript:       65536,
		MaxNumberScripts:    100,
		MaxNumberRedirects:  5,
		SieveExtensions:     []string{"fileinto", "reject", "vacation"},
		NotificationMethods: []string{"mailto:"},
		ExternalLists:       []string{"ldap:"},
	}

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal Capability: %v", err)
	}

	var decoded Capability
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal Capability: %v", err)
	}

	if decoded.Implementation != c.Implementation {
		t.Errorf("Implementation = %q, want %q", decoded.Implementation, c.Implementation)
	}
	if decoded.MaxSizeScript != c.MaxSizeScript {
		t.Errorf("MaxSizeScript = %d, want %d", decoded.MaxSizeScript, c.MaxSizeScript)
	}
	if decoded.MaxNumberScripts != c.MaxNumberScripts {
		t.Errorf("MaxNumberScripts = %d, want %d", decoded.MaxNumberScripts, c.MaxNumberScripts)
	}
	if decoded.MaxNumberRedirects != c.MaxNumberRedirects {
		t.Errorf("MaxNumberRedirects = %d, want %d", decoded.MaxNumberRedirects, c.MaxNumberRedirects)
	}
	if len(decoded.SieveExtensions) != 3 || decoded.SieveExtensions[0] != "fileinto" {
		t.Errorf("SieveExtensions = %v, want [fileinto reject vacation]", decoded.SieveExtensions)
	}
	if len(decoded.NotificationMethods) != 1 || decoded.NotificationMethods[0] != "mailto:" {
		t.Errorf("NotificationMethods = %v, want [mailto:]", decoded.NotificationMethods)
	}
	if len(decoded.ExternalLists) != 1 || decoded.ExternalLists[0] != "ldap:" {
		t.Errorf("ExternalLists = %v, want [ldap:]", decoded.ExternalLists)
	}
}

// TestCapabilityOmitEmpty ensures optional fields are omitted when nil.
func TestCapabilityOmitEmpty(t *testing.T) {
	c := &Capability{
		Implementation:  "Test",
		MaxSizeScript:   1024,
		SieveExtensions: []string{},
	}

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	for _, key := range []string{"notificationMethods", "externalLists"} {
		if _, ok := raw[key]; ok {
			t.Errorf("expected %q to be omitted, but it was present", key)
		}
	}
}

// TestScriptJSON tests JSON round-trip for a Script object.
func TestScriptJSON(t *testing.T) {
	name := "my-filter"
	blobID := jmap.ID("blob-abc123")

	s := &Script{
		ID:       "sieve1",
		Name:     &name,
		BlobID:   &blobID,
		IsActive: true,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal Script: %v", err)
	}

	var decoded Script
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal Script: %v", err)
	}

	if decoded.ID != s.ID {
		t.Errorf("ID = %q, want %q", decoded.ID, s.ID)
	}
	if decoded.Name == nil || *decoded.Name != name {
		t.Errorf("Name = %v, want %q", decoded.Name, name)
	}
	if decoded.BlobID == nil || *decoded.BlobID != blobID {
		t.Errorf("BlobID = %v, want %q", decoded.BlobID, blobID)
	}
	if !decoded.IsActive {
		t.Error("IsActive should be true")
	}
}

// TestScriptOmitEmpty ensures optional fields are omitted when zero/nil.
func TestScriptOmitEmpty(t *testing.T) {
	s := &Script{}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if string(data) != "{}" {
		t.Errorf("empty Script = %s, want {}", string(data))
	}
}

// TestMethodNames verifies all method Name() and Requires() implementations.
func TestMethodNames(t *testing.T) {
	tests := []struct {
		method   jmap.Method
		wantName string
	}{
		{&ScriptGet{}, "SieveScript/get"},
		{&ScriptSet{}, "SieveScript/set"},
		{&ScriptQuery{}, "SieveScript/query"},
		{&ScriptValidate{}, "SieveScript/validate"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != jmap.SieveURI {
				t.Errorf("Requires() = %v, want [%s]", requires, jmap.SieveURI)
			}
		})
	}
}

// TestResponseNames verifies all response Name() implementations.
func TestResponseNames(t *testing.T) {
	tests := []struct {
		resp     jmap.MethodResponse
		wantName string
	}{
		{&ScriptGetResponse{}, "SieveScript/get"},
		{&ScriptSetResponse{}, "SieveScript/set"},
		{&ScriptQueryResponse{}, "SieveScript/query"},
		{&ScriptValidateResponse{}, "SieveScript/validate"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.resp.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

// TestScriptGetJSON tests JSON round-trip of ScriptGet.
func TestScriptGetJSON(t *testing.T) {
	m := &ScriptGet{
		AccountID:  "acct1",
		IDs:        []jmap.ID{"s1", "s2"},
		Properties: []string{"id", "name", "isActive"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptGet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.AccountID != "acct1" {
		t.Errorf("AccountID = %q, want %q", decoded.AccountID, "acct1")
	}
	if len(decoded.IDs) != 2 {
		t.Errorf("IDs len = %d, want 2", len(decoded.IDs))
	}
	if len(decoded.Properties) != 3 {
		t.Errorf("Properties len = %d, want 3", len(decoded.Properties))
	}
}

// TestScriptGetResponseJSON tests JSON round-trip of ScriptGetResponse.
func TestScriptGetResponseJSON(t *testing.T) {
	name := "inbox-filter"
	resp := &ScriptGetResponse{
		AccountID: "acct1",
		State:     "state1",
		List: []*Script{
			{ID: "s1", Name: &name, IsActive: true},
		},
		NotFound: []jmap.ID{"s99"},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptGetResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.State != "state1" {
		t.Errorf("State = %q, want %q", decoded.State, "state1")
	}
	if len(decoded.List) != 1 {
		t.Errorf("List len = %d, want 1", len(decoded.List))
	}
	if decoded.List[0].Name == nil || *decoded.List[0].Name != "inbox-filter" {
		t.Errorf("List[0].Name = %v, want %q", decoded.List[0].Name, "inbox-filter")
	}
	if len(decoded.NotFound) != 1 || decoded.NotFound[0] != "s99" {
		t.Errorf("NotFound = %v, want [s99]", decoded.NotFound)
	}
}

// TestScriptSetJSON tests JSON round-trip of ScriptSet.
func TestScriptSetJSON(t *testing.T) {
	state := "state1"
	name := "new-script"
	blobID := jmap.ID("blob-xyz")
	activateID := jmap.ID("s3")

	m := &ScriptSet{
		AccountID: "acct1",
		IfInState: &state,
		Create: map[jmap.ID]*Script{
			"create1": {Name: &name, BlobID: &blobID},
		},
		Update: map[jmap.ID]*jmap.Patch{
			"s1": {"name": "updated-name"},
		},
		Destroy:                 []jmap.ID{"s2"},
		OnSuccessActivateScript: &activateID,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptSet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.AccountID != "acct1" {
		t.Errorf("AccountID = %q, want %q", decoded.AccountID, "acct1")
	}
	if decoded.IfInState == nil || *decoded.IfInState != "state1" {
		t.Errorf("IfInState = %v, want %q", decoded.IfInState, "state1")
	}
	if len(decoded.Create) != 1 {
		t.Errorf("Create len = %d, want 1", len(decoded.Create))
	}
	if len(decoded.Update) != 1 {
		t.Errorf("Update len = %d, want 1", len(decoded.Update))
	}
	if len(decoded.Destroy) != 1 || decoded.Destroy[0] != "s2" {
		t.Errorf("Destroy = %v, want [s2]", decoded.Destroy)
	}
	if decoded.OnSuccessActivateScript == nil || *decoded.OnSuccessActivateScript != "s3" {
		t.Errorf("OnSuccessActivateScript = %v, want %q", decoded.OnSuccessActivateScript, "s3")
	}
}

// TestScriptSetResponseJSON tests JSON round-trip of ScriptSetResponse.
func TestScriptSetResponseJSON(t *testing.T) {
	name := "new-script"
	desc := "Script already exists"
	resp := &ScriptSetResponse{
		AccountID: "acct1",
		OldState:  "s1",
		NewState:  "s2",
		Created: map[jmap.ID]*Script{
			"create1": {ID: "s3", Name: &name},
		},
		Updated: map[jmap.ID]*Script{
			"s1": nil,
		},
		Destroyed: []jmap.ID{"s2"},
		NotCreated: map[jmap.ID]*jmap.SetError{
			"create2": {Type: "invalidProperties", Description: &desc},
		},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptSetResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.OldState != "s1" {
		t.Errorf("OldState = %q, want %q", decoded.OldState, "s1")
	}
	if decoded.NewState != "s2" {
		t.Errorf("NewState = %q, want %q", decoded.NewState, "s2")
	}
	if len(decoded.Created) != 1 {
		t.Errorf("Created len = %d, want 1", len(decoded.Created))
	}
	if len(decoded.Destroyed) != 1 {
		t.Errorf("Destroyed len = %d, want 1", len(decoded.Destroyed))
	}
	if len(decoded.NotCreated) != 1 {
		t.Errorf("NotCreated len = %d, want 1", len(decoded.NotCreated))
	}
	if se := decoded.NotCreated["create2"]; se == nil || se.Type != "invalidProperties" {
		t.Errorf("NotCreated[create2] = %v, want type invalidProperties", se)
	}
}

// TestScriptQueryJSON tests JSON round-trip of ScriptQuery.
func TestScriptQueryJSON(t *testing.T) {
	name := "filter"
	active := true
	asc := true
	limit := uint64(10)
	m := &ScriptQuery{
		AccountID: "acct1",
		Filter:    &ScriptFilter{Name: &name, IsActive: &active},
		Sort:      []*ScriptSort{{Property: "name", IsAscending: &asc}},
		Position:  0,
		Limit:     &limit,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptQuery
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Filter == nil || decoded.Filter.Name == nil || *decoded.Filter.Name != "filter" {
		t.Errorf("Filter.Name = %v, want %q", decoded.Filter, "filter")
	}
	if decoded.Filter.IsActive == nil || !*decoded.Filter.IsActive {
		t.Errorf("Filter.IsActive = %v, want true", decoded.Filter.IsActive)
	}
	if len(decoded.Sort) != 1 || decoded.Sort[0].Property != "name" {
		t.Errorf("Sort = %v, want [{name true}]", decoded.Sort)
	}
	if decoded.Limit == nil || *decoded.Limit != 10 {
		t.Errorf("Limit = %v, want 10", decoded.Limit)
	}
}

// TestScriptQueryResponseJSON tests JSON round-trip of ScriptQueryResponse.
func TestScriptQueryResponseJSON(t *testing.T) {
	total := uint64(42)
	resp := &ScriptQueryResponse{
		AccountID:           "acct1",
		QueryState:          "qs1",
		CanCalculateChanges: true,
		Position:            0,
		IDs:                 []jmap.ID{"s1", "s2"},
		Total:               &total,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptQueryResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if !decoded.CanCalculateChanges {
		t.Error("CanCalculateChanges should be true")
	}
	if len(decoded.IDs) != 2 {
		t.Errorf("IDs len = %d, want 2", len(decoded.IDs))
	}
	if decoded.Total == nil || *decoded.Total != 42 {
		t.Errorf("Total = %v, want 42", decoded.Total)
	}
}

// TestScriptValidateJSON tests JSON round-trip of ScriptValidate.
func TestScriptValidateJSON(t *testing.T) {
	m := &ScriptValidate{
		AccountID: "acct1",
		BlobID:    "blob-sieve1",
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptValidate
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.AccountID != "acct1" {
		t.Errorf("AccountID = %q, want %q", decoded.AccountID, "acct1")
	}
	if decoded.BlobID != "blob-sieve1" {
		t.Errorf("BlobID = %q, want %q", decoded.BlobID, "blob-sieve1")
	}
}

// TestScriptValidateResponseValidJSON tests validate response with no error.
func TestScriptValidateResponseValidJSON(t *testing.T) {
	resp := &ScriptValidateResponse{
		AccountID: "acct1",
		Error:     nil,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptValidateResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Error != nil {
		t.Errorf("Error = %v, want nil", decoded.Error)
	}
}

// TestScriptValidateResponseErrorJSON tests validate response with an error.
func TestScriptValidateResponseErrorJSON(t *testing.T) {
	desc := "line 3: unknown command 'foobar'"
	resp := &ScriptValidateResponse{
		AccountID: "acct1",
		Error:     &jmap.SetError{Type: "invalidScript", Description: &desc},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptValidateResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Error == nil {
		t.Fatal("Error should not be nil")
	}
	if decoded.Error.Type != "invalidScript" {
		t.Errorf("Error.Type = %q, want %q", decoded.Error.Type, "invalidScript")
	}
	if decoded.Error.Description == nil || *decoded.Error.Description != desc {
		t.Errorf("Error.Description = %v, want %q", decoded.Error.Description, desc)
	}
}

// TestScriptFilterJSON tests JSON round-trip of ScriptFilter.
func TestScriptFilterJSON(t *testing.T) {
	name := "inbox"
	active := false
	f := &ScriptFilter{
		Name:     &name,
		IsActive: &active,
	}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptFilter
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Name == nil || *decoded.Name != "inbox" {
		t.Errorf("Name = %v, want %q", decoded.Name, "inbox")
	}
	if decoded.IsActive == nil || *decoded.IsActive != false {
		t.Errorf("IsActive = %v, want false", decoded.IsActive)
	}
}

// TestScriptFilterOmitEmpty ensures ScriptFilter omits nil fields.
func TestScriptFilterOmitEmpty(t *testing.T) {
	f := &ScriptFilter{}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if string(data) != "{}" {
		t.Errorf("empty ScriptFilter = %s, want {}", string(data))
	}
}

// TestScriptSortJSON tests JSON round-trip of ScriptSort.
func TestScriptSortJSON(t *testing.T) {
	asc := false
	s := &ScriptSort{
		Property:    "name",
		IsAscending: &asc,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ScriptSort
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Property != "name" {
		t.Errorf("Property = %q, want %q", decoded.Property, "name")
	}
	if decoded.IsAscending == nil || *decoded.IsAscending != false {
		t.Errorf("IsAscending = %v, want false", decoded.IsAscending)
	}
}

// TestScriptSortDefaultAscending ensures IsAscending is omitted when nil.
func TestScriptSortDefaultAscending(t *testing.T) {
	s := &ScriptSort{Property: "name"}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	if _, ok := raw["isAscending"]; ok {
		t.Error("expected isAscending to be omitted when nil")
	}
}

// TestSetOnSuccessActivateScriptOmitEmpty ensures the field is omitted when nil.
func TestSetOnSuccessActivateScriptOmitEmpty(t *testing.T) {
	m := &ScriptSet{
		AccountID: "acct1",
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	if _, ok := raw["onSuccessActivateScript"]; ok {
		t.Error("expected onSuccessActivateScript to be omitted when nil")
	}
}

// TestRegisterIdempotent ensures Register can be called multiple times safely.
func TestRegisterIdempotent(_ *testing.T) {
	Register()
	Register()
	// No panic = success.
}

// TestInterfaceCompliance verifies compile-time interface satisfaction.
func TestInterfaceCompliance(_ *testing.T) {
	var _ jmap.Capability = (*Capability)(nil)
	var _ jmap.Method = (*ScriptGet)(nil)
	var _ jmap.Method = (*ScriptSet)(nil)
	var _ jmap.Method = (*ScriptQuery)(nil)
	var _ jmap.Method = (*ScriptValidate)(nil)
	var _ jmap.MethodResponse = (*ScriptGetResponse)(nil)
	var _ jmap.MethodResponse = (*ScriptSetResponse)(nil)
	var _ jmap.MethodResponse = (*ScriptQueryResponse)(nil)
	var _ jmap.MethodResponse = (*ScriptValidateResponse)(nil)
}

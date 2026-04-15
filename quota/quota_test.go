package quota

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

	if got := c.URI(); got != jmap.QuotaURI {
		t.Errorf("Capability.URI() = %q, want %q", got, jmap.QuotaURI)
	}

	newCap := c.New()
	if _, ok := newCap.(*Capability); !ok {
		t.Errorf("Capability.New() returned %T, want *Capability", newCap)
	}
}

// TestQuotaMarshalJSON tests JSON round-trip for a Quota object.
func TestQuotaMarshalJSON(t *testing.T) {
	desc := "Mail storage quota"
	warn := uint64(900)
	soft := uint64(950)

	q := &Quota{
		ID:           "quota-mail-1",
		ResourceType: "octets",
		Used:         500,
		HardLimit:    1000,
		Scope:        "account",
		Name:         "Mail quota",
		Description:  &desc,
		Types:        []string{"Mail"},
		WarnLimit:    &warn,
		SoftLimit:    &soft,
	}

	data, err := json.Marshal(q)
	if err != nil {
		t.Fatalf("Marshal Quota: %v", err)
	}

	var decoded Quota
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal Quota: %v", err)
	}

	if decoded.ID != q.ID {
		t.Errorf("ID = %q, want %q", decoded.ID, q.ID)
	}
	if decoded.ResourceType != q.ResourceType {
		t.Errorf("ResourceType = %q, want %q", decoded.ResourceType, q.ResourceType)
	}
	if decoded.Used != q.Used {
		t.Errorf("Used = %d, want %d", decoded.Used, q.Used)
	}
	if decoded.HardLimit != q.HardLimit {
		t.Errorf("HardLimit = %d, want %d", decoded.HardLimit, q.HardLimit)
	}
	if decoded.Scope != q.Scope {
		t.Errorf("Scope = %q, want %q", decoded.Scope, q.Scope)
	}
	if decoded.Name != q.Name {
		t.Errorf("Name = %q, want %q", decoded.Name, q.Name)
	}
	if decoded.Description == nil || *decoded.Description != desc {
		t.Errorf("Description = %v, want %q", decoded.Description, desc)
	}
	if len(decoded.Types) != 1 || decoded.Types[0] != "Mail" {
		t.Errorf("Types = %v, want [Mail]", decoded.Types)
	}
	if decoded.WarnLimit == nil || *decoded.WarnLimit != warn {
		t.Errorf("WarnLimit = %v, want %d", decoded.WarnLimit, warn)
	}
	if decoded.SoftLimit == nil || *decoded.SoftLimit != soft {
		t.Errorf("SoftLimit = %v, want %d", decoded.SoftLimit, soft)
	}
}

// TestQuotaOmitEmpty ensures optional fields are omitted when nil.
func TestQuotaOmitEmpty(t *testing.T) {
	q := &Quota{
		ID:           "q1",
		ResourceType: "count",
		Used:         10,
		HardLimit:    100,
		Scope:        "global",
		Name:         "Global count",
	}

	data, err := json.Marshal(q)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	for _, key := range []string{"description", "types", "warnLimit", "softLimit"} {
		if _, ok := raw[key]; ok {
			t.Errorf("expected %q to be omitted, but it was present", key)
		}
	}
}

// TestMethodNames verifies all method Name() and Requires() implementations.
func TestMethodNames(t *testing.T) {
	tests := []struct {
		method   jmap.Method
		wantName string
	}{
		{&Get{}, "Quota/get"},
		{&Changes{}, "Quota/changes"},
		{&Query{}, "Quota/query"},
		{&QueryChanges{}, "Quota/queryChanges"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != jmap.QuotaURI {
				t.Errorf("Requires() = %v, want [%s]", requires, jmap.QuotaURI)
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
		{&GetResponse{}, "Quota/get"},
		{&ChangesResponse{}, "Quota/changes"},
		{&QueryResponse{}, "Quota/query"},
		{&QueryChangesResponse{}, "Quota/queryChanges"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.resp.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

// TestGetJSON tests JSON marshalling of Get.
func TestGetJSON(t *testing.T) {
	m := &Get{
		AccountID:  "acct1",
		IDs:        []jmap.ID{"q1", "q2"},
		Properties: []string{"id", "used", "hardLimit"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Get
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

// TestGetResponseJSON tests JSON round-trip of GetResponse.
func TestGetResponseJSON(t *testing.T) {
	resp := &GetResponse{
		AccountID: "acct1",
		State:     "state1",
		List: []*Quota{
			{ID: "q1", ResourceType: "octets", Used: 100, HardLimit: 1000, Scope: "account", Name: "Mail"},
		},
		NotFound: []jmap.ID{"q99"},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded GetResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.State != "state1" {
		t.Errorf("State = %q, want %q", decoded.State, "state1")
	}
	if len(decoded.List) != 1 {
		t.Errorf("List len = %d, want 1", len(decoded.List))
	}
	if len(decoded.NotFound) != 1 || decoded.NotFound[0] != "q99" {
		t.Errorf("NotFound = %v, want [q99]", decoded.NotFound)
	}
}

// TestChangesJSON tests JSON round-trip of Changes.
func TestChangesJSON(t *testing.T) {
	maxVal := uint64(50)
	m := &Changes{
		AccountID:  "acct1",
		SinceState: "s1",
		MaxChanges: &maxVal,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Changes
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.SinceState != "s1" {
		t.Errorf("SinceState = %q, want %q", decoded.SinceState, "s1")
	}
	if decoded.MaxChanges == nil || *decoded.MaxChanges != 50 {
		t.Errorf("MaxChanges = %v, want 50", decoded.MaxChanges)
	}
}

// TestChangesResponseJSON tests JSON round-trip of ChangesResponse.
func TestChangesResponseJSON(t *testing.T) {
	resp := &ChangesResponse{
		AccountID:      "acct1",
		OldState:       "s1",
		NewState:       "s2",
		HasMoreChanges: true,
		Created:        []jmap.ID{"q3"},
		Updated:        []jmap.ID{"q1"},
		Destroyed:      []jmap.ID{"q2"},
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded ChangesResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if !decoded.HasMoreChanges {
		t.Error("HasMoreChanges should be true")
	}
	if decoded.NewState != "s2" {
		t.Errorf("NewState = %q, want %q", decoded.NewState, "s2")
	}
}

// TestQueryJSON tests JSON round-trip of Query.
func TestQueryJSON(t *testing.T) {
	scope := "account"
	asc := true
	limit := uint64(10)
	m := &Query{
		AccountID: "acct1",
		Filter:    &Filter{Scope: &scope},
		Sort:      []*Sort{{Property: "name", IsAscending: &asc}},
		Position:  0,
		Limit:     &limit,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Query
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Filter == nil || decoded.Filter.Scope == nil || *decoded.Filter.Scope != "account" {
		t.Errorf("Filter.Scope = %v, want %q", decoded.Filter, "account")
	}
	if len(decoded.Sort) != 1 || decoded.Sort[0].Property != "name" {
		t.Errorf("Sort = %v, want [{name true}]", decoded.Sort)
	}
	if decoded.Limit == nil || *decoded.Limit != 10 {
		t.Errorf("Limit = %v, want 10", decoded.Limit)
	}
}

// TestQueryResponseJSON tests JSON round-trip of QueryResponse.
func TestQueryResponseJSON(t *testing.T) {
	total := uint64(42)
	resp := &QueryResponse{
		AccountID:           "acct1",
		QueryState:          "qs1",
		CanCalculateChanges: true,
		Position:            0,
		IDs:                 []jmap.ID{"q1", "q2"},
		Total:               &total,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded QueryResponse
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

// TestQueryChangesJSON tests JSON round-trip of QueryChanges.
func TestQueryChangesJSON(t *testing.T) {
	maxVal := uint64(25)
	upTo := jmap.ID("q5")
	m := &QueryChanges{
		AccountID:       "acct1",
		SinceQueryState: "qs1",
		MaxChanges:      &maxVal,
		UpToID:          &upTo,
		CalculateTotal:  true,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded QueryChanges
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.SinceQueryState != "qs1" {
		t.Errorf("SinceQueryState = %q, want %q", decoded.SinceQueryState, "qs1")
	}
	if decoded.UpToID == nil || *decoded.UpToID != "q5" {
		t.Errorf("UpToID = %v, want q5", decoded.UpToID)
	}
	if !decoded.CalculateTotal {
		t.Error("CalculateTotal should be true")
	}
}

// TestQueryChangesResponseJSON tests JSON round-trip of QueryChangesResponse.
func TestQueryChangesResponseJSON(t *testing.T) {
	total := uint64(100)
	resp := &QueryChangesResponse{
		AccountID:     "acct1",
		OldQueryState: "qs1",
		NewQueryState: "qs2",
		Removed:       []jmap.ID{"q1"},
		Added: []jmap.AddedItem{
			{ID: "q3", Index: 0},
			{ID: "q4", Index: 2},
		},
		Total: &total,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded QueryChangesResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.NewQueryState != "qs2" {
		t.Errorf("NewQueryState = %q, want %q", decoded.NewQueryState, "qs2")
	}
	if len(decoded.Removed) != 1 || decoded.Removed[0] != "q1" {
		t.Errorf("Removed = %v, want [q1]", decoded.Removed)
	}
	if len(decoded.Added) != 2 {
		t.Errorf("Added len = %d, want 2", len(decoded.Added))
	}
	if decoded.Added[1].Index != 2 {
		t.Errorf("Added[1].Index = %d, want 2", decoded.Added[1].Index)
	}
	if decoded.Total == nil || *decoded.Total != 100 {
		t.Errorf("Total = %v, want 100", decoded.Total)
	}
}

// TestFilterJSON tests JSON round-trip of Filter with all fields.
func TestFilterJSON(t *testing.T) {
	name := "mail"
	scope := "account"
	rt := "octets"
	f := &Filter{
		Name:         &name,
		Scope:        &scope,
		ResourceType: &rt,
	}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Filter
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Name == nil || *decoded.Name != "mail" {
		t.Errorf("Name = %v, want %q", decoded.Name, "mail")
	}
	if decoded.Scope == nil || *decoded.Scope != "account" {
		t.Errorf("Scope = %v, want %q", decoded.Scope, "account")
	}
	if decoded.ResourceType == nil || *decoded.ResourceType != "octets" {
		t.Errorf("ResourceType = %v, want %q", decoded.ResourceType, "octets")
	}
}

// TestFilterOmitEmpty ensures Filter omits nil fields.
func TestFilterOmitEmpty(t *testing.T) {
	f := &Filter{}

	data, err := json.Marshal(f)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	if string(data) != "{}" {
		t.Errorf("empty Filter = %s, want {}", string(data))
	}
}

// TestSortJSON tests JSON round-trip of Sort.
func TestSortJSON(t *testing.T) {
	asc := false
	s := &Sort{
		Property:    "used",
		IsAscending: &asc,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Sort
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Property != "used" {
		t.Errorf("Property = %q, want %q", decoded.Property, "used")
	}
	if decoded.IsAscending == nil || *decoded.IsAscending != false {
		t.Errorf("IsAscending = %v, want false", decoded.IsAscending)
	}
}

// TestSortDefaultAscending ensures IsAscending is omitted when nil (default true).
func TestSortDefaultAscending(t *testing.T) {
	s := &Sort{Property: "name"}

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

// TestRegisterIdempotent ensures Register can be called multiple times safely.
func TestRegisterIdempotent(_ *testing.T) {
	Register()
	Register()
	// No panic = success.
}

// TestInterfaceCompliance verifies compile-time interface satisfaction.
func TestInterfaceCompliance(_ *testing.T) {
	var _ jmap.Capability = (*Capability)(nil)
	var _ jmap.Method = (*Get)(nil)
	var _ jmap.Method = (*Changes)(nil)
	var _ jmap.Method = (*Query)(nil)
	var _ jmap.Method = (*QueryChanges)(nil)
	var _ jmap.MethodResponse = (*GetResponse)(nil)
	var _ jmap.MethodResponse = (*ChangesResponse)(nil)
	var _ jmap.MethodResponse = (*QueryResponse)(nil)
	var _ jmap.MethodResponse = (*QueryChangesResponse)(nil)
}

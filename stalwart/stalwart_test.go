package stalwart

import (
	"encoding/json"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

func TestCapability(t *testing.T) {
	c := &Capability{}
	if c.URI() != URI {
		t.Fatalf("URI() = %q, want %q", c.URI(), URI)
	}
	if _, ok := c.New().(*Capability); !ok {
		t.Fatalf("New() = %T, want *Capability", c.New())
	}
}

func TestObjectTypeNames(t *testing.T) {
	tests := []struct {
		objectType ObjectType
		wire       string
		method     string
	}{
		{"Account", "x:Account", "x:Account/get"},
		{"x:Domain", "x:Domain", "x:Domain/get"},
	}

	for _, tt := range tests {
		t.Run(string(tt.objectType), func(t *testing.T) {
			if got := tt.objectType.WireName(); got != tt.wire {
				t.Fatalf("WireName() = %q, want %q", got, tt.wire)
			}
			if got := tt.objectType.MethodName("get"); got != tt.method {
				t.Fatalf("MethodName() = %q, want %q", got, tt.method)
			}
		})
	}
}

func TestMethods(t *testing.T) {
	objectType := ObjectType("Domain")

	methods := []struct {
		name   string
		method jmap.Method
	}{
		{"x:Domain/get", NewGet(objectType, "example")},
		{"x:Domain/set", NewSet(objectType)},
		{"x:Domain/query", NewQuery(objectType)},
		{"x:Domain/changes", NewChanges(objectType, "s1")},
	}

	for _, tt := range methods {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.name {
				t.Fatalf("Name() = %q, want %q", got, tt.name)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != URI {
				t.Fatalf("Requires() = %v, want [%s]", requires, URI)
			}
		})
	}
}

func TestResponseNames(t *testing.T) {
	objectType := ObjectType("Account")

	responses := []struct {
		name     string
		response jmap.MethodResponse
	}{
		{"x:Account/get", &GetResponse{ObjectType: objectType}},
		{"x:Account/set", &SetResponse{ObjectType: objectType}},
		{"x:Account/query", &QueryResponse{ObjectType: objectType}},
		{"x:Account/changes", &ChangesResponse{ObjectType: objectType}},
	}

	for _, tt := range responses {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.response.Name(); got != tt.name {
				t.Fatalf("Name() = %q, want %q", got, tt.name)
			}
		})
	}
}

func TestRegisterTypeAndDecodeResponse(t *testing.T) {
	RegisterTypes("Account")

	data := []byte(`{
		"methodResponses": [
			[
				"x:Account/get",
				{
					"state": "s2",
					"list": [{
						"id": "acc1",
						"name": "Jane",
						"type": "individual"
					}],
					"notFound": []
				},
				"0"
			],
			[
				"x:Account/query",
				{
					"queryState": "q2",
					"canCalculateChanges": true,
					"position": 0,
					"ids": ["acc1"],
					"total": 1
				},
				"1"
			]
		],
		"sessionState": "session-state-2"
	}`)

	var response jmap.Response
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatalf("Unmarshal response: %v", err)
	}

	get, err := jmap.GetInvocation[*GetResponse](&response, 0)
	if err != nil {
		t.Fatalf("GetInvocation get: %v", err)
	}
	if get.ObjectType != "Account" || get.State != "s2" {
		t.Fatalf("decoded get = %#v", get)
	}
	if len(get.List) != 1 || (*get.List[0])["name"] != "Jane" {
		t.Fatalf("decoded list = %#v", get.List)
	}

	query, err := jmap.GetInvocation[*QueryResponse](&response, 1)
	if err != nil {
		t.Fatalf("GetInvocation query: %v", err)
	}
	if query.ObjectType != "Account" || len(query.IDs) != 1 || query.IDs[0] != "acc1" {
		t.Fatalf("decoded query = %#v", query)
	}
	if query.Total == nil || *query.Total != 1 {
		t.Fatalf("Total = %v, want 1", query.Total)
	}
}

func TestRequestJSON(t *testing.T) {
	state := "s1"
	limit := uint64(10)
	ascending := true
	createdObject := Object{"name": "example.org"}
	updatePatch := Patch{"description": "Updated"}
	request := &jmap.Request{}
	request.Invoke(&Get{
		ObjectType: "Domain",
		IDs:        []jmap.ID{"example"},
		Properties: []string{"name", "description"},
	})
	request.Invoke(&Set{
		ObjectType: "Domain",
		IfInState:  &state,
		Create: map[jmap.ID]*Object{
			"new": &createdObject,
		},
		Update: map[jmap.ID]*Patch{
			"example": &updatePatch,
		},
		Destroy: []jmap.ID{"old"},
	})
	request.Invoke(&Query{
		ObjectType:     "Domain",
		Filter:         map[string]any{"name": "example"},
		Sort:           []Sort{{Property: "name", IsAscending: &ascending}},
		Limit:          &limit,
		CalculateTotal: true,
	})
	request.Invoke(&Changes{
		ObjectType: "Domain",
		SinceState: "s1",
		MaxChanges: &limit,
	})

	data, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("Marshal request: %v", err)
	}

	var decoded struct {
		Using []jmap.URI        `json:"using"`
		Calls []json.RawMessage `json:"methodCalls"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal request: %v", err)
	}
	if len(decoded.Using) != 1 || decoded.Using[0] != URI {
		t.Fatalf("Using = %v, want [%s]", decoded.Using, URI)
	}
	if len(decoded.Calls) != 4 {
		t.Fatalf("Calls len = %d, want 4", len(decoded.Calls))
	}

	for i, name := range []string{"x:Domain/get", "x:Domain/set", "x:Domain/query", "x:Domain/changes"} {
		var tuple []json.RawMessage
		if err := json.Unmarshal(decoded.Calls[i], &tuple); err != nil {
			t.Fatalf("Unmarshal tuple %d: %v", i, err)
		}
		var got string
		if err := json.Unmarshal(tuple[0], &got); err != nil {
			t.Fatalf("Unmarshal name %d: %v", i, err)
		}
		if got != name {
			t.Fatalf("Call %d name = %q, want %q", i, got, name)
		}
	}
}

func TestTypeFromMethodName(t *testing.T) {
	objectType, action, err := TypeFromMethodName("x:Domain/query")
	if err != nil {
		t.Fatalf("TypeFromMethodName error: %v", err)
	}
	if objectType != "Domain" || action != "query" {
		t.Fatalf("got %q/%q, want Domain/query", objectType, action)
	}

	objectType, action, err = TypeFromMethodName("Domain/get")
	if err != nil {
		t.Fatalf("TypeFromMethodName without prefix error: %v", err)
	}
	if objectType != "Domain" || action != "get" {
		t.Fatalf("got %q/%q, want Domain/get", objectType, action)
	}

	if _, _, err := TypeFromMethodName("Domain"); err == nil {
		t.Fatal("expected invalid method name error")
	}
}

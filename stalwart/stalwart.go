// Package stalwart implements helpers for Stalwart's JMAP management schema.
//
// Stalwart exposes management and configuration objects via the
// urn:stalwart:jmap capability. Object type names are prefixed with "x:" on
// the wire, for example "x:Domain/get".
package stalwart

import (
	"fmt"
	"strings"

	jmap "github.com/pr0ton11/jmap-go"
)

// URI is the Stalwart management JMAP capability.
const URI jmap.URI = "urn:stalwart:jmap"

// Capability represents the urn:stalwart:jmap capability.
type Capability struct{}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return URI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// Object is a generic Stalwart management/configuration object.
type Object map[string]any

// Patch is a Stalwart object patch.
type Patch map[string]any

// ObjectType is a Stalwart schema object type without the wire "x:" prefix,
// for example "Account" or "Domain".
type ObjectType string

// WireName returns the JMAP wire type name, prefixed with "x:".
func (t ObjectType) WireName() string {
	name := string(t)
	if strings.HasPrefix(name, "x:") {
		return name
	}
	return "x:" + name
}

// MethodName returns the JMAP method name for this object type and action.
func (t ObjectType) MethodName(action string) string {
	return t.WireName() + "/" + action
}

// Register registers the Stalwart capability.
func Register() {
	jmap.RegisterCapability(&Capability{})
}

// RegisterType registers standard response factories for a Stalwart object
// type. The object type should be provided without the "x:" prefix.
func RegisterType(objectType ObjectType) {
	jmap.RegisterMethod(objectType.MethodName("get"), func() jmap.MethodResponse {
		return &GetResponse{ObjectType: objectType}
	})
	jmap.RegisterMethod(objectType.MethodName("set"), func() jmap.MethodResponse {
		return &SetResponse{ObjectType: objectType}
	})
	jmap.RegisterMethod(objectType.MethodName("query"), func() jmap.MethodResponse {
		return &QueryResponse{ObjectType: objectType}
	})
	jmap.RegisterMethod(objectType.MethodName("changes"), func() jmap.MethodResponse {
		return &ChangesResponse{ObjectType: objectType}
	})
}

// RegisterTypes registers standard response factories for multiple object
// types.
func RegisterTypes(objectTypes ...ObjectType) {
	Register()
	for _, objectType := range objectTypes {
		RegisterType(objectType)
	}
}

// Get is the x:<Object>/get method.
type Get struct {
	ObjectType ObjectType `json:"-"`

	AccountID  jmap.ID   `json:"accountId,omitempty"`
	IDs        []jmap.ID `json:"ids,omitempty"`
	Properties []string  `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *Get) Name() string { return m.ObjectType.MethodName("get") }

// Requires implements jmap.Method.
func (m *Get) Requires() []jmap.URI { return []jmap.URI{URI} }

// GetResponse is the response to x:<Object>/get.
type GetResponse struct {
	ObjectType ObjectType `json:"-"`

	AccountID jmap.ID   `json:"accountId,omitempty"`
	State     string    `json:"state,omitempty"`
	List      []*Object `json:"list,omitempty"`
	NotFound  []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *GetResponse) Name() string { return r.ObjectType.MethodName("get") }

// Set is the x:<Object>/set method.
type Set struct {
	ObjectType ObjectType `json:"-"`

	AccountID  jmap.ID             `json:"accountId,omitempty"`
	IfInState  *string             `json:"ifInState,omitempty"`
	Create     map[jmap.ID]*Object `json:"create,omitempty"`
	Update     map[jmap.ID]*Patch  `json:"update,omitempty"`
	Destroy    []jmap.ID           `json:"destroy,omitempty"`
	CreateRefs map[jmap.ID]jmap.ID `json:"createdIds,omitempty"`
	Arguments  map[string]any      `json:"-"`
}

// Name implements jmap.Method.
func (m *Set) Name() string { return m.ObjectType.MethodName("set") }

// Requires implements jmap.Method.
func (m *Set) Requires() []jmap.URI { return []jmap.URI{URI} }

// SetResponse is the response to x:<Object>/set.
type SetResponse struct {
	ObjectType ObjectType `json:"-"`

	AccountID    jmap.ID                    `json:"accountId,omitempty"`
	OldState     string                     `json:"oldState,omitempty"`
	NewState     string                     `json:"newState,omitempty"`
	Created      map[jmap.ID]*Object        `json:"created,omitempty"`
	Updated      map[jmap.ID]*Object        `json:"updated,omitempty"`
	Destroyed    []jmap.ID                  `json:"destroyed,omitempty"`
	NotCreated   map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`
	NotUpdated   map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *SetResponse) Name() string { return r.ObjectType.MethodName("set") }

// Query is the x:<Object>/query method.
type Query struct {
	ObjectType ObjectType `json:"-"`

	AccountID      jmap.ID  `json:"accountId,omitempty"`
	Filter         any      `json:"filter,omitempty"`
	Sort           []Sort   `json:"sort,omitempty"`
	Position       int64    `json:"position,omitempty"`
	Anchor         *jmap.ID `json:"anchor,omitempty"`
	AnchorOffset   int64    `json:"anchorOffset,omitempty"`
	Limit          *uint64  `json:"limit,omitempty"`
	CalculateTotal bool     `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *Query) Name() string { return m.ObjectType.MethodName("query") }

// Requires implements jmap.Method.
func (m *Query) Requires() []jmap.URI { return []jmap.URI{URI} }

// Sort defines query ordering.
type Sort struct {
	Property    string `json:"property"`
	IsAscending *bool  `json:"isAscending,omitempty"`
}

// QueryResponse is the response to x:<Object>/query.
type QueryResponse struct {
	ObjectType ObjectType `json:"-"`

	AccountID           jmap.ID   `json:"accountId,omitempty"`
	QueryState          string    `json:"queryState,omitempty"`
	CanCalculateChanges bool      `json:"canCalculateChanges"`
	Position            uint64    `json:"position"`
	IDs                 []jmap.ID `json:"ids,omitempty"`
	Total               *uint64   `json:"total,omitempty"`
	Limit               *uint64   `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *QueryResponse) Name() string { return r.ObjectType.MethodName("query") }

// Changes is the x:<Object>/changes method.
type Changes struct {
	ObjectType ObjectType `json:"-"`

	AccountID  jmap.ID `json:"accountId,omitempty"`
	SinceState string  `json:"sinceState"`
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *Changes) Name() string { return m.ObjectType.MethodName("changes") }

// Requires implements jmap.Method.
func (m *Changes) Requires() []jmap.URI { return []jmap.URI{URI} }

// ChangesResponse is the response to x:<Object>/changes.
type ChangesResponse struct {
	ObjectType ObjectType `json:"-"`

	AccountID      jmap.ID   `json:"accountId,omitempty"`
	OldState       string    `json:"oldState,omitempty"`
	NewState       string    `json:"newState,omitempty"`
	HasMoreChanges bool      `json:"hasMoreChanges"`
	Created        []jmap.ID `json:"created,omitempty"`
	Updated        []jmap.ID `json:"updated,omitempty"`
	Destroyed      []jmap.ID `json:"destroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ChangesResponse) Name() string { return r.ObjectType.MethodName("changes") }

// NewGet creates an x:<Object>/get method.
func NewGet(objectType ObjectType, ids ...jmap.ID) *Get {
	return &Get{ObjectType: objectType, IDs: ids}
}

// NewSet creates an x:<Object>/set method.
func NewSet(objectType ObjectType) *Set {
	return &Set{ObjectType: objectType}
}

// NewQuery creates an x:<Object>/query method.
func NewQuery(objectType ObjectType) *Query {
	return &Query{ObjectType: objectType}
}

// NewChanges creates an x:<Object>/changes method.
func NewChanges(objectType ObjectType, sinceState string) *Changes {
	return &Changes{ObjectType: objectType, SinceState: sinceState}
}

// TypeFromMethodName returns the object type from an x:<Object>/<method> name.
func TypeFromMethodName(methodName string) (ObjectType, string, error) {
	name, action, ok := strings.Cut(methodName, "/")
	if !ok || name == "" || action == "" {
		return "", "", fmt.Errorf("stalwart: invalid method name %q", methodName)
	}
	return ObjectType(strings.TrimPrefix(name, "x:")), action, nil
}

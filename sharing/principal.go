package sharing

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// PrincipalGet retrieves Principal objects (RFC 9670 Section 3).
type PrincipalGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Principal IDs to retrieve. If nil, all are returned.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to return. If nil, all are returned.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *PrincipalGet) Name() string { return "Principal/get" }

// Requires implements jmap.Method.
func (m *PrincipalGet) Requires() []jmap.URI { return []jmap.URI{jmap.SharingURI} }

// PrincipalGetResponse is the response to Principal/get.
type PrincipalGetResponse struct {
	// State is the current state string for this type.
	State string `json:"state"`

	// List contains the requested Principal objects.
	List []*Principal `json:"list,omitempty"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *PrincipalGetResponse) Name() string { return "Principal/get" }

// PrincipalChanges retrieves changes to Principals since a given state
// (RFC 9670 Section 3).
type PrincipalChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state to compare against.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *PrincipalChanges) Name() string { return "Principal/changes" }

// Requires implements jmap.Method.
func (m *PrincipalChanges) Requires() []jmap.URI { return []jmap.URI{jmap.SharingURI} }

// PrincipalChangesResponse is the response to Principal/changes.
type PrincipalChangesResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates whether there are more changes available.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of Principals that were created.
	Created []jmap.ID `json:"created,omitempty"`

	// Updated contains IDs of Principals that were updated.
	Updated []jmap.ID `json:"updated,omitempty"`

	// Destroyed contains IDs of Principals that were destroyed.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *PrincipalChangesResponse) Name() string { return "Principal/changes" }

// PrincipalSet creates, updates, or destroys Principals (RFC 9670 Section 3).
type PrincipalSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Principal objects to create.
	Create map[jmap.ID]*Principal `json:"create,omitempty"`

	// Update maps Principal IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Principal IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *PrincipalSet) Name() string { return "Principal/set" }

// Requires implements jmap.Method.
func (m *PrincipalSet) Requires() []jmap.URI { return []jmap.URI{jmap.SharingURI} }

// PrincipalSetResponse is the response to Principal/set.
type PrincipalSetResponse struct {
	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Principal objects.
	Created map[jmap.ID]*Principal `json:"created,omitempty"`

	// Updated maps Principal IDs to updated Principal objects.
	Updated map[jmap.ID]*Principal `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Principals.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Principal IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Principal IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *PrincipalSetResponse) Name() string { return "Principal/set" }

// PrincipalQuery searches for Principal IDs matching criteria
// (RFC 9670 Section 3).
type PrincipalQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies the criteria to filter by.
	Filter *PrincipalFilter `json:"filter,omitempty"`

	// Sort specifies the sort order.
	Sort []*PrincipalSort `json:"sort,omitempty"`

	// Position is the zero-based index of the first result to return.
	Position *int64 `json:"position,omitempty"`

	// Anchor is an ID to use as the position reference.
	Anchor *jmap.ID `json:"anchor,omitempty"`

	// AnchorOffset is the offset from the anchor position.
	AnchorOffset *int64 `json:"anchorOffset,omitempty"`

	// Limit is the maximum number of results to return.
	Limit *uint64 `json:"limit,omitempty"`

	// CalculateTotal requests the server to calculate the total count.
	CalculateTotal *bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *PrincipalQuery) Name() string { return "Principal/query" }

// Requires implements jmap.Method.
func (m *PrincipalQuery) Requires() []jmap.URI { return []jmap.URI{jmap.SharingURI} }

// PrincipalQueryResponse is the response to Principal/query.
type PrincipalQueryResponse struct {
	// QueryState is the current query state.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates whether the server supports
	// Principal/queryChanges for this query.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result.
	Position uint64 `json:"position"`

	// IDs contains the matching Principal IDs.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Total is the total number of matching results, if calculated.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *PrincipalQueryResponse) Name() string { return "Principal/query" }

// PrincipalQueryChanges retrieves changes to a previous Principal/query
// result (RFC 9670 Section 3).
type PrincipalQueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies the criteria used in the original query.
	Filter *PrincipalFilter `json:"filter,omitempty"`

	// Sort specifies the sort order used in the original query.
	Sort []*PrincipalSort `json:"sort,omitempty"`

	// SinceQueryState is the query state to compare against.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits results to changes up to this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server to calculate the total count.
	CalculateTotal *bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *PrincipalQueryChanges) Name() string { return "Principal/queryChanges" }

// Requires implements jmap.Method.
func (m *PrincipalQueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.SharingURI} }

// PrincipalQueryChangesResponse is the response to Principal/queryChanges.
type PrincipalQueryChangesResponse struct {
	// OldQueryState is the previous query state.
	OldQueryState string `json:"oldQueryState"`

	// NewQueryState is the new query state.
	NewQueryState string `json:"newQueryState"`

	// Removed contains IDs removed from the query results.
	Removed []jmap.ID `json:"removed,omitempty"`

	// Added contains items added to the query results.
	Added []jmap.AddedItem `json:"added,omitempty"`

	// Total is the total number of results, if calculated.
	Total *uint64 `json:"total,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *PrincipalQueryChangesResponse) Name() string { return "Principal/queryChanges" }

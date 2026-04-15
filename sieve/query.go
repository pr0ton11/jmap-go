package sieve

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ScriptQuery is the Script/query method (RFC 9661 Section 4).
type ScriptQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *ScriptFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*ScriptSort `json:"sort,omitempty"`

	// Position is the zero-based index of the first result to return.
	Position int64 `json:"position,omitempty"`

	// Anchor is the ID of an item to use as the position reference.
	Anchor *jmap.ID `json:"anchor,omitempty"`

	// AnchorOffset is the offset from the anchor to the first result.
	AnchorOffset int64 `json:"anchorOffset,omitempty"`

	// Limit is the maximum number of results to return.
	Limit *uint64 `json:"limit,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *ScriptQuery) Name() string { return "SieveScript/query" }

// Requires implements jmap.Method.
func (m *ScriptQuery) Requires() []jmap.URI { return []jmap.URI{jmap.SieveURI} }

// ScriptQueryResponse is the response to Script/query.
type ScriptQueryResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// QueryState is the current state of the query.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates if the server supports queryChanges.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result returned.
	Position uint64 `json:"position"`

	// IDs contains the IDs of the matching Script objects.
	IDs []jmap.ID `json:"ids"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit that was applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ScriptQueryResponse) Name() string { return "SieveScript/query" }

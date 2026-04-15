package quota

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Query is the Quota/query method (RFC 9425 Section 2.3).
type Query struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *Filter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*Sort `json:"sort,omitempty"`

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
func (m *Query) Name() string { return "Quota/query" }

// Requires implements jmap.Method.
func (m *Query) Requires() []jmap.URI { return []jmap.URI{jmap.QuotaURI} }

// QueryResponse is the response to Quota/query.
type QueryResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// QueryState is the current state of the query.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates if the server supports queryChanges.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result returned.
	Position uint64 `json:"position"`

	// IDs contains the IDs of the matching Quota objects.
	IDs []jmap.ID `json:"ids"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit that was applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *QueryResponse) Name() string { return "Quota/query" }

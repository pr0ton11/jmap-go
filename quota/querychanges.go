package quota

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// QueryChanges is the Quota/queryChanges method (RFC 9425 Section 2.4).
type QueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *Filter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*Sort `json:"sort,omitempty"`

	// SinceQueryState is the query state from a previous Quota/query response.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits changes to those up to and including this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *QueryChanges) Name() string { return "Quota/queryChanges" }

// Requires implements jmap.Method.
func (m *QueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.QuotaURI} }

// QueryChangesResponse is the response to Quota/queryChanges.
type QueryChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldQueryState is the query state supplied by the client.
	OldQueryState string `json:"oldQueryState"`

	// NewQueryState is the current query state.
	NewQueryState string `json:"newQueryState"`

	// Removed contains IDs removed from the query results.
	Removed []jmap.ID `json:"removed"`

	// Added contains items added to the query results with their positions.
	Added []jmap.AddedItem `json:"added"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *QueryChangesResponse) Name() string { return "Quota/queryChanges" }

package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// SearchSnippet represents a JMAP SearchSnippet object (RFC 8621 Section 5).
type SearchSnippet struct {
	// EmailID is the ID of the email this snippet is for.
	EmailID jmap.ID `json:"emailId"`

	// Subject is the highlighted subject, or nil if no match.
	Subject *string `json:"subject"`

	// Preview is the highlighted preview text, or nil if no match.
	Preview *string `json:"preview"`
}

// SearchSnippetGet is the SearchSnippet/get method (RFC 8621 Section 5.1).
type SearchSnippetGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter is the same filter used in the Email/query that produced
	// the email IDs.
	Filter *EmailFilter `json:"filter,omitempty"`

	// EmailIDs is the list of Email IDs to get snippets for.
	EmailIDs []jmap.ID `json:"emailIds"`
}

// Name implements jmap.Method.
// BUG FIX: This MUST return "SearchSnippet/get", not "Mailbox/get".
func (m *SearchSnippetGet) Name() string { return "SearchSnippet/get" }

// Requires implements jmap.Method.
func (m *SearchSnippetGet) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// SearchSnippetGetResponse is the response to SearchSnippet/get.
type SearchSnippetGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// List contains the SearchSnippet objects.
	List []*SearchSnippet `json:"list"`

	// NotFound contains Email IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *SearchSnippetGetResponse) Name() string { return "SearchSnippet/get" }

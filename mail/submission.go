package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// EmailSubmission represents a JMAP EmailSubmission object (RFC 8621 Section 7).
type EmailSubmission struct {
	// ID is the server-assigned identifier for this submission.
	ID jmap.ID `json:"id,omitempty"`

	// IdentityID is the ID of the Identity used for sending.
	IdentityID jmap.ID `json:"identityId"`

	// EmailID is the ID of the Email being submitted.
	EmailID jmap.ID `json:"emailId"`

	// ThreadID is the thread ID of the submitted email.
	ThreadID *jmap.ID `json:"threadId,omitempty"`

	// Envelope overrides the SMTP envelope.
	Envelope *Envelope `json:"envelope,omitempty"`

	// SendAt is the date to send the email (for delayed sending).
	SendAt *string `json:"sendAt,omitempty"`

	// UndoStatus is the undo status: "pending", "final", or "canceled".
	UndoStatus *string `json:"undoStatus,omitempty"`

	// DeliveryStatus maps recipient email addresses to delivery statuses.
	DeliveryStatus map[string]*DeliveryStatus `json:"deliveryStatus,omitempty"`

	// DSNBlobIDs is a list of blob IDs for delivery status notifications.
	DSNBlobIDs []jmap.ID `json:"dsnBlobIds,omitempty"`

	// MDNBlobIDs is a list of blob IDs for message disposition notifications.
	MDNBlobIDs []jmap.ID `json:"mdnBlobIds,omitempty"`
}

// Envelope represents the SMTP envelope for a submission.
type Envelope struct {
	// MailFrom is the envelope sender address.
	MailFrom *EnvelopeAddress `json:"mailFrom"`

	// RcptTo is the list of envelope recipient addresses.
	RcptTo []*EnvelopeAddress `json:"rcptTo"`
}

// EnvelopeAddress represents an SMTP envelope address with parameters.
type EnvelopeAddress struct {
	// Email is the email address.
	Email string `json:"email"`

	// Parameters maps SMTP extension parameter names to values.
	Parameters map[string]*string `json:"parameters,omitempty"`
}

// DeliveryStatus represents the delivery status for a recipient.
type DeliveryStatus struct {
	// SMTPReply is the SMTP reply string.
	SMTPReply string `json:"smtpReply"`

	// Delivered is the delivery state: "queued", "yes", "no", or "unknown".
	Delivered string `json:"delivered"`

	// Displayed is the display state: "unknown" or "yes".
	Displayed string `json:"displayed"`
}

// EmailSubmissionFilter is a filter for EmailSubmission/query.
type EmailSubmissionFilter struct {
	// IdentityIDs filters by identity IDs.
	IdentityIDs []jmap.ID `json:"identityIds,omitempty"`

	// EmailIDs filters by email IDs.
	EmailIDs []jmap.ID `json:"emailIds,omitempty"`

	// ThreadIDs filters by thread IDs.
	ThreadIDs []jmap.ID `json:"threadIds,omitempty"`

	// UndoStatus filters by undo status.
	UndoStatus *string `json:"undoStatus,omitempty"`

	// Before filters submissions before this date (RFC 3339).
	Before *string `json:"before,omitempty"`

	// After filters submissions after this date (RFC 3339).
	After *string `json:"after,omitempty"`
}

// EmailSubmissionSort defines the sort order for EmailSubmission/query.
type EmailSubmissionSort struct {
	// Property is the EmailSubmission property to sort by.
	Property string `json:"property"`

	// IsAscending controls sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`
}

// EmailSubmissionGet is the EmailSubmission/get method (RFC 8621 Section 7.1).
type EmailSubmissionGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of EmailSubmission IDs to retrieve.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailSubmissionGet) Name() string { return "EmailSubmission/get" }

// Requires implements jmap.Method.
func (m *EmailSubmissionGet) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// EmailSubmissionGetResponse is the response to EmailSubmission/get.
type EmailSubmissionGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested EmailSubmission objects.
	List []*EmailSubmission `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *EmailSubmissionGetResponse) Name() string { return "EmailSubmission/get" }

// EmailSubmissionChanges is the EmailSubmission/changes method (RFC 8621 Section 7.2).
type EmailSubmissionChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state string from a previous response.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changed IDs to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailSubmissionChanges) Name() string { return "EmailSubmission/changes" }

// Requires implements jmap.Method.
func (m *EmailSubmissionChanges) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// EmailSubmissionChangesResponse is the response to EmailSubmission/changes.
type EmailSubmissionChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state string supplied by the client.
	OldState string `json:"oldState"`

	// NewState is the current state string after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates if there are more changes to fetch.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of submissions created since the old state.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of submissions updated since the old state.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of submissions destroyed since the old state.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *EmailSubmissionChangesResponse) Name() string { return "EmailSubmission/changes" }

// EmailSubmissionSet is the EmailSubmission/set method (RFC 8621 Section 7.3).
type EmailSubmissionSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to EmailSubmission objects to create.
	Create map[jmap.ID]*EmailSubmission `json:"create,omitempty"`

	// Update maps EmailSubmission IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of EmailSubmission IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`

	// OnSuccessUpdateEmail maps EmailSubmission creation/ID to Email
	// patch objects to apply on success.
	OnSuccessUpdateEmail map[jmap.ID]*jmap.Patch `json:"onSuccessUpdateEmail,omitempty"`

	// OnSuccessDestroyEmail is a list of Email IDs to destroy on
	// successful submission.
	OnSuccessDestroyEmail []jmap.ID `json:"onSuccessDestroyEmail,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailSubmissionSet) Name() string { return "EmailSubmission/set" }

// Requires implements jmap.Method.
func (m *EmailSubmissionSet) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// EmailSubmissionSetResponse is the response to EmailSubmission/set.
type EmailSubmissionSetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created EmailSubmission objects.
	Created map[jmap.ID]*EmailSubmission `json:"created,omitempty"`

	// Updated maps EmailSubmission IDs to updated EmailSubmission objects.
	Updated map[jmap.ID]*EmailSubmission `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed EmailSubmissions.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps EmailSubmission IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps EmailSubmission IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailSubmissionSetResponse) Name() string { return "EmailSubmission/set" }

// EmailSubmissionQuery is the EmailSubmission/query method (RFC 8621 Section 7.4).
type EmailSubmissionQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *EmailSubmissionFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*EmailSubmissionSort `json:"sort,omitempty"`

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
func (m *EmailSubmissionQuery) Name() string { return "EmailSubmission/query" }

// Requires implements jmap.Method.
func (m *EmailSubmissionQuery) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// EmailSubmissionQueryResponse is the response to EmailSubmission/query.
type EmailSubmissionQueryResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// QueryState is the current state of the query.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates if the server supports queryChanges.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result returned.
	Position uint64 `json:"position"`

	// IDs contains the IDs of the matching EmailSubmission objects.
	IDs []jmap.ID `json:"ids"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit that was applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailSubmissionQueryResponse) Name() string { return "EmailSubmission/query" }

// EmailSubmissionQueryChanges is the EmailSubmission/queryChanges method
// (RFC 8621 Section 7.5).
type EmailSubmissionQueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *EmailSubmissionFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*EmailSubmissionSort `json:"sort,omitempty"`

	// SinceQueryState is the query state from a previous query.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits changes to those up to and including this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailSubmissionQueryChanges) Name() string { return "EmailSubmission/queryChanges" }

// Requires implements jmap.Method.
func (m *EmailSubmissionQueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.SubmissionURI} }

// EmailSubmissionQueryChangesResponse is the response to
// EmailSubmission/queryChanges.
type EmailSubmissionQueryChangesResponse struct {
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
func (r *EmailSubmissionQueryChangesResponse) Name() string { return "EmailSubmission/queryChanges" }

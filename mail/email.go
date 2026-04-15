package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Email represents a JMAP Email object (RFC 8621 Section 4).
type Email struct {
	// ID is the server-assigned identifier for this email.
	ID jmap.ID `json:"id,omitempty"`

	// BlobID is the identifier for the raw RFC 5322 message blob.
	BlobID *jmap.ID `json:"blobId,omitempty"`

	// ThreadID is the ID of the thread this email belongs to.
	ThreadID *jmap.ID `json:"threadId,omitempty"`

	// MailboxIDs maps mailbox IDs to true for each mailbox containing
	// this email.
	MailboxIDs map[jmap.ID]bool `json:"mailboxIds,omitempty"`

	// Keywords maps keyword strings to true for each keyword set.
	Keywords map[string]bool `json:"keywords,omitempty"`

	// Size is the size of the raw RFC 5322 message in octets.
	Size uint64 `json:"size"`

	// ReceivedAt is the date the email was received (UTC, RFC 3339).
	ReceivedAt *string `json:"receivedAt,omitempty"`

	// MessageID is the value of the Message-ID header (RFC 5322).
	MessageID []string `json:"messageId,omitempty"`

	// InReplyTo is the value of the In-Reply-To header.
	InReplyTo []string `json:"inReplyTo,omitempty"`

	// References is the value of the References header.
	References []string `json:"references,omitempty"`

	// Sender is the parsed Sender header value.
	Sender []*EmailAddress `json:"sender,omitempty"`

	// From is the parsed From header value.
	From []*EmailAddress `json:"from,omitempty"`

	// To is the parsed To header value.
	To []*EmailAddress `json:"to,omitempty"`

	// CC is the parsed Cc header value.
	CC []*EmailAddress `json:"cc,omitempty"`

	// BCC is the parsed Bcc header value.
	BCC []*EmailAddress `json:"bcc,omitempty"`

	// ReplyTo is the parsed Reply-To header value.
	ReplyTo []*EmailAddress `json:"replyTo,omitempty"`

	// Subject is the value of the Subject header.
	Subject *string `json:"subject,omitempty"`

	// SentAt is the parsed Date header value (RFC 3339).
	SentAt *string `json:"sentAt,omitempty"`

	// HasAttachment indicates whether the email has attachments.
	HasAttachment bool `json:"hasAttachment,omitempty"`

	// Preview is a plain-text preview of the email body.
	Preview *string `json:"preview,omitempty"`

	// BodyStructure is the full MIME structure of the email.
	BodyStructure *EmailBodyPart `json:"bodyStructure,omitempty"`

	// BodyValues maps part IDs to body values when requested.
	BodyValues map[string]*EmailBodyValue `json:"bodyValues,omitempty"`

	// TextBody is the list of text body parts.
	TextBody []*EmailBodyPart `json:"textBody,omitempty"`

	// HTMLBody is the list of HTML body parts.
	HTMLBody []*EmailBodyPart `json:"htmlBody,omitempty"`

	// Attachments is the list of attachment body parts.
	Attachments []*EmailBodyPart `json:"attachments,omitempty"`

	// Headers is the list of parsed header fields.
	Headers []*EmailHeader `json:"headers,omitempty"`
}

// EmailAddress represents a parsed email address.
type EmailAddress struct {
	// Name is the display name, if present.
	Name *string `json:"name,omitempty"`

	// Email is the email address.
	Email string `json:"email"`
}

// EmailBodyPart represents a MIME body part of an email.
type EmailBodyPart struct {
	// PartID is the identifier for this part.
	PartID *string `json:"partId,omitempty"`

	// BlobID is the blob identifier for this part's content.
	BlobID *jmap.ID `json:"blobId,omitempty"`

	// Size is the size of this part in octets.
	Size *uint64 `json:"size,omitempty"`

	// Headers is the list of header fields for this part.
	Headers []*EmailHeader `json:"headers,omitempty"`

	// Name is the filename, if present.
	Name *string `json:"name,omitempty"`

	// Type is the media type, e.g. "text/plain".
	Type *string `json:"type,omitempty"`

	// Charset is the character set, e.g. "utf-8".
	Charset *string `json:"charset,omitempty"`

	// Disposition is the content disposition, e.g. "attachment".
	Disposition *string `json:"disposition,omitempty"`

	// CID is the Content-ID header value.
	CID *string `json:"cid,omitempty"`

	// Language is the list of Content-Language values.
	Language []string `json:"language,omitempty"`

	// Location is the Content-Location header value.
	Location *string `json:"location,omitempty"`

	// SubParts is the list of sub-parts for multipart types.
	SubParts []*EmailBodyPart `json:"subParts,omitempty"`
}

// EmailBodyValue represents the content of a body part.
type EmailBodyValue struct {
	// Value is the decoded body part content.
	Value string `json:"value"`

	// IsEncodingProblem indicates an encoding issue during decoding.
	IsEncodingProblem bool `json:"isEncodingProblem,omitempty"`

	// IsTruncated indicates the value was truncated.
	IsTruncated bool `json:"isTruncated,omitempty"`
}

// EmailHeader represents a parsed email header field.
type EmailHeader struct {
	// Name is the header field name.
	Name string `json:"name"`

	// Value is the header field value.
	Value string `json:"value"`
}

// EmailFilter is a filter for Email/query (RFC 8621 Section 4.4).
type EmailFilter struct {
	// InMailbox filters by mailbox membership.
	InMailbox *jmap.ID `json:"inMailbox,omitempty"`

	// InMailboxOtherThan filters by NOT being in these mailboxes.
	InMailboxOtherThan []jmap.ID `json:"inMailboxOtherThan,omitempty"`

	// Before filters emails received before this date (RFC 3339).
	Before *string `json:"before,omitempty"`

	// After filters emails received after this date (RFC 3339).
	After *string `json:"after,omitempty"`

	// MinSize filters emails with size >= this value.
	MinSize *uint64 `json:"minSize,omitempty"`

	// MaxSize filters emails with size < this value.
	MaxSize *uint64 `json:"maxSize,omitempty"`

	// AllInThreadHaveKeyword filters by all emails in thread having keyword.
	AllInThreadHaveKeyword *string `json:"allInThreadHaveKeyword,omitempty"`

	// SomeInThreadHaveKeyword filters by some email in thread having keyword.
	SomeInThreadHaveKeyword *string `json:"someInThreadHaveKeyword,omitempty"`

	// NoneInThreadHaveKeyword filters by no email in thread having keyword.
	NoneInThreadHaveKeyword *string `json:"noneInThreadHaveKeyword,omitempty"`

	// HasKeyword filters by keyword presence.
	HasKeyword *string `json:"hasKeyword,omitempty"`

	// NotKeyword filters by keyword absence.
	NotKeyword *string `json:"notKeyword,omitempty"`

	// HasAttachment filters by attachment presence.
	HasAttachment *bool `json:"hasAttachment,omitempty"`

	// Text searches all text fields.
	Text *string `json:"text,omitempty"`

	// From searches the From header.
	From *string `json:"from,omitempty"`

	// To searches the To header.
	To *string `json:"to,omitempty"`

	// Cc searches the Cc header.
	Cc *string `json:"cc,omitempty"`

	// Bcc searches the Bcc header.
	Bcc *string `json:"bcc,omitempty"`

	// Subject searches the Subject header.
	Subject *string `json:"subject,omitempty"`

	// Body searches the body content.
	Body *string `json:"body,omitempty"`

	// Header matches a specific header. The first element is the name,
	// the optional second element is the value to match.
	Header []string `json:"header,omitempty"`
}

// EmailSort defines the sort order for Email/query results.
type EmailSort struct {
	// Property is the Email property to sort by.
	Property string `json:"property"`

	// IsAscending controls sort direction. Default is true.
	IsAscending *bool `json:"isAscending,omitempty"`

	// Collation is the collation algorithm to use for string sorts.
	Collation *string `json:"collation,omitempty"`
}

// EmailImport describes an email to import via Email/import.
type EmailImport struct {
	// BlobID is the blob identifier of the RFC 5322 message to import.
	BlobID jmap.ID `json:"blobId"`

	// MailboxIDs maps mailbox IDs to true for the mailboxes to add the
	// email to.
	MailboxIDs map[jmap.ID]bool `json:"mailboxIds"`

	// Keywords maps keywords to true for keywords to set on the email.
	Keywords map[string]bool `json:"keywords,omitempty"`

	// ReceivedAt is the date to set as the received date (RFC 3339).
	ReceivedAt *string `json:"receivedAt,omitempty"`
}

// EmailGet is the Email/get method (RFC 8621 Section 4.1).
type EmailGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of Email IDs to retrieve.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include.
	Properties []string `json:"properties,omitempty"`

	// FetchTextBodyValues fetches text body values.
	FetchTextBodyValues bool `json:"fetchTextBodyValues,omitempty"`

	// FetchHTMLBodyValues fetches HTML body values.
	FetchHTMLBodyValues bool `json:"fetchHTMLBodyValues,omitempty"`

	// FetchAllBodyValues fetches all body values.
	FetchAllBodyValues bool `json:"fetchAllBodyValues,omitempty"`

	// MaxBodyValueBytes limits body value sizes.
	MaxBodyValueBytes uint64 `json:"maxBodyValueBytes,omitempty"`

	// BodyProperties lists properties to include for body parts.
	BodyProperties []string `json:"bodyProperties,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailGet) Name() string { return "Email/get" }

// Requires implements jmap.Method.
func (m *EmailGet) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailGetResponse is the response to Email/get.
type EmailGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested Email objects.
	List []*Email `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *EmailGetResponse) Name() string { return "Email/get" }

// EmailChanges is the Email/changes method (RFC 8621 Section 4.2).
type EmailChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// SinceState is the state string from a previous response.
	SinceState string `json:"sinceState"`

	// MaxChanges is the maximum number of changed IDs to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailChanges) Name() string { return "Email/changes" }

// Requires implements jmap.Method.
func (m *EmailChanges) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailChangesResponse is the response to Email/changes.
type EmailChangesResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state string supplied by the client.
	OldState string `json:"oldState"`

	// NewState is the current state string after the changes.
	NewState string `json:"newState"`

	// HasMoreChanges indicates if there are more changes to fetch.
	HasMoreChanges bool `json:"hasMoreChanges"`

	// Created contains IDs of emails created since the old state.
	Created []jmap.ID `json:"created"`

	// Updated contains IDs of emails updated since the old state.
	Updated []jmap.ID `json:"updated"`

	// Destroyed contains IDs of emails destroyed since the old state.
	Destroyed []jmap.ID `json:"destroyed"`
}

// Name implements jmap.MethodResponse.
func (r *EmailChangesResponse) Name() string { return "Email/changes" }

// EmailSet is the Email/set method (RFC 8621 Section 4.3).
type EmailSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Email objects to create.
	Create map[jmap.ID]*Email `json:"create,omitempty"`

	// Update maps Email IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Email IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailSet) Name() string { return "Email/set" }

// Requires implements jmap.Method.
func (m *EmailSet) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailSetResponse is the response to Email/set.
type EmailSetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Email objects.
	Created map[jmap.ID]*Email `json:"created,omitempty"`

	// Updated maps Email IDs to updated Email objects.
	Updated map[jmap.ID]*Email `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Emails.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Email IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Email IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailSetResponse) Name() string { return "Email/set" }

// EmailQuery is the Email/query method (RFC 8621 Section 4.4).
type EmailQuery struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *EmailFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*EmailSort `json:"sort,omitempty"`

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

	// CollapseThreads collapses results to one email per thread.
	CollapseThreads bool `json:"collapseThreads,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailQuery) Name() string { return "Email/query" }

// Requires implements jmap.Method.
func (m *EmailQuery) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailQueryResponse is the response to Email/query.
type EmailQueryResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// QueryState is the current state of the query.
	QueryState string `json:"queryState"`

	// CanCalculateChanges indicates if the server supports queryChanges.
	CanCalculateChanges bool `json:"canCalculateChanges"`

	// Position is the zero-based index of the first result returned.
	Position uint64 `json:"position"`

	// IDs contains the IDs of the matching Email objects.
	IDs []jmap.ID `json:"ids"`

	// Total is the total number of matching results, if requested.
	Total *uint64 `json:"total,omitempty"`

	// Limit is the limit that was applied to the query.
	Limit *uint64 `json:"limit,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailQueryResponse) Name() string { return "Email/query" }

// EmailQueryChanges is the Email/queryChanges method (RFC 8621 Section 4.5).
type EmailQueryChanges struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// Filter specifies conditions for the query.
	Filter *EmailFilter `json:"filter,omitempty"`

	// Sort specifies the sort order for results.
	Sort []*EmailSort `json:"sort,omitempty"`

	// SinceQueryState is the query state from a previous Email/query.
	SinceQueryState string `json:"sinceQueryState"`

	// MaxChanges is the maximum number of changes to return.
	MaxChanges *uint64 `json:"maxChanges,omitempty"`

	// UpToID limits changes to those up to and including this ID.
	UpToID *jmap.ID `json:"upToId,omitempty"`

	// CalculateTotal requests the server include a total count.
	CalculateTotal bool `json:"calculateTotal,omitempty"`

	// CollapseThreads collapses results to one email per thread.
	CollapseThreads bool `json:"collapseThreads,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailQueryChanges) Name() string { return "Email/queryChanges" }

// Requires implements jmap.Method.
func (m *EmailQueryChanges) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailQueryChangesResponse is the response to Email/queryChanges.
type EmailQueryChangesResponse struct {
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
func (r *EmailQueryChangesResponse) Name() string { return "Email/queryChanges" }

// EmailCopy is the Email/copy method (RFC 8621 Section 4.7).
type EmailCopy struct {
	// FromAccountID is the source account.
	FromAccountID jmap.ID `json:"fromAccountId"`

	// IfFromInState only copies if the source account state matches.
	IfFromInState *string `json:"ifFromInState,omitempty"`

	// AccountID is the destination account.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only copies if the destination account state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Email objects describing the copy.
	Create map[jmap.ID]*Email `json:"create,omitempty"`

	// OnSuccessDestroyOriginal destroys the original after a successful copy.
	OnSuccessDestroyOriginal *bool `json:"onSuccessDestroyOriginal,omitempty"`

	// DestroyFromIfInState only destroys the original if the source state
	// matches.
	DestroyFromIfInState *string `json:"destroyFromIfInState,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailCopy) Name() string { return "Email/copy" }

// Requires implements jmap.Method.
func (m *EmailCopy) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailCopyResponse is the response to Email/copy.
type EmailCopyResponse struct {
	// FromAccountID is the source account.
	FromAccountID jmap.ID `json:"fromAccountId"`

	// AccountID is the destination account.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state of the destination account before the copy.
	OldState string `json:"oldState"`

	// NewState is the state of the destination account after the copy.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Email objects.
	Created map[jmap.ID]*Email `json:"created,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailCopyResponse) Name() string { return "Email/copy" }

// EmailImportRequest is the Email/import method (RFC 8621 Section 4.8).
type EmailImportRequest struct {
	// AccountID is the account to import into.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only imports if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Emails maps creation IDs to EmailImport objects.
	Emails map[jmap.ID]*EmailImport `json:"emails"`
}

// Name implements jmap.Method.
func (m *EmailImportRequest) Name() string { return "Email/import" }

// Requires implements jmap.Method.
func (m *EmailImportRequest) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailImportResponse is the response to Email/import.
type EmailImportResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the import.
	OldState string `json:"oldState"`

	// NewState is the state after the import.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Email objects.
	Created map[jmap.ID]*Email `json:"created,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailImportResponse) Name() string { return "Email/import" }

// EmailParse is the Email/parse method (RFC 8621 Section 4.9).
type EmailParse struct {
	// AccountID is the account to use for parsing.
	AccountID jmap.ID `json:"accountId"`

	// BlobIDs is the list of blob IDs to parse as RFC 5322 messages.
	BlobIDs []jmap.ID `json:"blobIds"`

	// Properties lists the Email properties to return.
	Properties []string `json:"properties,omitempty"`

	// FetchTextBodyValues fetches text body values.
	FetchTextBodyValues bool `json:"fetchTextBodyValues,omitempty"`

	// FetchHTMLBodyValues fetches HTML body values.
	FetchHTMLBodyValues bool `json:"fetchHTMLBodyValues,omitempty"`

	// FetchAllBodyValues fetches all body values.
	FetchAllBodyValues bool `json:"fetchAllBodyValues,omitempty"`

	// MaxBodyValueBytes limits body value sizes.
	MaxBodyValueBytes uint64 `json:"maxBodyValueBytes,omitempty"`
}

// Name implements jmap.Method.
func (m *EmailParse) Name() string { return "Email/parse" }

// Requires implements jmap.Method.
func (m *EmailParse) Requires() []jmap.URI { return []jmap.URI{jmap.MailURI} }

// EmailParseResponse is the response to Email/parse.
type EmailParseResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// Parsed maps blob IDs to parsed Email objects.
	Parsed map[jmap.ID]*Email `json:"parsed,omitempty"`

	// NotParsable contains blob IDs that could not be parsed.
	NotParsable []jmap.ID `json:"notParsable,omitempty"`

	// NotFound contains blob IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *EmailParseResponse) Name() string { return "Email/parse" }

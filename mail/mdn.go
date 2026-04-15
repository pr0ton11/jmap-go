package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// MDN represents a Message Disposition Notification (RFC 9007 Section 3).
type MDN struct {
	// ForEmailID is the Email ID this MDN is for.
	ForEmailID jmap.ID `json:"forEmailId"`

	// Subject is the subject of the MDN message.
	Subject *string `json:"subject,omitempty"`

	// TextBody is the human-readable part of the MDN.
	TextBody *string `json:"textBody,omitempty"`

	// IncludeOriginalMessage includes the original message in the MDN.
	IncludeOriginalMessage bool `json:"includeOriginalMessage,omitempty"`

	// OriginalRecipient is the original recipient of the message.
	OriginalRecipient *string `json:"originalRecipient,omitempty"`

	// OriginalMessageID is the Message-ID of the original message.
	OriginalMessageID *string `json:"originalMessageId,omitempty"`

	// ReportingUA is the reporting user agent string.
	// BUG FIX: JSON tag MUST be "reportingUA" (not "reportinUA").
	ReportingUA *string `json:"reportingUA,omitempty"`

	// MDNGateway is the MDN gateway.
	MDNGateway *string `json:"mdnGateway,omitempty"`

	// DispositionType is the disposition type: "deleted", "dispatched",
	// "displayed", "processed".
	DispositionType string `json:"dispositionType"`

	// DispositionSendingMode is the sending mode: "MDN-sent-manually"
	// or "MDN-sent-automatically".
	DispositionSendingMode *string `json:"dispositionSendingMode,omitempty"`

	// DispositionDisplayMode is the display mode:
	// "MDN-displayed-manually" or "MDN-displayed-automatically".
	DispositionDisplayMode *string `json:"dispositionDisplayMode,omitempty"`

	// FinalRecipient is the final recipient of the original message.
	FinalRecipient *string `json:"finalRecipient,omitempty"`

	// Error contains error messages from the MDN.
	Error []string `json:"error,omitempty"`

	// ExtensionFields contains additional MDN fields.
	ExtensionFields map[string]string `json:"extensionFields,omitempty"`
}

// MDNSend is the MDN/send method (RFC 9007 Section 4).
type MDNSend struct {
	// AccountID is the account to use.
	AccountID jmap.ID `json:"accountId"`

	// IdentityID is the Identity to use for sending.
	IdentityID jmap.ID `json:"identityId"`

	// Send maps creation IDs to MDN objects to send.
	Send map[jmap.ID]*MDN `json:"send"`
}

// Name implements jmap.Method.
func (m *MDNSend) Name() string { return "MDN/send" }

// Requires implements jmap.Method.
func (m *MDNSend) Requires() []jmap.URI { return []jmap.URI{jmap.MDNURI} }

// MDNSendResponse is the response to MDN/send.
type MDNSendResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// Sent maps creation IDs to sent MDN objects.
	Sent map[jmap.ID]*MDN `json:"sent,omitempty"`

	// NotSent maps creation IDs to errors.
	NotSent map[jmap.ID]*jmap.SetError `json:"notSent,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *MDNSendResponse) Name() string { return "MDN/send" }

// MDNParse is the MDN/parse method (RFC 9007 Section 5).
type MDNParse struct {
	// AccountID is the account to use for parsing.
	AccountID jmap.ID `json:"accountId"`

	// BlobIDs is the list of blob IDs to parse as MDNs.
	BlobIDs []jmap.ID `json:"blobIds"`
}

// Name implements jmap.Method.
func (m *MDNParse) Name() string { return "MDN/parse" }

// Requires implements jmap.Method.
func (m *MDNParse) Requires() []jmap.URI { return []jmap.URI{jmap.MDNURI} }

// MDNParseResponse is the response to MDN/parse.
type MDNParseResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// Parsed maps blob IDs to parsed MDN objects.
	Parsed map[jmap.ID]*MDN `json:"parsed,omitempty"`

	// NotParsable contains blob IDs that could not be parsed.
	NotParsable []jmap.ID `json:"notParsable,omitempty"`

	// NotFound contains blob IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *MDNParseResponse) Name() string { return "MDN/parse" }

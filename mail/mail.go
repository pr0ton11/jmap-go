// Package mail implements JMAP Mail (RFC 8621), JMAP MDN (RFC 9007),
// and JMAP S/MIME Verification (RFC 9219).
package mail

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Capability represents the urn:ietf:params:jmap:mail capability
// (RFC 8621 Section 2).
type Capability struct {
	// MaxMailboxesPerEmail is the maximum number of mailboxes an email
	// may belong to. Nil means no limit.
	MaxMailboxesPerEmail *uint64 `json:"maxMailboxesPerEmail,omitempty"`

	// MaxMailboxDepth is the maximum depth of the mailbox hierarchy.
	// Nil means no limit.
	MaxMailboxDepth *uint64 `json:"maxMailboxDepth,omitempty"`

	// MaxSizeMailboxName is the maximum length of a mailbox name in octets.
	MaxSizeMailboxName uint64 `json:"maxSizeMailboxName"`

	// MaxSizeAttachmentsPerEmail is the maximum total size of attachments
	// per email in octets.
	MaxSizeAttachmentsPerEmail uint64 `json:"maxSizeAttachmentsPerEmail"`

	// EmailQuerySortOptions lists the supported sort properties for
	// Email/query.
	EmailQuerySortOptions []string `json:"emailQuerySortOptions"`

	// MayCreateTopLevelMailbox indicates whether the user may create
	// a mailbox at the top level.
	MayCreateTopLevelMailbox bool `json:"mayCreateTopLevelMailbox"`
}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return jmap.MailURI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// SubmissionCapability represents the urn:ietf:params:jmap:submission
// capability (RFC 8621 Section 7).
type SubmissionCapability struct {
	// MaxDelayedSend is the maximum number of seconds a submission
	// may be delayed.
	MaxDelayedSend uint64 `json:"maxDelayedSend"`

	// SubmissionExtensions maps SMTP extension names to supported
	// parameter values.
	SubmissionExtensions map[string][]string `json:"submissionExtensions"`
}

// URI implements jmap.Capability.
func (c *SubmissionCapability) URI() jmap.URI { return jmap.SubmissionURI }

// New implements jmap.Capability.
func (c *SubmissionCapability) New() jmap.Capability { return &SubmissionCapability{} }

// VacationResponseCapability represents the
// urn:ietf:params:jmap:vacationresponse capability (RFC 8621 Section 8).
type VacationResponseCapability struct{}

// URI implements jmap.Capability.
func (c *VacationResponseCapability) URI() jmap.URI { return jmap.VacationResponseURI }

// New implements jmap.Capability.
func (c *VacationResponseCapability) New() jmap.Capability { return &VacationResponseCapability{} }

// MDNCapability represents the urn:ietf:params:jmap:mdn capability
// (RFC 9007 Section 2).
type MDNCapability struct{}

// URI implements jmap.Capability.
func (c *MDNCapability) URI() jmap.URI { return jmap.MDNURI }

// New implements jmap.Capability.
func (c *MDNCapability) New() jmap.Capability { return &MDNCapability{} }

// SMIMECapability represents the urn:ietf:params:jmap:smimeverify capability
// (RFC 9219 Section 2).
type SMIMECapability struct{}

// URI implements jmap.Capability.
func (c *SMIMECapability) URI() jmap.URI { return jmap.SMIMEURI }

// New implements jmap.Capability.
func (c *SMIMECapability) New() jmap.Capability { return &SMIMECapability{} }

// Register registers all mail capabilities and methods with the jmap package.
// Must be called before using mail types.
func Register() {
	// Capabilities
	jmap.RegisterCapability(&Capability{})
	jmap.RegisterCapability(&SubmissionCapability{})
	jmap.RegisterCapability(&VacationResponseCapability{})
	jmap.RegisterCapability(&MDNCapability{})
	jmap.RegisterCapability(&SMIMECapability{})

	// Mailbox methods
	jmap.RegisterMethod("Mailbox/get", func() jmap.MethodResponse { return &MailboxGetResponse{} })
	jmap.RegisterMethod("Mailbox/changes", func() jmap.MethodResponse { return &MailboxChangesResponse{} })
	jmap.RegisterMethod("Mailbox/set", func() jmap.MethodResponse { return &MailboxSetResponse{} })
	jmap.RegisterMethod("Mailbox/query", func() jmap.MethodResponse { return &MailboxQueryResponse{} })
	jmap.RegisterMethod("Mailbox/queryChanges", func() jmap.MethodResponse { return &MailboxQueryChangesResponse{} })

	// Email methods
	jmap.RegisterMethod("Email/get", func() jmap.MethodResponse { return &EmailGetResponse{} })
	jmap.RegisterMethod("Email/changes", func() jmap.MethodResponse { return &EmailChangesResponse{} })
	jmap.RegisterMethod("Email/set", func() jmap.MethodResponse { return &EmailSetResponse{} })
	jmap.RegisterMethod("Email/query", func() jmap.MethodResponse { return &EmailQueryResponse{} })
	jmap.RegisterMethod("Email/queryChanges", func() jmap.MethodResponse { return &EmailQueryChangesResponse{} })
	jmap.RegisterMethod("Email/copy", func() jmap.MethodResponse { return &EmailCopyResponse{} })
	jmap.RegisterMethod("Email/import", func() jmap.MethodResponse { return &EmailImportResponse{} })
	jmap.RegisterMethod("Email/parse", func() jmap.MethodResponse { return &EmailParseResponse{} })

	// Thread methods
	jmap.RegisterMethod("Thread/get", func() jmap.MethodResponse { return &ThreadGetResponse{} })
	jmap.RegisterMethod("Thread/changes", func() jmap.MethodResponse { return &ThreadChangesResponse{} })

	// Identity methods
	jmap.RegisterMethod("Identity/get", func() jmap.MethodResponse { return &IdentityGetResponse{} })
	jmap.RegisterMethod("Identity/changes", func() jmap.MethodResponse { return &IdentityChangesResponse{} })
	jmap.RegisterMethod("Identity/set", func() jmap.MethodResponse { return &IdentitySetResponse{} })

	// EmailSubmission methods
	jmap.RegisterMethod("EmailSubmission/get", func() jmap.MethodResponse { return &EmailSubmissionGetResponse{} })
	jmap.RegisterMethod("EmailSubmission/changes", func() jmap.MethodResponse { return &EmailSubmissionChangesResponse{} })
	jmap.RegisterMethod("EmailSubmission/set", func() jmap.MethodResponse { return &EmailSubmissionSetResponse{} })
	jmap.RegisterMethod("EmailSubmission/query", func() jmap.MethodResponse { return &EmailSubmissionQueryResponse{} })
	jmap.RegisterMethod("EmailSubmission/queryChanges", func() jmap.MethodResponse { return &EmailSubmissionQueryChangesResponse{} })

	// SearchSnippet method
	jmap.RegisterMethod("SearchSnippet/get", func() jmap.MethodResponse { return &SearchSnippetGetResponse{} })

	// VacationResponse methods
	jmap.RegisterMethod("VacationResponse/get", func() jmap.MethodResponse { return &VacationResponseGetResponse{} })
	jmap.RegisterMethod("VacationResponse/set", func() jmap.MethodResponse { return &VacationResponseSetResponse{} })

	// MDN methods
	jmap.RegisterMethod("MDN/send", func() jmap.MethodResponse { return &MDNSendResponse{} })
	jmap.RegisterMethod("MDN/parse", func() jmap.MethodResponse { return &MDNParseResponse{} })
}

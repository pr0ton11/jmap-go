package sieve

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ScriptValidate is the SieveScript/validate method (RFC 9661 Section 4).
type ScriptValidate struct {
	// AccountID is the account to validate against.
	AccountID jmap.ID `json:"accountId"`

	// BlobID is the identifier for the blob containing the script to validate.
	BlobID jmap.ID `json:"blobId"`
}

// Name implements jmap.Method.
func (m *ScriptValidate) Name() string { return "SieveScript/validate" }

// Requires implements jmap.Method.
func (m *ScriptValidate) Requires() []jmap.URI { return []jmap.URI{jmap.SieveURI} }

// ScriptValidateResponse is the response to SieveScript/validate.
type ScriptValidateResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// Error is nil if the script is valid, or a SetError describing the problem.
	Error *jmap.SetError `json:"error"`
}

// Name implements jmap.MethodResponse.
func (r *ScriptValidateResponse) Name() string { return "SieveScript/validate" }

// Package jmap implements the JMAP Core protocol as defined in RFC 8620,
// along with all JMAP extension specifications.
package jmap

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// URI is an identifier of a capability, e.g. "urn:ietf:params:jmap:core".
type URI string

// Common JMAP capability URIs.
const (
	// CoreURI is the core JMAP capability required by all requests.
	CoreURI URI = "urn:ietf:params:jmap:core"

	// MailURI is the JMAP Mail capability (RFC 8621).
	MailURI URI = "urn:ietf:params:jmap:mail"

	// SubmissionURI is the JMAP Email Submission capability (RFC 8621).
	SubmissionURI URI = "urn:ietf:params:jmap:submission"

	// VacationResponseURI is the JMAP VacationResponse capability (RFC 8621).
	VacationResponseURI URI = "urn:ietf:params:jmap:vacationresponse"

	// ContactsURI is the JMAP Contacts capability (RFC 9610).
	ContactsURI URI = "urn:ietf:params:jmap:contacts"

	// CalendarsURI is the JMAP Calendars capability.
	CalendarsURI URI = "urn:ietf:params:jmap:calendars"

	// WebSocketURI is the JMAP WebSocket capability (RFC 8887).
	WebSocketURI URI = "urn:ietf:params:jmap:websocket"

	// BlobURI is the JMAP Blob Management capability (RFC 9404).
	BlobURI URI = "urn:ietf:params:jmap:blob"

	// QuotaURI is the JMAP Quotas capability (RFC 9425).
	QuotaURI URI = "urn:ietf:params:jmap:quota"

	// SieveURI is the JMAP Sieve Scripts capability (RFC 9661).
	SieveURI URI = "urn:ietf:params:jmap:sieve"

	// SharingURI is the JMAP Sharing capability (RFC 9670).
	SharingURI URI = "urn:ietf:params:jmap:principals"

	// ShareNotificationURI is the JMAP Share Notification capability (RFC 9670).
	ShareNotificationURI URI = "urn:ietf:params:jmap:principals:owner"

	// MDNURI is the JMAP MDN capability (RFC 9007).
	MDNURI URI = "urn:ietf:params:jmap:mdn"

	// SMIMEURI is the JMAP S/MIME capability (RFC 9219).
	SMIMEURI URI = "urn:ietf:params:jmap:smimeverify"

	// VAPIDURI is the JMAP VAPID push capability (RFC 9749).
	VAPIDURI URI = "urn:ietf:params:jmap:vapid"
)

// ID is a unique identifier assigned by the server. It MUST be between 1 and
// 255 characters and contain only ASCII alphanumeric, hyphen, or underscore.
type ID string

var idRegexp = regexp.MustCompile(`^[A-Za-z0-9\-_]+$`)

// Valid checks whether the ID conforms to the JMAP specification:
// 1-255 characters, matching [A-Za-z0-9\-_]+.
func (id ID) Valid() (bool, error) {
	s := string(id)
	if len(s) < 1 {
		return false, fmt.Errorf("invalid ID: too short")
	}
	if len(s) > 255 {
		return false, fmt.Errorf("invalid ID: too long (max 255)")
	}
	if !idRegexp.MatchString(s) {
		return false, fmt.Errorf("invalid ID: contains invalid characters")
	}
	return true, nil
}

// MarshalJSON validates the ID before marshalling.
func (id ID) MarshalJSON() ([]byte, error) {
	if _, err := id.Valid(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(string(id))
	if err != nil {
		return nil, fmt.Errorf("marshal ID: %w", err)
	}

	return data, nil
}

// Patch is a JMAP PatchObject used in /set update calls. Keys are JSON
// Pointer paths (RFC 6901), values are the values to set at those paths.
type Patch map[string]any

// Operator is used in FilterOperator objects. Must be "AND", "OR", or "NOT".
type Operator string

const (
	// OperatorAND requires all conditions to match.
	OperatorAND Operator = "AND"

	// OperatorOR requires at least one condition to match.
	OperatorOR Operator = "OR"

	// OperatorNOT requires none of the conditions to match.
	OperatorNOT Operator = "NOT"
)

// AddedItem represents an item added to query results, returned by
// /queryChanges methods.
type AddedItem struct {
	ID    ID     `json:"id"`
	Index uint64 `json:"index"`
}

// ResultReference is a back-reference to a previous method call's result,
// used for chaining method calls within a single request.
type ResultReference struct {
	// ResultOf is the method call ID of the previous invocation.
	ResultOf string `json:"resultOf"`

	// Name is the required name of the response to that method call.
	Name string `json:"name"`

	// Path is a JSON Pointer (RFC 6901) into the response arguments,
	// with support for * to map through arrays.
	Path string `json:"path"`
}

// CollationAlgo represents a collation algorithm identifier.
type CollationAlgo string

const (
	// ASCIINumeric is the i;ascii-numeric collation (RFC 4790).
	ASCIINumeric CollationAlgo = "i;ascii-numeric"

	// ASCIICasemap is the i;ascii-casemap collation (RFC 4790).
	ASCIICasemap CollationAlgo = "i;ascii-casemap"

	// UnicodeCasemap is the i;unicode-casemap collation (RFC 5051).
	UnicodeCasemap CollationAlgo = "i;unicode-casemap"
)

// UploadResponse is returned by the server after a successful blob upload.
type UploadResponse struct {
	// AccountID is the account used for the upload.
	AccountID ID `json:"accountId"`

	// BlobID is the identifier for the uploaded binary data.
	BlobID ID `json:"blobId"`

	// Type is the media type of the uploaded file.
	Type string `json:"type"`

	// Size is the size of the uploaded file in octets.
	Size uint64 `json:"size"`
}

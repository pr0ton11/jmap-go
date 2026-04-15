package jmap

import (
	"encoding/json"
	"fmt"
)

// Session represents the JMAP Session Resource (RFC 8620 Section 2).
// It is retrieved via GET on the session endpoint and describes the
// server's capabilities, accounts, and API URLs.
type Session struct {
	// Capabilities maps capability URIs to their typed configuration.
	// Populated during JSON unmarshalling from RawCapabilities.
	Capabilities map[URI]Capability `json:"-"`

	// RawCapabilities holds the unparsed JSON for each capability.
	RawCapabilities map[URI]json.RawMessage `json:"capabilities"`

	// Accounts maps account IDs to Account objects.
	Accounts map[ID]Account `json:"accounts"`

	// PrimaryAccounts maps capability URIs to the primary account ID
	// for that capability.
	PrimaryAccounts map[URI]ID `json:"primaryAccounts"`

	// Username is the username associated with the authenticated credentials.
	Username string `json:"username"`

	// APIURL is the URL to use for JMAP API requests.
	APIURL string `json:"apiUrl"`

	// DownloadURL is the URL template for downloading blobs.
	DownloadURL string `json:"downloadUrl"`

	// UploadURL is the URL template for uploading blobs.
	UploadURL string `json:"uploadUrl"`

	// EventSourceURL is the URL for Server-Sent Events push.
	EventSourceURL string `json:"eventSourceUrl"`

	// State is a string representing the current state of this Session.
	State string `json:"state"`
}

// session is an alias to break the UnmarshalJSON recursion.
type session Session

// UnmarshalJSON decodes the Session and resolves registered capabilities.
func (s *Session) UnmarshalJSON(data []byte) error {
	raw := (*session)(s)
	if err := json.Unmarshal(data, raw); err != nil {
		return fmt.Errorf("unmarshal session: %w", err)
	}

	caps, err := unmarshalCapabilities(s.RawCapabilities)
	if err != nil {
		return err
	}
	s.Capabilities = caps

	return nil
}

package jmap

import (
	"encoding/json"
	"fmt"
)

// Account represents a JMAP account (RFC 8620 Section 1.6.2).
// An account is a collection of data the authenticated user has access to.
type Account struct {
	// Name is a user-friendly string for presenting this account,
	// e.g. the email address of the account owner.
	Name string `json:"name"`

	// IsPersonal is true if this account belongs to the authenticated user.
	IsPersonal bool `json:"isPersonal"`

	// IsReadOnly is true if the account is read-only.
	IsReadOnly bool `json:"isReadOnly"`

	// Capabilities maps capability URIs to their typed per-account config.
	// Populated during JSON unmarshalling from RawCapabilities.
	Capabilities map[URI]Capability `json:"-"`

	// RawCapabilities holds the unparsed JSON for each account capability.
	RawCapabilities map[URI]json.RawMessage `json:"accountCapabilities"`
}

// account is an alias to break the UnmarshalJSON recursion.
type account Account

// UnmarshalJSON decodes the Account and resolves registered capabilities.
func (a *Account) UnmarshalJSON(data []byte) error {
	raw := (*account)(a)
	if err := json.Unmarshal(data, raw); err != nil {
		return fmt.Errorf("unmarshal account: %w", err)
	}

	caps, err := unmarshalCapabilities(a.RawCapabilities)
	if err != nil {
		return err
	}
	a.Capabilities = caps

	return nil
}

package mail

import (
	"encoding/json"
	"fmt"

	jmap "github.com/pr0ton11/jmap-go"
)

// VacationResponse represents a JMAP VacationResponse object
// (RFC 8621 Section 8).
type VacationResponse struct {
	// ID is the singleton ID, always "singleton".
	ID jmap.ID `json:"id,omitempty"`

	// IsEnabled indicates whether the vacation response is active.
	IsEnabled bool `json:"isEnabled"`

	// FromDate is the start date for the vacation response (RFC 3339).
	FromDate *string `json:"fromDate"`

	// ToDate is the end date for the vacation response (RFC 3339).
	ToDate *string `json:"toDate"`

	// Subject is the subject of the vacation response.
	Subject *string `json:"subject"`

	// TextBody is the plain-text body of the vacation response.
	TextBody *string `json:"textBody"`

	// HTMLBody is the HTML body of the vacation response.
	HTMLBody *string `json:"htmlBody"`

	// IsActivated indicates the server is currently sending
	// vacation responses.
	IsActivated bool `json:"isActivated,omitempty"`
}

// MarshalJSON implements json.Marshaler for VacationResponse.
// BUG FIX: This method MUST be named MarshalJSON (not MarshalJson).
// It ensures null fields are explicitly included rather than omitted.
func (v *VacationResponse) MarshalJSON() ([]byte, error) {
	type Alias VacationResponse

	data, err := json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(v),
	})
	if err != nil {
		return nil, fmt.Errorf("marshal vacation response: %w", err)
	}

	return data, nil
}

// VacationResponseGet is the VacationResponse/get method
// (RFC 8621 Section 8.1).
type VacationResponseGet struct {
	// AccountID is the account to query.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of VacationResponse IDs to retrieve.
	IDs []jmap.ID `json:"ids,omitempty"`

	// Properties lists the properties to include.
	Properties []string `json:"properties,omitempty"`
}

// Name implements jmap.Method.
func (m *VacationResponseGet) Name() string { return "VacationResponse/get" }

// Requires implements jmap.Method.
func (m *VacationResponseGet) Requires() []jmap.URI { return []jmap.URI{jmap.VacationResponseURI} }

// VacationResponseGetResponse is the response to VacationResponse/get.
type VacationResponseGetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// State is the current state string for this data type.
	State string `json:"state"`

	// List contains the requested VacationResponse objects.
	List []*VacationResponse `json:"list"`

	// NotFound contains IDs that were not found.
	NotFound []jmap.ID `json:"notFound"`
}

// Name implements jmap.MethodResponse.
func (r *VacationResponseGetResponse) Name() string { return "VacationResponse/get" }

// VacationResponseSet is the VacationResponse/set method
// (RFC 8621 Section 8.2).
type VacationResponseSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Update maps VacationResponse IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`
}

// Name implements jmap.Method.
func (m *VacationResponseSet) Name() string { return "VacationResponse/set" }

// Requires implements jmap.Method.
func (m *VacationResponseSet) Requires() []jmap.URI { return []jmap.URI{jmap.VacationResponseURI} }

// VacationResponseSetResponse is the response to VacationResponse/set.
type VacationResponseSetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Updated maps VacationResponse IDs to updated objects.
	Updated map[jmap.ID]*VacationResponse `json:"updated,omitempty"`

	// NotUpdated maps VacationResponse IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *VacationResponseSetResponse) Name() string { return "VacationResponse/set" }

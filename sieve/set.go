package sieve

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// ScriptSet is the Script/set method (RFC 9661 Section 4).
type ScriptSet struct {
	// AccountID is the account to modify.
	AccountID jmap.ID `json:"accountId"`

	// IfInState only applies changes if the current state matches.
	IfInState *string `json:"ifInState,omitempty"`

	// Create maps creation IDs to Script objects to create.
	Create map[jmap.ID]*Script `json:"create,omitempty"`

	// Update maps Script IDs to patch objects.
	Update map[jmap.ID]*jmap.Patch `json:"update,omitempty"`

	// Destroy is a list of Script IDs to destroy.
	Destroy []jmap.ID `json:"destroy,omitempty"`

	// OnSuccessActivateScript is the ID of the script to activate after
	// a successful set operation. Use the creation ID prefixed with "#"
	// to reference a newly created script. If nil, no activation change
	// is made.
	OnSuccessActivateScript *jmap.ID `json:"onSuccessActivateScript,omitempty"`
}

// Name implements jmap.Method.
func (m *ScriptSet) Name() string { return "SieveScript/set" }

// Requires implements jmap.Method.
func (m *ScriptSet) Requires() []jmap.URI { return []jmap.URI{jmap.SieveURI} }

// ScriptSetResponse is the response to Script/set.
type ScriptSetResponse struct {
	// AccountID is the account this response is for.
	AccountID jmap.ID `json:"accountId"`

	// OldState is the state before the changes.
	OldState string `json:"oldState"`

	// NewState is the state after the changes.
	NewState string `json:"newState"`

	// Created maps creation IDs to created Script objects.
	Created map[jmap.ID]*Script `json:"created,omitempty"`

	// Updated maps Script IDs to updated Script objects.
	Updated map[jmap.ID]*Script `json:"updated,omitempty"`

	// Destroyed contains IDs of destroyed Scripts.
	Destroyed []jmap.ID `json:"destroyed,omitempty"`

	// NotCreated maps creation IDs to errors.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`

	// NotUpdated maps Script IDs to errors.
	NotUpdated map[jmap.ID]*jmap.SetError `json:"notUpdated,omitempty"`

	// NotDestroyed maps Script IDs to errors.
	NotDestroyed map[jmap.ID]*jmap.SetError `json:"notDestroyed,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *ScriptSetResponse) Name() string { return "SieveScript/set" }

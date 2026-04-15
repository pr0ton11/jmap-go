package blob

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Get is the Blob/get method (RFC 9404 Section 4.2).
type Get struct {
	// AccountID is the account to retrieve blobs from.
	AccountID jmap.ID `json:"accountId"`

	// IDs is the list of blob identifiers to retrieve.
	IDs []jmap.ID `json:"ids"`

	// Properties lists the properties to return for each blob.
	Properties []string `json:"properties,omitempty"`

	// Offset is the byte offset to start reading from.
	Offset *uint64 `json:"offset,omitempty"`

	// Length is the number of bytes to return.
	Length *uint64 `json:"length,omitempty"`

	// DigestAlgorithm is the digest algorithm to use for computing a
	// digest of the blob data.
	DigestAlgorithm *string `json:"digestAlgorithm,omitempty"`
}

// Name implements jmap.Method.
func (m *Get) Name() string { return "Blob/get" }

// Requires implements jmap.Method.
func (m *Get) Requires() []jmap.URI { return []jmap.URI{jmap.BlobURI} }

// GetResponse is the response to Blob/get (RFC 9404 Section 4.2).
type GetResponse struct {
	// AccountID is the account the blobs were retrieved from.
	AccountID jmap.ID `json:"accountId"`

	// List contains the data for each found blob.
	List []*Data `json:"list,omitempty"`

	// NotFound lists blob IDs that were not found.
	NotFound []jmap.ID `json:"notFound,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *GetResponse) Name() string { return "Blob/get" }

package blob

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Upload is the Blob/upload method (RFC 9404 Section 4.1).
type Upload struct {
	// AccountID is the account to upload the blob to.
	AccountID jmap.ID `json:"accountId"`

	// Create maps creation IDs to DataSourceObjects describing the blobs
	// to create.
	Create map[jmap.ID]*DataSourceObject `json:"create"`
}

// Name implements jmap.Method.
func (m *Upload) Name() string { return "Blob/upload" }

// Requires implements jmap.Method.
func (m *Upload) Requires() []jmap.URI { return []jmap.URI{jmap.BlobURI} }

// UploadResponse is the response to Blob/upload (RFC 9404 Section 4.1).
type UploadResponse struct {
	// AccountID is the account the blobs were created in.
	AccountID jmap.ID `json:"accountId"`

	// Created maps creation IDs to the successfully created Info.
	Created map[jmap.ID]*Info `json:"created,omitempty"`

	// NotCreated maps creation IDs to SetErrors for failed creations.
	NotCreated map[jmap.ID]*jmap.SetError `json:"notCreated,omitempty"`
}

// Name implements jmap.MethodResponse.
func (r *UploadResponse) Name() string { return "Blob/upload" }

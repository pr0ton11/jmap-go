// Package blob implements JMAP Blob Management (RFC 9404).
package blob

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Capability represents the urn:ietf:params:jmap:blob capability
// (RFC 9404 Section 3).
type Capability struct {
	// MaxSizeBlobSet is the maximum total size of a Blob/upload request.
	MaxSizeBlobSet uint64 `json:"maxSizeBlobSet"`

	// MaxDataSources is the maximum number of DataSourceObjects in a
	// single create.
	MaxDataSources uint64 `json:"maxDataSources"`

	// SupportedTypeNames lists the type names that support blob lookup.
	SupportedTypeNames []string `json:"supportedTypeNames"`

	// SupportedDigestAlgorithms lists the digest algorithms the server
	// supports for Blob/get.
	SupportedDigestAlgorithms []string `json:"supportedDigestAlgorithms"`
}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return jmap.BlobURI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// DataSourceObject describes the data sources to concatenate for a blob
// (RFC 9404 Section 4.1).
type DataSourceObject struct {
	// Data is the list of data sources to concatenate.
	Data []DataSource `json:"data"`

	// Type is the optional media type of the resulting blob.
	Type *string `json:"type,omitempty"`
}

// DataSource is a single data source within a DataSourceObject.
type DataSource struct {
	// DataAsBase64 is base64-encoded binary data.
	DataAsBase64 *string `json:"data:asBase64,omitempty"`

	// DataAsText is UTF-8 text data.
	DataAsText *string `json:"data:asText,omitempty"`

	// SourceBlobID references an existing blob to copy data from.
	SourceBlobID *jmap.ID `json:"blobId,omitempty"`

	// Offset is the byte offset into the source blob.
	Offset *uint64 `json:"offset,omitempty"`

	// Length is the number of bytes to copy from the source blob.
	Length *uint64 `json:"length,omitempty"`
}

// Info describes a successfully created blob (RFC 9404 Section 4.1).
type Info struct {
	// ID is the blob identifier.
	ID jmap.ID `json:"id"`

	// Type is the media type of the blob.
	Type *string `json:"type,omitempty"`

	// Size is the size of the blob in octets.
	Size uint64 `json:"size"`
}

// Data represents data returned for a single blob by Blob/get
// (RFC 9404 Section 4.2).
type Data struct {
	// ID is the blob identifier.
	ID jmap.ID `json:"id"`

	// Data is the base64-encoded blob content.
	Data *string `json:"data:asBase64,omitempty"`

	// IsEncodingProblem indicates whether the data could not be
	// faithfully represented as base64.
	IsEncodingProblem *bool `json:"isEncodingProblem,omitempty"`

	// IsTruncated indicates whether the data was truncated.
	IsTruncated *bool `json:"isTruncated,omitempty"`

	// Size is the total size of the blob in octets.
	Size *uint64 `json:"size,omitempty"`

	// Digest is the digest of the blob in the requested algorithm.
	Digest *string `json:"digest,omitempty"`
}

// LookupResult contains the matched IDs for a single blob
// (RFC 9404 Section 4.3).
type LookupResult struct {
	// ID is the blob identifier.
	ID jmap.ID `json:"id"`

	// MatchedIDs maps type names to the IDs of objects that reference
	// this blob.
	MatchedIDs map[string][]jmap.ID `json:"matchedIds"`
}

// Register registers the Capability and all Blob methods with the
// jmap package. Must be called before using blob types.
func Register() {
	jmap.RegisterCapability(&Capability{})
	jmap.RegisterMethod("Blob/upload", func() jmap.MethodResponse { return &UploadResponse{} })
	jmap.RegisterMethod("Blob/get", func() jmap.MethodResponse { return &GetResponse{} })
	jmap.RegisterMethod("Blob/lookup", func() jmap.MethodResponse { return &LookupResponse{} })
}

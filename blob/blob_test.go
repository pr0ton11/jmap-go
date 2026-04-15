package blob

import (
	"encoding/json"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

func TestCapability(t *testing.T) {
	c := &Capability{}
	if c.URI() != jmap.BlobURI {
		t.Errorf("URI() = %q, want %q", c.URI(), jmap.BlobURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*Capability); !ok {
		t.Errorf("New() type = %T, want *Capability", newCap)
	}
}

func TestCapabilityJSON(t *testing.T) {
	jsonStr := `{
		"maxSizeBlobSet": 50000000,
		"maxDataSources": 8,
		"supportedTypeNames": ["Email", "Thread"],
		"supportedDigestAlgorithms": ["sha", "sha-256"]
	}`

	var c Capability
	if err := json.Unmarshal([]byte(jsonStr), &c); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if c.MaxSizeBlobSet != 50000000 {
		t.Errorf("MaxSizeBlobSet = %d, want 50000000", c.MaxSizeBlobSet)
	}
	if c.MaxDataSources != 8 {
		t.Errorf("MaxDataSources = %d, want 8", c.MaxDataSources)
	}
	if len(c.SupportedTypeNames) != 2 {
		t.Fatalf("SupportedTypeNames len = %d, want 2", len(c.SupportedTypeNames))
	}
	if c.SupportedTypeNames[0] != "Email" {
		t.Errorf("SupportedTypeNames[0] = %q, want %q", c.SupportedTypeNames[0], "Email")
	}
	if len(c.SupportedDigestAlgorithms) != 2 {
		t.Fatalf("SupportedDigestAlgorithms len = %d, want 2", len(c.SupportedDigestAlgorithms))
	}
	if c.SupportedDigestAlgorithms[1] != "sha-256" {
		t.Errorf("SupportedDigestAlgorithms[1] = %q, want %q", c.SupportedDigestAlgorithms[1], "sha-256")
	}
}

func TestUploadMethod(t *testing.T) {
	m := &Upload{}
	if m.Name() != "Blob/upload" {
		t.Errorf("Name() = %q, want %q", m.Name(), "Blob/upload")
	}
	requires := m.Requires()
	if len(requires) != 1 || requires[0] != jmap.BlobURI {
		t.Errorf("Requires() = %v, want [%s]", requires, jmap.BlobURI)
	}
}

func TestUploadResponseName(t *testing.T) {
	r := &UploadResponse{}
	if r.Name() != "Blob/upload" {
		t.Errorf("Name() = %q, want %q", r.Name(), "Blob/upload")
	}
}

func TestUploadJSON(t *testing.T) {
	text := "Hello, World!"
	m := &Upload{
		AccountID: "acc1",
		Create: map[jmap.ID]*DataSourceObject{
			"c1": {
				Data: []DataSource{
					{DataAsText: &text},
				},
			},
		},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var got Upload
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if got.AccountID != "acc1" {
		t.Errorf("AccountID = %q, want %q", got.AccountID, "acc1")
	}
	dso, ok := got.Create["c1"]
	if !ok {
		t.Fatal("Create[c1] not found")
	}
	if len(dso.Data) != 1 {
		t.Fatalf("Data len = %d, want 1", len(dso.Data))
	}
	if dso.Data[0].DataAsText == nil || *dso.Data[0].DataAsText != text {
		t.Errorf("DataAsText = %v, want %q", dso.Data[0].DataAsText, text)
	}
}

func TestUploadResponseJSON(t *testing.T) {
	jsonStr := `{
		"accountId": "acc1",
		"created": {
			"c1": {
				"id": "blob1",
				"type": "application/octet-stream",
				"size": 1024
			}
		},
		"notCreated": {
			"c2": {
				"type": "invalidArguments",
				"description": "bad data"
			}
		}
	}`

	var resp UploadResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if resp.AccountID != "acc1" {
		t.Errorf("AccountID = %q", resp.AccountID)
	}
	info, ok := resp.Created["c1"]
	if !ok {
		t.Fatal("Created[c1] not found")
	}
	if info.ID != "blob1" {
		t.Errorf("ID = %q, want %q", info.ID, "blob1")
	}
	if info.Size != 1024 {
		t.Errorf("Size = %d, want 1024", info.Size)
	}
	if info.Type == nil || *info.Type != "application/octet-stream" {
		t.Errorf("Type = %v, want %q", info.Type, "application/octet-stream")
	}
	se, ok := resp.NotCreated["c2"]
	if !ok {
		t.Fatal("NotCreated[c2] not found")
	}
	if se.Type != "invalidArguments" {
		t.Errorf("SetError.Type = %q", se.Type)
	}
}

func TestGetMethod(t *testing.T) {
	m := &Get{}
	if m.Name() != "Blob/get" {
		t.Errorf("Name() = %q, want %q", m.Name(), "Blob/get")
	}
	requires := m.Requires()
	if len(requires) != 1 || requires[0] != jmap.BlobURI {
		t.Errorf("Requires() = %v, want [%s]", requires, jmap.BlobURI)
	}
}

func TestGetResponseName(t *testing.T) {
	r := &GetResponse{}
	if r.Name() != "Blob/get" {
		t.Errorf("Name() = %q, want %q", r.Name(), "Blob/get")
	}
}

func TestGetJSON(t *testing.T) {
	var offset uint64 = 10
	var length uint64 = 100
	algo := "sha-256"
	m := &Get{
		AccountID:       "acc1",
		IDs:             []jmap.ID{"blob1", "blob2"},
		Offset:          &offset,
		Length:          &length,
		DigestAlgorithm: &algo,
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var got Get
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if got.AccountID != "acc1" {
		t.Errorf("AccountID = %q", got.AccountID)
	}
	if len(got.IDs) != 2 {
		t.Fatalf("IDs len = %d, want 2", len(got.IDs))
	}
	if got.Offset == nil || *got.Offset != 10 {
		t.Errorf("Offset = %v, want 10", got.Offset)
	}
	if got.Length == nil || *got.Length != 100 {
		t.Errorf("Length = %v, want 100", got.Length)
	}
	if got.DigestAlgorithm == nil || *got.DigestAlgorithm != "sha-256" {
		t.Errorf("DigestAlgorithm = %v, want sha-256", got.DigestAlgorithm)
	}
}

func TestGetResponseJSON(t *testing.T) {
	jsonStr := `{
		"accountId": "acc1",
		"list": [
			{
				"id": "blob1",
				"data:asBase64": "SGVsbG8=",
				"size": 5,
				"digest": "abc123"
			}
		],
		"notFound": ["blob2"]
	}`

	var resp GetResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if resp.AccountID != "acc1" {
		t.Errorf("AccountID = %q", resp.AccountID)
	}
	if len(resp.List) != 1 {
		t.Fatalf("List len = %d, want 1", len(resp.List))
	}
	bd := resp.List[0]
	if bd.ID != "blob1" {
		t.Errorf("ID = %q", bd.ID)
	}
	if bd.Data == nil || *bd.Data != "SGVsbG8=" {
		t.Errorf("Data = %v, want SGVsbG8=", bd.Data)
	}
	if bd.Size == nil || *bd.Size != 5 {
		t.Errorf("Size = %v, want 5", bd.Size)
	}
	if bd.Digest == nil || *bd.Digest != "abc123" {
		t.Errorf("Digest = %v, want abc123", bd.Digest)
	}
	if len(resp.NotFound) != 1 || resp.NotFound[0] != "blob2" {
		t.Errorf("NotFound = %v", resp.NotFound)
	}
}

func TestLookupMethod(t *testing.T) {
	m := &Lookup{}
	if m.Name() != "Blob/lookup" {
		t.Errorf("Name() = %q, want %q", m.Name(), "Blob/lookup")
	}
	requires := m.Requires()
	if len(requires) != 1 || requires[0] != jmap.BlobURI {
		t.Errorf("Requires() = %v, want [%s]", requires, jmap.BlobURI)
	}
}

func TestLookupResponseName(t *testing.T) {
	r := &LookupResponse{}
	if r.Name() != "Blob/lookup" {
		t.Errorf("Name() = %q, want %q", r.Name(), "Blob/lookup")
	}
}

func TestLookupJSON(t *testing.T) {
	m := &Lookup{
		AccountID: "acc1",
		TypeNames: []string{"Email", "Thread"},
		IDs:       []jmap.ID{"blob1"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var got Lookup
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if got.AccountID != "acc1" {
		t.Errorf("AccountID = %q", got.AccountID)
	}
	if len(got.TypeNames) != 2 {
		t.Errorf("TypeNames len = %d, want 2", len(got.TypeNames))
	}
	if len(got.IDs) != 1 || got.IDs[0] != "blob1" {
		t.Errorf("IDs = %v", got.IDs)
	}
}

func TestLookupResponseJSON(t *testing.T) {
	jsonStr := `{
		"accountId": "acc1",
		"list": [
			{
				"id": "blob1",
				"matchedIds": {
					"Email": ["email1", "email2"],
					"Thread": ["thread1"]
				}
			}
		],
		"notFound": ["blob2"]
	}`

	var resp LookupResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if resp.AccountID != "acc1" {
		t.Errorf("AccountID = %q", resp.AccountID)
	}
	if len(resp.List) != 1 {
		t.Fatalf("List len = %d, want 1", len(resp.List))
	}
	lr := resp.List[0]
	if lr.ID != "blob1" {
		t.Errorf("ID = %q", lr.ID)
	}
	emails, ok := lr.MatchedIDs["Email"]
	if !ok {
		t.Fatal("MatchedIDs[Email] not found")
	}
	if len(emails) != 2 {
		t.Errorf("Email matches len = %d, want 2", len(emails))
	}
	if emails[0] != "email1" || emails[1] != "email2" {
		t.Errorf("Email matches = %v", emails)
	}
	threads, ok := lr.MatchedIDs["Thread"]
	if !ok {
		t.Fatal("MatchedIDs[Thread] not found")
	}
	if len(threads) != 1 || threads[0] != "thread1" {
		t.Errorf("Thread matches = %v", threads)
	}
	if len(resp.NotFound) != 1 || resp.NotFound[0] != "blob2" {
		t.Errorf("NotFound = %v", resp.NotFound)
	}
}

func TestRegister(_ *testing.T) {
	Register()
	// Verify that registration doesn't panic when called.
	// The actual registry validation is internal to the jmap package.
}

func TestDataSourceJSON(t *testing.T) {
	b64 := "SGVsbG8="
	text := "Hello"
	blobID := jmap.ID("existingBlob")
	var offset uint64 = 5
	var length uint64 = 10

	ds := DataSource{
		DataAsBase64: &b64,
		DataAsText:   &text,
		SourceBlobID: &blobID,
		Offset:       &offset,
		Length:       &length,
	}

	data, err := json.Marshal(ds)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var got DataSource
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if got.DataAsBase64 == nil || *got.DataAsBase64 != b64 {
		t.Errorf("DataAsBase64 = %v, want %q", got.DataAsBase64, b64)
	}
	if got.DataAsText == nil || *got.DataAsText != text {
		t.Errorf("DataAsText = %v, want %q", got.DataAsText, text)
	}
	if got.SourceBlobID == nil || *got.SourceBlobID != blobID {
		t.Errorf("SourceBlobID = %v, want %q", got.SourceBlobID, blobID)
	}
	if got.Offset == nil || *got.Offset != 5 {
		t.Errorf("Offset = %v, want 5", got.Offset)
	}
	if got.Length == nil || *got.Length != 10 {
		t.Errorf("Length = %v, want 10", got.Length)
	}
}

func TestDataJSON(t *testing.T) {
	jsonStr := `{
		"id": "blob1",
		"data:asBase64": "SGVsbG8=",
		"isEncodingProblem": false,
		"isTruncated": true,
		"size": 5,
		"digest": "sha256:abc"
	}`

	var bd Data
	if err := json.Unmarshal([]byte(jsonStr), &bd); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if bd.ID != "blob1" {
		t.Errorf("ID = %q", bd.ID)
	}
	if bd.Data == nil || *bd.Data != "SGVsbG8=" {
		t.Errorf("Data = %v", bd.Data)
	}
	if bd.IsEncodingProblem == nil || *bd.IsEncodingProblem != false {
		t.Errorf("IsEncodingProblem = %v", bd.IsEncodingProblem)
	}
	if bd.IsTruncated == nil || *bd.IsTruncated != true {
		t.Errorf("IsTruncated = %v", bd.IsTruncated)
	}
	if bd.Size == nil || *bd.Size != 5 {
		t.Errorf("Size = %v", bd.Size)
	}
	if bd.Digest == nil || *bd.Digest != "sha256:abc" {
		t.Errorf("Digest = %v", bd.Digest)
	}
}

func TestDataSourceObjectWithType(t *testing.T) {
	mediaType := "text/plain"
	text := "test data"
	dso := &DataSourceObject{
		Data: []DataSource{
			{DataAsText: &text},
		},
		Type: &mediaType,
	}

	data, err := json.Marshal(dso)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	var got DataSourceObject
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if got.Type == nil || *got.Type != "text/plain" {
		t.Errorf("Type = %v, want %q", got.Type, "text/plain")
	}
	if len(got.Data) != 1 {
		t.Fatalf("Data len = %d, want 1", len(got.Data))
	}
}

func TestInfoJSON(t *testing.T) {
	jsonStr := `{
		"id": "blob123",
		"type": "image/png",
		"size": 2048
	}`

	var info Info
	if err := json.Unmarshal([]byte(jsonStr), &info); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if info.ID != "blob123" {
		t.Errorf("ID = %q", info.ID)
	}
	if info.Type == nil || *info.Type != "image/png" {
		t.Errorf("Type = %v", info.Type)
	}
	if info.Size != 2048 {
		t.Errorf("Size = %d", info.Size)
	}
}

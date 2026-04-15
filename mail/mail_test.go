package mail

import (
	"encoding/json"
	"reflect"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
)

func init() {
	Register()
}

// =============================================================================
// BUG FIX TESTS
// =============================================================================

// TestBugFix_SearchSnippetName verifies SearchSnippet/get Name() returns
// "SearchSnippet/get" and NOT "Mailbox/get".
func TestBugFix_SearchSnippetName(t *testing.T) {
	m := &SearchSnippetGet{}
	if got := m.Name(); got != "SearchSnippet/get" {
		t.Errorf("SearchSnippetGet.Name() = %q, want %q", got, "SearchSnippet/get")
	}
	r := &SearchSnippetGetResponse{}
	if got := r.Name(); got != "SearchSnippet/get" {
		t.Errorf("SearchSnippetGetResponse.Name() = %q, want %q", got, "SearchSnippet/get")
	}
}

// TestBugFix_VacationResponseMarshalJSON verifies VacationResponse has a
// MarshalJSON method (proper Go casing, not MarshalJson).
func TestBugFix_VacationResponseMarshalJSON(t *testing.T) {
	vr := &VacationResponse{
		IsEnabled: true,
	}

	// Verify the method exists and works via json.Marshaler interface.
	var _ json.Marshaler = vr

	data, err := json.Marshal(vr)
	if err != nil {
		t.Fatalf("VacationResponse.MarshalJSON() error: %v", err)
	}

	// Verify null fields are present (not omitted).
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	for _, key := range []string{"fromDate", "toDate", "subject", "textBody", "htmlBody"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("VacationResponse JSON missing %q field (should be null, not omitted)", key)
		}
	}

	// Verify the method is named MarshalJSON, not MarshalJson.
	rt := reflect.TypeFor[*VacationResponse]()
	_, found := rt.MethodByName("MarshalJSON")
	if !found {
		t.Error("VacationResponse missing MarshalJSON method (proper Go casing)")
	}
	_, wrongCase := rt.MethodByName("MarshalJson")
	if wrongCase {
		t.Error("VacationResponse has MarshalJson (wrong casing) — must be MarshalJSON")
	}
}

// TestBugFix_MDNReportingUATag verifies the MDN ReportingUA field has the
// JSON tag "reportingUA" (not "reportinUA").
func TestBugFix_MDNReportingUATag(t *testing.T) {
	ua := "MyAgent/1.0"
	mdn := &MDN{
		ForEmailID:      "email1",
		ReportingUA:     &ua,
		DispositionType: "displayed",
	}

	data, err := json.Marshal(mdn)
	if err != nil {
		t.Fatalf("Marshal MDN: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	// Correct tag: "reportingUA"
	if _, ok := raw["reportingUA"]; !ok {
		t.Error("MDN JSON missing \"reportingUA\" field — tag may be misspelled")
	}

	// Wrong tag should not appear.
	if _, ok := raw["reportinUA"]; ok {
		t.Error("MDN JSON has \"reportinUA\" (typo) — must be \"reportingUA\"")
	}

	// Verify via struct tag reflection.
	rt := reflect.TypeFor[MDN]()
	field, ok := rt.FieldByName("ReportingUA")
	if !ok {
		t.Fatal("MDN missing ReportingUA field")
	}
	tag := field.Tag.Get("json")
	if tag != "reportingUA,omitempty" {
		t.Errorf("MDN.ReportingUA json tag = %q, want %q", tag, "reportingUA,omitempty")
	}
}

// =============================================================================
// CAPABILITY TESTS
// =============================================================================

func TestCapability(t *testing.T) {
	c := &Capability{}
	if got := c.URI(); got != jmap.MailURI {
		t.Errorf("Capability.URI() = %q, want %q", got, jmap.MailURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*Capability); !ok {
		t.Errorf("Capability.New() returned %T, want *Capability", newCap)
	}
}

func TestSubmissionCapability(t *testing.T) {
	c := &SubmissionCapability{}
	if got := c.URI(); got != jmap.SubmissionURI {
		t.Errorf("SubmissionCapability.URI() = %q, want %q", got, jmap.SubmissionURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*SubmissionCapability); !ok {
		t.Errorf("SubmissionCapability.New() returned %T, want *SubmissionCapability", newCap)
	}
}

func TestVacationResponseCapability(t *testing.T) {
	c := &VacationResponseCapability{}
	if got := c.URI(); got != jmap.VacationResponseURI {
		t.Errorf("VacationResponseCapability.URI() = %q, want %q", got, jmap.VacationResponseURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*VacationResponseCapability); !ok {
		t.Errorf("VacationResponseCapability.New() returned %T", newCap)
	}
}

func TestMDNCapability(t *testing.T) {
	c := &MDNCapability{}
	if got := c.URI(); got != jmap.MDNURI {
		t.Errorf("MDNCapability.URI() = %q, want %q", got, jmap.MDNURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*MDNCapability); !ok {
		t.Errorf("MDNCapability.New() returned %T", newCap)
	}
}

func TestSMIMECapability(t *testing.T) {
	c := &SMIMECapability{}
	if got := c.URI(); got != jmap.SMIMEURI {
		t.Errorf("SMIMECapability.URI() = %q, want %q", got, jmap.SMIMEURI)
	}
	newCap := c.New()
	if _, ok := newCap.(*SMIMECapability); !ok {
		t.Errorf("SMIMECapability.New() returned %T", newCap)
	}
}

func TestCapabilityJSON(t *testing.T) {
	maxMbx := uint64(10)
	maxDepth := uint64(5)
	c := &Capability{
		MaxMailboxesPerEmail:       &maxMbx,
		MaxMailboxDepth:            &maxDepth,
		MaxSizeMailboxName:         512,
		MaxSizeAttachmentsPerEmail: 50000000,
		EmailQuerySortOptions:      []string{"receivedAt", "sentAt", "size"},
		MayCreateTopLevelMailbox:   true,
	}

	data, err := json.Marshal(c)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Capability
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.MaxMailboxesPerEmail == nil || *decoded.MaxMailboxesPerEmail != 10 {
		t.Errorf("MaxMailboxesPerEmail = %v, want 10", decoded.MaxMailboxesPerEmail)
	}
	if decoded.MaxMailboxDepth == nil || *decoded.MaxMailboxDepth != 5 {
		t.Errorf("MaxMailboxDepth = %v, want 5", decoded.MaxMailboxDepth)
	}
	if decoded.MaxSizeMailboxName != 512 {
		t.Errorf("MaxSizeMailboxName = %d, want 512", decoded.MaxSizeMailboxName)
	}
	if !decoded.MayCreateTopLevelMailbox {
		t.Error("MayCreateTopLevelMailbox should be true")
	}
	if len(decoded.EmailQuerySortOptions) != 3 {
		t.Errorf("EmailQuerySortOptions len = %d, want 3", len(decoded.EmailQuerySortOptions))
	}
}

// =============================================================================
// METHOD NAME TESTS
// =============================================================================

func TestMethodNames(t *testing.T) {
	tests := []struct {
		method   jmap.Method
		wantName string
		wantURI  jmap.URI
	}{
		// Mailbox
		{&MailboxGet{}, "Mailbox/get", jmap.MailURI},
		{&MailboxChanges{}, "Mailbox/changes", jmap.MailURI},
		{&MailboxSet{}, "Mailbox/set", jmap.MailURI},
		{&MailboxQuery{}, "Mailbox/query", jmap.MailURI},
		{&MailboxQueryChanges{}, "Mailbox/queryChanges", jmap.MailURI},
		// Email
		{&EmailGet{}, "Email/get", jmap.MailURI},
		{&EmailChanges{}, "Email/changes", jmap.MailURI},
		{&EmailSet{}, "Email/set", jmap.MailURI},
		{&EmailQuery{}, "Email/query", jmap.MailURI},
		{&EmailQueryChanges{}, "Email/queryChanges", jmap.MailURI},
		{&EmailCopy{}, "Email/copy", jmap.MailURI},
		{&EmailImportRequest{}, "Email/import", jmap.MailURI},
		{&EmailParse{}, "Email/parse", jmap.MailURI},
		// Thread
		{&ThreadGet{}, "Thread/get", jmap.MailURI},
		{&ThreadChanges{}, "Thread/changes", jmap.MailURI},
		// Identity
		{&IdentityGet{}, "Identity/get", jmap.SubmissionURI},
		{&IdentityChanges{}, "Identity/changes", jmap.SubmissionURI},
		{&IdentitySet{}, "Identity/set", jmap.SubmissionURI},
		// EmailSubmission
		{&EmailSubmissionGet{}, "EmailSubmission/get", jmap.SubmissionURI},
		{&EmailSubmissionChanges{}, "EmailSubmission/changes", jmap.SubmissionURI},
		{&EmailSubmissionSet{}, "EmailSubmission/set", jmap.SubmissionURI},
		{&EmailSubmissionQuery{}, "EmailSubmission/query", jmap.SubmissionURI},
		{&EmailSubmissionQueryChanges{}, "EmailSubmission/queryChanges", jmap.SubmissionURI},
		// SearchSnippet
		{&SearchSnippetGet{}, "SearchSnippet/get", jmap.MailURI},
		// VacationResponse
		{&VacationResponseGet{}, "VacationResponse/get", jmap.VacationResponseURI},
		{&VacationResponseSet{}, "VacationResponse/set", jmap.VacationResponseURI},
		// MDN
		{&MDNSend{}, "MDN/send", jmap.MDNURI},
		{&MDNParse{}, "MDN/parse", jmap.MDNURI},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.method.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
			requires := tt.method.Requires()
			if len(requires) != 1 || requires[0] != tt.wantURI {
				t.Errorf("Requires() = %v, want [%s]", requires, tt.wantURI)
			}
		})
	}
}

func TestResponseNames(t *testing.T) {
	tests := []struct {
		resp     jmap.MethodResponse
		wantName string
	}{
		{&MailboxGetResponse{}, "Mailbox/get"},
		{&MailboxChangesResponse{}, "Mailbox/changes"},
		{&MailboxSetResponse{}, "Mailbox/set"},
		{&MailboxQueryResponse{}, "Mailbox/query"},
		{&MailboxQueryChangesResponse{}, "Mailbox/queryChanges"},
		{&EmailGetResponse{}, "Email/get"},
		{&EmailChangesResponse{}, "Email/changes"},
		{&EmailSetResponse{}, "Email/set"},
		{&EmailQueryResponse{}, "Email/query"},
		{&EmailQueryChangesResponse{}, "Email/queryChanges"},
		{&EmailCopyResponse{}, "Email/copy"},
		{&EmailImportResponse{}, "Email/import"},
		{&EmailParseResponse{}, "Email/parse"},
		{&ThreadGetResponse{}, "Thread/get"},
		{&ThreadChangesResponse{}, "Thread/changes"},
		{&IdentityGetResponse{}, "Identity/get"},
		{&IdentityChangesResponse{}, "Identity/changes"},
		{&IdentitySetResponse{}, "Identity/set"},
		{&EmailSubmissionGetResponse{}, "EmailSubmission/get"},
		{&EmailSubmissionChangesResponse{}, "EmailSubmission/changes"},
		{&EmailSubmissionSetResponse{}, "EmailSubmission/set"},
		{&EmailSubmissionQueryResponse{}, "EmailSubmission/query"},
		{&EmailSubmissionQueryChangesResponse{}, "EmailSubmission/queryChanges"},
		{&SearchSnippetGetResponse{}, "SearchSnippet/get"},
		{&VacationResponseGetResponse{}, "VacationResponse/get"},
		{&VacationResponseSetResponse{}, "VacationResponse/set"},
		{&MDNSendResponse{}, "MDN/send"},
		{&MDNParseResponse{}, "MDN/parse"},
	}

	for _, tt := range tests {
		t.Run(tt.wantName, func(t *testing.T) {
			if got := tt.resp.Name(); got != tt.wantName {
				t.Errorf("Name() = %q, want %q", got, tt.wantName)
			}
		})
	}
}

// =============================================================================
// INTERFACE COMPLIANCE
// =============================================================================

func TestInterfaceCompliance(_ *testing.T) {
	// Capabilities
	var _ jmap.Capability = (*Capability)(nil)
	var _ jmap.Capability = (*SubmissionCapability)(nil)
	var _ jmap.Capability = (*VacationResponseCapability)(nil)
	var _ jmap.Capability = (*MDNCapability)(nil)
	var _ jmap.Capability = (*SMIMECapability)(nil)

	// Methods
	var _ jmap.Method = (*MailboxGet)(nil)
	var _ jmap.Method = (*MailboxChanges)(nil)
	var _ jmap.Method = (*MailboxSet)(nil)
	var _ jmap.Method = (*MailboxQuery)(nil)
	var _ jmap.Method = (*MailboxQueryChanges)(nil)
	var _ jmap.Method = (*EmailGet)(nil)
	var _ jmap.Method = (*EmailChanges)(nil)
	var _ jmap.Method = (*EmailSet)(nil)
	var _ jmap.Method = (*EmailQuery)(nil)
	var _ jmap.Method = (*EmailQueryChanges)(nil)
	var _ jmap.Method = (*EmailCopy)(nil)
	var _ jmap.Method = (*EmailImportRequest)(nil)
	var _ jmap.Method = (*EmailParse)(nil)
	var _ jmap.Method = (*ThreadGet)(nil)
	var _ jmap.Method = (*ThreadChanges)(nil)
	var _ jmap.Method = (*IdentityGet)(nil)
	var _ jmap.Method = (*IdentityChanges)(nil)
	var _ jmap.Method = (*IdentitySet)(nil)
	var _ jmap.Method = (*EmailSubmissionGet)(nil)
	var _ jmap.Method = (*EmailSubmissionChanges)(nil)
	var _ jmap.Method = (*EmailSubmissionSet)(nil)
	var _ jmap.Method = (*EmailSubmissionQuery)(nil)
	var _ jmap.Method = (*EmailSubmissionQueryChanges)(nil)
	var _ jmap.Method = (*SearchSnippetGet)(nil)
	var _ jmap.Method = (*VacationResponseGet)(nil)
	var _ jmap.Method = (*VacationResponseSet)(nil)
	var _ jmap.Method = (*MDNSend)(nil)
	var _ jmap.Method = (*MDNParse)(nil)

	// Method responses
	var _ jmap.MethodResponse = (*MailboxGetResponse)(nil)
	var _ jmap.MethodResponse = (*MailboxChangesResponse)(nil)
	var _ jmap.MethodResponse = (*MailboxSetResponse)(nil)
	var _ jmap.MethodResponse = (*MailboxQueryResponse)(nil)
	var _ jmap.MethodResponse = (*MailboxQueryChangesResponse)(nil)
	var _ jmap.MethodResponse = (*EmailGetResponse)(nil)
	var _ jmap.MethodResponse = (*EmailChangesResponse)(nil)
	var _ jmap.MethodResponse = (*EmailSetResponse)(nil)
	var _ jmap.MethodResponse = (*EmailQueryResponse)(nil)
	var _ jmap.MethodResponse = (*EmailQueryChangesResponse)(nil)
	var _ jmap.MethodResponse = (*EmailCopyResponse)(nil)
	var _ jmap.MethodResponse = (*EmailImportResponse)(nil)
	var _ jmap.MethodResponse = (*EmailParseResponse)(nil)
	var _ jmap.MethodResponse = (*ThreadGetResponse)(nil)
	var _ jmap.MethodResponse = (*ThreadChangesResponse)(nil)
	var _ jmap.MethodResponse = (*IdentityGetResponse)(nil)
	var _ jmap.MethodResponse = (*IdentityChangesResponse)(nil)
	var _ jmap.MethodResponse = (*IdentitySetResponse)(nil)
	var _ jmap.MethodResponse = (*EmailSubmissionGetResponse)(nil)
	var _ jmap.MethodResponse = (*EmailSubmissionChangesResponse)(nil)
	var _ jmap.MethodResponse = (*EmailSubmissionSetResponse)(nil)
	var _ jmap.MethodResponse = (*EmailSubmissionQueryResponse)(nil)
	var _ jmap.MethodResponse = (*EmailSubmissionQueryChangesResponse)(nil)
	var _ jmap.MethodResponse = (*SearchSnippetGetResponse)(nil)
	var _ jmap.MethodResponse = (*VacationResponseGetResponse)(nil)
	var _ jmap.MethodResponse = (*VacationResponseSetResponse)(nil)
	var _ jmap.MethodResponse = (*MDNSendResponse)(nil)
	var _ jmap.MethodResponse = (*MDNParseResponse)(nil)

	// json.Marshaler
	var _ json.Marshaler = (*VacationResponse)(nil)
}

// =============================================================================
// JSON ROUND-TRIP TESTS
// =============================================================================

func TestMailboxJSON(t *testing.T) {
	parentID := jmap.ID("parent1")
	role := "inbox"
	mb := &Mailbox{
		ID:            "mb1",
		Name:          "Inbox",
		ParentID:      &parentID,
		Role:          &role,
		SortOrder:     1,
		TotalEmails:   42,
		UnreadEmails:  5,
		TotalThreads:  30,
		UnreadThreads: 3,
		MyRights: &MailboxRights{
			MayReadItems:   true,
			MayAddItems:    true,
			MayRemoveItems: true,
			MaySetSeen:     true,
			MaySetKeywords: true,
			MayCreateChild: false,
			MayRename:      false,
			MayDelete:      false,
			MaySubmit:      true,
		},
		IsSubscribed: true,
	}

	data, err := json.Marshal(mb)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Mailbox
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.ID != "mb1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "mb1")
	}
	if decoded.Name != "Inbox" {
		t.Errorf("Name = %q, want %q", decoded.Name, "Inbox")
	}
	if decoded.ParentID == nil || *decoded.ParentID != "parent1" {
		t.Errorf("ParentID = %v, want parent1", decoded.ParentID)
	}
	if decoded.TotalEmails != 42 {
		t.Errorf("TotalEmails = %d, want 42", decoded.TotalEmails)
	}
	if decoded.MyRights == nil || !decoded.MyRights.MaySubmit {
		t.Error("MyRights.MaySubmit should be true")
	}
}

func TestEmailJSON(t *testing.T) {
	subject := "Test Email"
	fromName := "Alice"
	email := &Email{
		ID:         "email1",
		Size:       1024,
		MailboxIDs: map[jmap.ID]bool{"mb1": true},
		Keywords:   map[string]bool{"$seen": true},
		From:       []*EmailAddress{{Name: &fromName, Email: "alice@example.com"}},
		Subject:    &subject,
	}

	data, err := json.Marshal(email)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Email
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.ID != "email1" {
		t.Errorf("ID = %q, want %q", decoded.ID, "email1")
	}
	if decoded.Size != 1024 {
		t.Errorf("Size = %d, want 1024", decoded.Size)
	}
	if !decoded.MailboxIDs["mb1"] {
		t.Error("MailboxIDs should contain mb1")
	}
	if decoded.Subject == nil || *decoded.Subject != "Test Email" {
		t.Errorf("Subject = %v, want %q", decoded.Subject, "Test Email")
	}
}

func TestEmailBodyPartJSON(t *testing.T) {
	partID := "1"
	typ := "text/plain"
	charset := "utf-8"
	bp := &EmailBodyPart{
		PartID:  &partID,
		Type:    &typ,
		Charset: &charset,
	}

	data, err := json.Marshal(bp)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EmailBodyPart
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.PartID == nil || *decoded.PartID != "1" {
		t.Errorf("PartID = %v, want 1", decoded.PartID)
	}
	if decoded.Type == nil || *decoded.Type != "text/plain" {
		t.Errorf("Type = %v, want text/plain", decoded.Type)
	}
}

func TestThreadJSON(t *testing.T) {
	th := &Thread{
		ID:       "thread1",
		EmailIDs: []jmap.ID{"e1", "e2", "e3"},
	}

	data, err := json.Marshal(th)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Thread
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.ID != "thread1" {
		t.Errorf("ID = %q, want thread1", decoded.ID)
	}
	if len(decoded.EmailIDs) != 3 {
		t.Errorf("EmailIDs len = %d, want 3", len(decoded.EmailIDs))
	}
}

func TestIdentityJSON(t *testing.T) {
	sig := "-- \nAlice"
	id := &Identity{
		ID:            "id1",
		Name:          "Alice",
		Email:         "alice@example.com",
		TextSignature: &sig,
		MayDelete:     true,
	}

	data, err := json.Marshal(id)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Identity
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.Name != "Alice" {
		t.Errorf("Name = %q, want Alice", decoded.Name)
	}
	if decoded.TextSignature == nil || *decoded.TextSignature != sig {
		t.Errorf("TextSignature = %v, want %q", decoded.TextSignature, sig)
	}
}

func TestEmailSubmissionJSON(t *testing.T) {
	status := "final"
	es := &EmailSubmission{
		ID:         "sub1",
		IdentityID: "id1",
		EmailID:    "email1",
		UndoStatus: &status,
		DeliveryStatus: map[string]*DeliveryStatus{
			"bob@example.com": {
				SMTPReply: "250 OK",
				Delivered: "yes",
				Displayed: "unknown",
			},
		},
	}

	data, err := json.Marshal(es)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EmailSubmission
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.ID != "sub1" {
		t.Errorf("ID = %q, want sub1", decoded.ID)
	}
	if decoded.UndoStatus == nil || *decoded.UndoStatus != "final" {
		t.Errorf("UndoStatus = %v, want final", decoded.UndoStatus)
	}
	ds := decoded.DeliveryStatus["bob@example.com"]
	if ds == nil || ds.Delivered != "yes" {
		t.Errorf("DeliveryStatus[bob] = %v, want delivered=yes", ds)
	}
}

func TestEmailSubmissionSetJSON(t *testing.T) {
	m := &EmailSubmissionSet{
		AccountID: "acct1",
		Create: map[jmap.ID]*EmailSubmission{
			"#sub1": {IdentityID: "id1", EmailID: "email1"},
		},
		OnSuccessUpdateEmail: map[jmap.ID]*jmap.Patch{
			"#sub1": {"mailboxIds/inbox": nil, "mailboxIds/sent": true},
		},
		OnSuccessDestroyEmail: []jmap.ID{"email-old"},
	}

	data, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("Unmarshal raw: %v", err)
	}

	if _, ok := raw["onSuccessUpdateEmail"]; !ok {
		t.Error("missing onSuccessUpdateEmail in JSON")
	}
	if _, ok := raw["onSuccessDestroyEmail"]; !ok {
		t.Error("missing onSuccessDestroyEmail in JSON")
	}
}

func TestSearchSnippetJSON(t *testing.T) {
	subj := "Hello <mark>World</mark>"
	preview := "This is a <mark>test</mark> message"
	sn := &SearchSnippet{
		EmailID: "e1",
		Subject: &subj,
		Preview: &preview,
	}

	data, err := json.Marshal(sn)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded SearchSnippet
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.EmailID != "e1" {
		t.Errorf("EmailID = %q, want e1", decoded.EmailID)
	}
	if decoded.Subject == nil || *decoded.Subject != subj {
		t.Errorf("Subject = %v, want %q", decoded.Subject, subj)
	}
}

func TestVacationResponseJSON(t *testing.T) {
	from := "2025-01-01T00:00:00Z"
	to := "2025-01-15T00:00:00Z"
	subj := "Out of Office"
	text := "I'm on vacation."
	html := "<p>I'm on vacation.</p>"
	vr := &VacationResponse{
		ID:        "singleton",
		IsEnabled: true,
		FromDate:  &from,
		ToDate:    &to,
		Subject:   &subj,
		TextBody:  &text,
		HTMLBody:  &html,
	}

	data, err := json.Marshal(vr)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded VacationResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if !decoded.IsEnabled {
		t.Error("IsEnabled should be true")
	}
	if decoded.FromDate == nil || *decoded.FromDate != from {
		t.Errorf("FromDate = %v, want %q", decoded.FromDate, from)
	}
	if decoded.Subject == nil || *decoded.Subject != subj {
		t.Errorf("Subject = %v, want %q", decoded.Subject, subj)
	}
}

func TestMDNJSON(t *testing.T) {
	subj := "MDN for message"
	ua := "TestAgent/1.0"
	mdn := &MDN{
		ForEmailID:      "email1",
		Subject:         &subj,
		ReportingUA:     &ua,
		DispositionType: "displayed",
		Error:           []string{"some error"},
	}

	data, err := json.Marshal(mdn)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded MDN
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.ForEmailID != "email1" {
		t.Errorf("ForEmailID = %q, want email1", decoded.ForEmailID)
	}
	if decoded.ReportingUA == nil || *decoded.ReportingUA != ua {
		t.Errorf("ReportingUA = %v, want %q", decoded.ReportingUA, ua)
	}
	if decoded.DispositionType != "displayed" {
		t.Errorf("DispositionType = %q, want displayed", decoded.DispositionType)
	}
	if len(decoded.Error) != 1 || decoded.Error[0] != "some error" {
		t.Errorf("Error = %v, want [some error]", decoded.Error)
	}
}

func TestSMIMEStatus(t *testing.T) {
	if SMIMEUnknown != "unknown" {
		t.Errorf("SMIMEUnknown = %q, want unknown", SMIMEUnknown)
	}
	if SMIMESigned != "signed" {
		t.Errorf("SMIMESigned = %q, want signed", SMIMESigned)
	}
	if SMIMEEncrypted != "encrypted" {
		t.Errorf("SMIMEEncrypted = %q, want encrypted", SMIMEEncrypted)
	}
}

func TestEnvelopeJSON(t *testing.T) {
	param := "SIZE=1024"
	env := &Envelope{
		MailFrom: &EnvelopeAddress{
			Email:      "alice@example.com",
			Parameters: map[string]*string{"SIZE": &param},
		},
		RcptTo: []*EnvelopeAddress{
			{Email: "bob@example.com"},
		},
	}

	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded Envelope
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.MailFrom == nil || decoded.MailFrom.Email != "alice@example.com" {
		t.Errorf("MailFrom.Email = %v, want alice@example.com", decoded.MailFrom)
	}
	if len(decoded.RcptTo) != 1 || decoded.RcptTo[0].Email != "bob@example.com" {
		t.Errorf("RcptTo = %v, want [bob@example.com]", decoded.RcptTo)
	}
}

func TestEmailImportJSON(t *testing.T) {
	recv := "2025-01-01T12:00:00Z"
	ei := &EmailImport{
		BlobID:     "blob1",
		MailboxIDs: map[jmap.ID]bool{"mb1": true},
		Keywords:   map[string]bool{"$seen": true},
		ReceivedAt: &recv,
	}

	data, err := json.Marshal(ei)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}

	var decoded EmailImport
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	if decoded.BlobID != "blob1" {
		t.Errorf("BlobID = %q, want blob1", decoded.BlobID)
	}
	if !decoded.MailboxIDs["mb1"] {
		t.Error("MailboxIDs should contain mb1")
	}
	if decoded.ReceivedAt == nil || *decoded.ReceivedAt != recv {
		t.Errorf("ReceivedAt = %v, want %q", decoded.ReceivedAt, recv)
	}
}

func TestRegisterIdempotent(_ *testing.T) {
	Register()
	Register()
	// No panic = success.
}

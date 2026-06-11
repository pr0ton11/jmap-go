package jmap_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	jmap "github.com/pr0ton11/jmap-go"
	"github.com/pr0ton11/jmap-go/blob"
	"github.com/pr0ton11/jmap-go/calendar"
	"github.com/pr0ton11/jmap-go/contacts"
	"github.com/pr0ton11/jmap-go/mail"
	"github.com/pr0ton11/jmap-go/quota"
	"github.com/pr0ton11/jmap-go/sharing"
	"github.com/pr0ton11/jmap-go/sieve"
)

func TestClientMailboxGetRoundTrip(t *testing.T) {
	jmap.RegisterCore()
	mail.Register()

	var sawSessionRequest bool
	var sawAPIRequest bool

	client := &jmap.Client{
		SessionEndpoint: "https://jmap.example/.well-known/jmap",
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch {
				case req.Method == http.MethodGet && req.URL.String() == "https://jmap.example/.well-known/jmap":
					sawSessionRequest = true
					return jsonResponse(`{
						"capabilities": {
							"urn:ietf:params:jmap:core": {
								"maxSizeUpload": 50000000,
								"maxConcurrentUpload": 8,
								"maxSizeRequest": 10000000,
								"maxConcurrentRequests": 8,
								"maxCallsInRequest": 32,
								"maxObjectsInGet": 256,
								"maxObjectsInSet": 128,
								"collationAlgorithms": []
							},
							"urn:ietf:params:jmap:mail": {
								"maxMailboxesPerEmail": 20,
								"maxMailboxDepth": 10,
								"maxSizeMailboxName": 255,
								"maxSizeAttachmentsPerEmail": 50000000,
								"emailQuerySortOptions": ["receivedAt"],
								"mayCreateTopLevelMailbox": true
							}
						},
						"accounts": {},
						"primaryAccounts": {
							"urn:ietf:params:jmap:mail": "acc1"
						},
						"username": "user@example.com",
						"apiUrl": "https://jmap.example/api/",
						"downloadUrl": "https://jmap.example/download/{accountId}/{blobId}/{name}",
						"uploadUrl": "https://jmap.example/upload/{accountId}/",
						"eventSourceUrl": "https://jmap.example/eventsource/",
						"state": "session-state-1"
					}`), nil
				case req.Method == http.MethodPost && req.URL.String() == "https://jmap.example/api/":
					sawAPIRequest = true
					if contentType := req.Header.Get("Content-Type"); contentType != "application/json" {
						t.Errorf("Content-Type = %q, want application/json", contentType)
					}

					body, err := io.ReadAll(req.Body)
					if err != nil {
						t.Fatalf("read request body: %v", err)
					}
					assertMailboxGetRequest(t, body)

					return jsonResponse(`{
						"methodResponses": [[
							"Mailbox/get",
							{
								"accountId": "acc1",
								"state": "mailbox-state-2",
								"list": [{
									"id": "mb1",
									"name": "Inbox",
									"parentId": null,
									"role": "inbox",
									"sortOrder": 10,
									"totalEmails": 42,
									"unreadEmails": 3,
									"totalThreads": 40,
									"unreadThreads": 2,
									"isSubscribed": true
								}],
								"notFound": []
							},
							"0"
						]],
						"sessionState": "session-state-2"
					}`), nil
				default:
					t.Fatalf("unexpected HTTP request: %s %s", req.Method, req.URL.String())
					return nil, nil
				}
			}),
		},
	}

	request := &jmap.Request{}
	jmap.Invoke[*mail.MailboxGet, *mail.MailboxGetResponse](request, &mail.MailboxGet{
		AccountID:  "acc1",
		IDs:        []jmap.ID{"mb1"},
		Properties: []string{"id", "name", "role", "totalEmails", "unreadEmails"},
	})

	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}
	if !sawSessionRequest {
		t.Fatal("client did not fetch the session resource")
	}
	if !sawAPIRequest {
		t.Fatal("client did not post to the API URL from the session")
	}
	if response.SessionState != "session-state-2" {
		t.Errorf("SessionState = %q, want session-state-2", response.SessionState)
	}

	coreCapability := jmap.GetCapability[*jmap.CoreCapability](client.Session, jmap.CoreURI)
	if coreCapability == nil || coreCapability.MaxCallsInRequest != 32 {
		t.Fatalf("core capability was not decoded from the session: %#v", coreCapability)
	}
	mailCapability := jmap.GetCapability[*mail.Capability](client.Session, jmap.MailURI)
	if mailCapability == nil || mailCapability.MaxSizeMailboxName != 255 {
		t.Fatalf("mail capability was not decoded from the session: %#v", mailCapability)
	}

	mailboxes, err := jmap.GetInvocation[*mail.MailboxGetResponse](response, 0)
	if err != nil {
		t.Fatalf("GetInvocation returned error: %v", err)
	}
	if mailboxes.AccountID != "acc1" || mailboxes.State != "mailbox-state-2" {
		t.Fatalf("unexpected mailbox response metadata: %#v", mailboxes)
	}
	if len(mailboxes.List) != 1 {
		t.Fatalf("Mailbox/get returned %d mailboxes, want 1", len(mailboxes.List))
	}
	got := mailboxes.List[0]
	if got.ID != "mb1" || got.Name != "Inbox" || got.Role == nil || *got.Role != "inbox" {
		t.Fatalf("unexpected decoded mailbox: %#v", got)
	}
	if got.TotalEmails != 42 || got.UnreadEmails != 3 || !got.IsSubscribed {
		t.Fatalf("unexpected decoded mailbox counts/subscription: %#v", got)
	}
}

func TestClientMultiCallMailRoundTrip(t *testing.T) {
	jmap.RegisterCore()
	mail.Register()

	client := &jmap.Client{
		Session: testSession("https://jmap.example/api/", jmap.MailURI),
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if req.Method != http.MethodPost || req.URL.String() != "https://jmap.example/api/" {
					t.Fatalf("unexpected HTTP request: %s %s", req.Method, req.URL.String())
				}

				body, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read request body: %v", err)
				}
				assertMethodCalls(t, body, []string{"Mailbox/get", "Email/query"})

				return jsonResponse(`{
					"methodResponses": [
						[
							"Mailbox/get",
							{
								"accountId": "acc1",
								"state": "mailbox-state-2",
								"list": [{
									"id": "inbox",
									"name": "Inbox",
									"parentId": null,
									"role": "inbox",
									"sortOrder": 1,
									"totalEmails": 12,
									"unreadEmails": 4,
									"totalThreads": 10,
									"unreadThreads": 3,
									"isSubscribed": true
								}],
								"notFound": []
							},
							"0"
						],
						[
							"Email/query",
							{
								"accountId": "acc1",
								"queryState": "email-query-2",
								"canCalculateChanges": true,
								"position": 0,
								"ids": ["email1", "email2"],
								"total": 2
							},
							"1"
						]
					],
					"sessionState": "session-state-2"
				}`), nil
			}),
		},
	}

	inboxID := jmap.ID("inbox")
	limit := uint64(10)
	request := &jmap.Request{}
	jmap.Invoke[*mail.MailboxGet, *mail.MailboxGetResponse](request, &mail.MailboxGet{
		AccountID: "acc1",
		IDs:       []jmap.ID{"inbox"},
	})
	jmap.Invoke[*mail.EmailQuery, *mail.EmailQueryResponse](request, &mail.EmailQuery{
		AccountID: "acc1",
		Filter: &mail.EmailFilter{
			InMailbox: &inboxID,
		},
		Limit: &limit,
	})

	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}

	mailboxes, err := jmap.GetInvocation[*mail.MailboxGetResponse](response, 0)
	if err != nil {
		t.Fatalf("Mailbox/get invocation: %v", err)
	}
	if len(mailboxes.List) != 1 || mailboxes.List[0].ID != "inbox" {
		t.Fatalf("unexpected mailboxes: %#v", mailboxes.List)
	}

	emails, err := jmap.GetInvocation[*mail.EmailQueryResponse](response, 1)
	if err != nil {
		t.Fatalf("Email/query invocation: %v", err)
	}
	if len(emails.IDs) != 2 || emails.IDs[0] != "email1" || emails.IDs[1] != "email2" {
		t.Fatalf("unexpected email IDs: %v", emails.IDs)
	}
	if emails.Total == nil || *emails.Total != 2 {
		t.Fatalf("Total = %v, want 2", emails.Total)
	}
}

func TestClientMethodErrorRoundTrip(t *testing.T) {
	jmap.RegisterCore()
	mail.Register()

	client := &jmap.Client{
		Session: testSession("https://jmap.example/api/", jmap.MailURI),
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read request body: %v", err)
				}
				assertMethodCalls(t, body, []string{"Mailbox/get"})

				return jsonResponse(`{
					"methodResponses": [[
						"error",
						{
							"type": "invalidArguments",
							"description": "bad mailbox id"
						},
						"0"
					]],
					"sessionState": "session-state-2"
				}`), nil
			}),
		},
	}

	request := &jmap.Request{}
	jmap.Invoke[*mail.MailboxGet, *mail.MailboxGetResponse](request, &mail.MailboxGet{
		AccountID: "acc1",
		IDs:       []jmap.ID{"bad"},
	})

	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}

	_, err = jmap.GetInvocation[*mail.MailboxGetResponse](response, 0)
	if err == nil {
		t.Fatal("expected method error")
	}
	var methodErr *jmap.MethodError
	if !errors.As(err, &methodErr) {
		t.Fatalf("error = %T %v, want *jmap.MethodError", err, err)
	}
	if methodErr.Type != "invalidArguments" {
		t.Fatalf("method error type = %q, want invalidArguments", methodErr.Type)
	}
}

func TestClientContactsRoundTrip(t *testing.T) {
	jmap.RegisterCore()
	contacts.Register()

	client := &jmap.Client{
		Session: testSession("https://jmap.example/api/", jmap.ContactsURI),
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read request body: %v", err)
				}
				assertMethodCalls(t, body, []string{"AddressBook/get"})

				return jsonResponse(`{
					"methodResponses": [[
						"AddressBook/get",
						{
							"state": "addressbook-state-2",
							"list": [{
								"id": "book1",
								"name": "Personal",
								"sortOrder": 5,
								"isDefault": true,
								"isSubscribed": true
							}],
							"notFound": []
						},
						"0"
					]],
					"sessionState": "session-state-2"
				}`), nil
			}),
		},
	}

	request := &jmap.Request{}
	jmap.Invoke[*contacts.AddressBookGet, *contacts.AddressBookGetResponse](request, &contacts.AddressBookGet{
		AccountID: "acc1",
		IDs:       []jmap.ID{"book1"},
	})

	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("Do returned error: %v", err)
	}
	addressBooks, err := jmap.GetInvocation[*contacts.AddressBookGetResponse](response, 0)
	if err != nil {
		t.Fatalf("AddressBook/get invocation: %v", err)
	}
	if len(addressBooks.List) != 1 || addressBooks.List[0].ID != "book1" || addressBooks.List[0].Name != "Personal" {
		t.Fatalf("unexpected address books: %#v", addressBooks.List)
	}
}

func TestClientUploadDownloadHTTPFlow(t *testing.T) {
	client := &jmap.Client{
		Session: &jmap.Session{
			UploadURL:   "https://jmap.example/upload/{accountId}/",
			DownloadURL: "https://jmap.example/download/{accountId}/{blobId}/{name}?accept={type}",
		},
		HTTPClient: &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				switch {
				case req.Method == http.MethodPost && req.URL.String() == "https://jmap.example/upload/acc1/":
					if contentType := req.Header.Get("Content-Type"); contentType != "application/octet-stream" {
						t.Fatalf("upload Content-Type = %q, want application/octet-stream", contentType)
					}
					body, err := io.ReadAll(req.Body)
					if err != nil {
						t.Fatalf("read upload body: %v", err)
					}
					if string(body) != "hello world" {
						t.Fatalf("upload body = %q, want hello world", string(body))
					}
					return jsonResponse(`{
						"accountId": "acc1",
						"blobId": "blob1",
						"type": "text/plain",
						"size": 11
					}`), nil
				case req.Method == http.MethodGet && req.URL.String() == "https://jmap.example/download/acc1/blob1/download?accept=application/octet-stream":
					return textResponse("downloaded bytes"), nil
				default:
					t.Fatalf("unexpected HTTP request: %s %s", req.Method, req.URL.String())
					return nil, nil
				}
			}),
		},
	}

	upload, err := client.Upload("acc1", strings.NewReader("hello world"))
	if err != nil {
		t.Fatalf("Upload returned error: %v", err)
	}
	if upload.AccountID != "acc1" || upload.BlobID != "blob1" || upload.Type != "text/plain" || upload.Size != 11 {
		t.Fatalf("unexpected upload response: %#v", upload)
	}

	body, err := client.Download("acc1", "blob1")
	if err != nil {
		t.Fatalf("Download returned error: %v", err)
	}
	defer func() { _ = body.Close() }()

	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("read download body: %v", err)
	}
	if string(data) != "downloaded bytes" {
		t.Fatalf("download body = %q, want downloaded bytes", string(data))
	}
}

func TestAllRegisteredMethodRequestJSONRoundTrip(t *testing.T) {
	registerContractPackages()

	contracts := methodContracts()
	request := &jmap.Request{}
	for _, contract := range contracts {
		request.Invoke(contract.method)
	}

	data, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	var decoded struct {
		Using []jmap.URI        `json:"using"`
		Calls []json.RawMessage `json:"methodCalls"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal request envelope: %v", err)
	}
	if len(decoded.Calls) != len(contracts) {
		t.Fatalf("methodCalls length = %d, want %d", len(decoded.Calls), len(contracts))
	}

	remarshaledEnvelope, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("remarshal request envelope: %v", err)
	}
	assertJSONEqual(t, data, remarshaledEnvelope)

	for i, rawCall := range decoded.Calls {
		call := decodeInvocationTuple(t, rawCall)
		if call.name != contracts[i].name {
			t.Fatalf("method call %d name = %q, want %q", i, call.name, contracts[i].name)
		}
		if call.callID != callIDForIndex(i) {
			t.Fatalf("method call %d call ID = %q, want %q", i, call.callID, callIDForIndex(i))
		}

		methodType := reflect.TypeOf(contracts[i].method)
		if methodType.Kind() != reflect.Pointer {
			t.Fatalf("method %s has non-pointer type %v", contracts[i].name, methodType)
		}
		decodedMethod := reflect.New(methodType.Elem())
		if err := json.Unmarshal(call.args, decodedMethod.Interface()); err != nil {
			t.Fatalf("unmarshal args for %s: %v", contracts[i].name, err)
		}
		if !reflect.DeepEqual(contracts[i].method, decodedMethod.Interface()) {
			t.Fatalf("method %s args round trip mismatch:\n got: %#v\nwant: %#v", contracts[i].name, decodedMethod.Interface(), contracts[i].method)
		}

		remarshaledArgs, err := json.Marshal(decodedMethod.Interface())
		if err != nil {
			t.Fatalf("remarshal args for %s: %v", contracts[i].name, err)
		}
		assertJSONEqual(t, call.args, remarshaledArgs)
	}
}

func TestAllRegisteredMethodResponseJSONRoundTrip(t *testing.T) {
	registerContractPackages()

	contracts := methodContracts()
	data := []byte(contractResponseJSON(t, contracts))

	var response jmap.Response
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if len(response.Responses) != len(contracts) {
		t.Fatalf("methodResponses length = %d, want %d", len(response.Responses), len(contracts))
	}

	remarshaled, err := json.Marshal(&response)
	if err != nil {
		t.Fatalf("remarshal response: %v", err)
	}

	var decodedAgain jmap.Response
	if err := json.Unmarshal(remarshaled, &decodedAgain); err != nil {
		t.Fatalf("unmarshal remarshaled response: %v", err)
	}
	remarshaledAgain, err := json.Marshal(&decodedAgain)
	if err != nil {
		t.Fatalf("remarshal decoded-again response: %v", err)
	}
	assertJSONEqual(t, remarshaled, remarshaledAgain)

	for i, contract := range contracts {
		invocation := decodedAgain.Responses[i]
		if invocation.Name != contract.name {
			t.Fatalf("response %d name = %q, want %q", i, invocation.Name, contract.name)
		}
		if invocation.CallID != callIDForIndex(i) {
			t.Fatalf("response %d call ID = %q, want %q", i, invocation.CallID, callIDForIndex(i))
		}
		if got := reflect.TypeOf(invocation.Args); got != contract.responseType {
			t.Fatalf("response %d args type = %v, want %v", i, got, contract.responseType)
		}

		expected := reflect.New(contract.responseType.Elem())
		if err := json.Unmarshal([]byte(contract.responseArgs), expected.Interface()); err != nil {
			t.Fatalf("unmarshal expected args for %s: %v", contract.name, err)
		}
	}
}

func assertMailboxGetRequest(t *testing.T, body []byte) {
	t.Helper()

	var request struct {
		Using []jmap.URI        `json:"using"`
		Calls []json.RawMessage `json:"methodCalls"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatalf("request is not valid JSON: %v\n%s", err, body)
	}

	if !containsURI(request.Using, jmap.CoreURI) {
		t.Fatalf("request using = %v, missing core capability", request.Using)
	}
	if !containsURI(request.Using, jmap.MailURI) {
		t.Fatalf("request using = %v, missing mail capability", request.Using)
	}
	if len(request.Calls) != 1 {
		t.Fatalf("methodCalls length = %d, want 1", len(request.Calls))
	}

	var call []json.RawMessage
	if err := json.Unmarshal(request.Calls[0], &call); err != nil {
		t.Fatalf("method call is not a JMAP tuple: %v", err)
	}
	if len(call) != 3 {
		t.Fatalf("method call tuple length = %d, want 3", len(call))
	}

	var name string
	if err := json.Unmarshal(call[0], &name); err != nil {
		t.Fatalf("method name is invalid: %v", err)
	}
	if name != "Mailbox/get" {
		t.Fatalf("method name = %q, want Mailbox/get", name)
	}

	var args struct {
		AccountID  jmap.ID   `json:"accountId"`
		IDs        []jmap.ID `json:"ids"`
		Properties []string  `json:"properties"`
	}
	if err := json.Unmarshal(call[1], &args); err != nil {
		t.Fatalf("method args are invalid: %v", err)
	}
	if args.AccountID != "acc1" {
		t.Fatalf("accountId = %q, want acc1", args.AccountID)
	}
	if len(args.IDs) != 1 || args.IDs[0] != "mb1" {
		t.Fatalf("ids = %v, want [mb1]", args.IDs)
	}
	if strings.Join(args.Properties, ",") != "id,name,role,totalEmails,unreadEmails" {
		t.Fatalf("properties = %v", args.Properties)
	}

	var callID string
	if err := json.Unmarshal(call[2], &callID); err != nil {
		t.Fatalf("call id is invalid: %v", err)
	}
	if callID != "0" {
		t.Fatalf("call id = %q, want 0", callID)
	}
}

func assertMethodCalls(t *testing.T, body []byte, names []string) {
	t.Helper()

	var request struct {
		Using []jmap.URI        `json:"using"`
		Calls []json.RawMessage `json:"methodCalls"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		t.Fatalf("request is not valid JSON: %v\n%s", err, body)
	}
	if !containsURI(request.Using, jmap.CoreURI) {
		t.Fatalf("request using = %v, missing core capability", request.Using)
	}
	if len(request.Calls) != len(names) {
		t.Fatalf("methodCalls length = %d, want %d", len(request.Calls), len(names))
	}

	for i, name := range names {
		rawCall := request.Calls[i]
		call := decodeInvocationTuple(t, rawCall)
		if call.name != name {
			t.Fatalf("method call %d name = %q, want %q", i, call.name, name)
		}
		if call.callID != callIDForIndex(i) {
			t.Fatalf("method call %d call ID = %q, want %q", i, call.callID, callIDForIndex(i))
		}
	}
}

type decodedInvocationTuple struct {
	name   string
	args   json.RawMessage
	callID string
}

func decodeInvocationTuple(t *testing.T, raw json.RawMessage) decodedInvocationTuple {
	t.Helper()

	var call []json.RawMessage
	if err := json.Unmarshal(raw, &call); err != nil {
		t.Fatalf("method call is not a JMAP tuple: %v", err)
	}
	if len(call) != 3 {
		t.Fatalf("method call tuple length = %d, want 3", len(call))
	}

	var decoded decodedInvocationTuple
	if err := json.Unmarshal(call[0], &decoded.name); err != nil {
		t.Fatalf("method name is invalid: %v", err)
	}
	decoded.args = call[1]
	if err := json.Unmarshal(call[2], &decoded.callID); err != nil {
		t.Fatalf("call ID is invalid: %v", err)
	}
	return decoded
}

func assertJSONEqual(t *testing.T, got, want []byte) {
	t.Helper()

	var gotValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("got JSON is invalid: %v\n%s", err, got)
	}
	var wantValue any
	if err := json.Unmarshal(want, &wantValue); err != nil {
		t.Fatalf("want JSON is invalid: %v\n%s", err, want)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("JSON mismatch:\n got: %s\nwant: %s", got, want)
	}
}

func registerContractPackages() {
	jmap.RegisterCore()
	blob.Register()
	calendar.Register()
	contacts.Register()
	mail.Register()
	quota.Register()
	sharing.Register()
	sieve.Register()
}

func testSession(apiURL string, capabilities ...jmap.URI) *jmap.Session {
	rawCapabilities := map[jmap.URI]json.RawMessage{
		jmap.CoreURI: json.RawMessage(`{}`),
	}
	for _, capability := range capabilities {
		rawCapabilities[capability] = json.RawMessage(`{}`)
	}
	return &jmap.Session{
		APIURL:          apiURL,
		RawCapabilities: rawCapabilities,
	}
}

type methodContract struct {
	name         string
	method       jmap.Method
	responseType reflect.Type
	responseArgs string
}

func methodContracts() []methodContract {
	accountID := jmap.ID("acc1")
	otherAccountID := jmap.ID("acc2")
	objectID := jmap.ID("id1")
	blobID := jmap.ID("blob1")
	state := "state1"
	queryState := "query1"

	return []methodContract{
		contract(&jmap.Echo{}, &jmap.EchoResponse{}, `{}`),

		contract(&blob.Upload{AccountID: accountID}, &blob.UploadResponse{}, `{"accountId":"acc1","created":{}}`),
		contract(&blob.Get{AccountID: accountID, IDs: []jmap.ID{blobID}}, &blob.GetResponse{}, `{"accountId":"acc1","list":[],"notFound":[]}`),
		contract(&blob.Lookup{AccountID: accountID, TypeNames: []string{"Email"}, IDs: []jmap.ID{blobID}}, &blob.LookupResponse{}, `{"accountId":"acc1","list":[],"notFound":[]}`),

		contract(&calendar.Get{AccountID: accountID, IDs: []jmap.ID{objectID}}, &calendar.GetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&calendar.Changes{AccountID: accountID, SinceState: state}, &calendar.ChangesResponse{}, changesArgs()),
		contract(&calendar.Set{AccountID: accountID}, &calendar.SetResponse{}, setArgs()),
		contract(&calendar.EventGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &calendar.EventGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&calendar.EventChanges{AccountID: accountID, SinceState: state}, &calendar.EventChangesResponse{}, changesArgs()),
		contract(&calendar.EventSet{AccountID: accountID}, &calendar.EventSetResponse{}, setArgs()),
		contract(&calendar.EventQuery{AccountID: accountID}, &calendar.EventQueryResponse{}, queryArgs()),
		contract(&calendar.EventQueryChanges{AccountID: accountID, SinceQueryState: queryState}, &calendar.EventQueryChangesResponse{}, queryChangesArgs()),
		contract(&calendar.EventCopy{FromAccountID: otherAccountID, AccountID: accountID}, &calendar.EventCopyResponse{}, copyArgs()),
		contract(&calendar.ParticipantIdentityGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &calendar.ParticipantIdentityGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&calendar.ParticipantIdentityChanges{AccountID: accountID, SinceState: state}, &calendar.ParticipantIdentityChangesResponse{}, changesArgs()),
		contract(&calendar.ParticipantIdentitySet{AccountID: accountID}, &calendar.ParticipantIdentitySetResponse{}, setArgs()),

		contract(&contacts.AddressBookGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &contacts.AddressBookGetResponse{}, `{"state":"state2","list":[],"notFound":[]}`),
		contract(&contacts.AddressBookChanges{AccountID: accountID, SinceState: state}, &contacts.AddressBookChangesResponse{}, stateChangesArgs()),
		contract(&contacts.AddressBookSet{AccountID: accountID}, &contacts.AddressBookSetResponse{}, stateSetArgs()),
		contract(&contacts.ContactCardGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &contacts.ContactCardGetResponse{}, `{"state":"state2","list":[],"notFound":[]}`),
		contract(&contacts.ContactCardChanges{AccountID: accountID, SinceState: state}, &contacts.ContactCardChangesResponse{}, stateChangesArgs()),
		contract(&contacts.ContactCardSet{AccountID: accountID}, &contacts.ContactCardSetResponse{}, stateSetArgs()),
		contract(&contacts.ContactCardQuery{AccountID: accountID}, &contacts.ContactCardQueryResponse{}, stateQueryArgs()),
		contract(&contacts.ContactCardQueryChanges{AccountID: accountID, SinceQueryState: queryState}, &contacts.ContactCardQueryChangesResponse{}, stateQueryChangesArgs()),
		contract(&contacts.ContactCardCopy{FromAccountID: otherAccountID, AccountID: accountID}, &contacts.ContactCardCopyResponse{}, copyArgs()),

		contract(&mail.MailboxGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &mail.MailboxGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&mail.MailboxChanges{AccountID: accountID, SinceState: state}, &mail.MailboxChangesResponse{}, changesArgs()),
		contract(&mail.MailboxSet{AccountID: accountID}, &mail.MailboxSetResponse{}, setArgs()),
		contract(&mail.MailboxQuery{AccountID: accountID}, &mail.MailboxQueryResponse{}, queryArgs()),
		contract(&mail.MailboxQueryChanges{AccountID: accountID, SinceQueryState: queryState}, &mail.MailboxQueryChangesResponse{}, queryChangesArgs()),
		contract(&mail.ThreadGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &mail.ThreadGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&mail.ThreadChanges{AccountID: accountID, SinceState: state}, &mail.ThreadChangesResponse{}, changesArgs()),
		contract(&mail.EmailGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &mail.EmailGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&mail.EmailChanges{AccountID: accountID, SinceState: state}, &mail.EmailChangesResponse{}, changesArgs()),
		contract(&mail.EmailSet{AccountID: accountID}, &mail.EmailSetResponse{}, setArgs()),
		contract(&mail.EmailQuery{AccountID: accountID}, &mail.EmailQueryResponse{}, queryArgs()),
		contract(&mail.EmailQueryChanges{AccountID: accountID, SinceQueryState: queryState}, &mail.EmailQueryChangesResponse{}, queryChangesArgs()),
		contract(&mail.EmailCopy{FromAccountID: otherAccountID, AccountID: accountID}, &mail.EmailCopyResponse{}, copyArgs()),
		contract(&mail.EmailImportRequest{AccountID: accountID, Emails: map[jmap.ID]*mail.EmailImport{}}, &mail.EmailImportResponse{}, copyArgs()),
		contract(&mail.EmailParse{AccountID: accountID, BlobIDs: []jmap.ID{blobID}}, &mail.EmailParseResponse{}, `{"accountId":"acc1","parsed":{},"notParsable":[],"notFound":[]}`),
		contract(&mail.SearchSnippetGet{AccountID: accountID, EmailIDs: []jmap.ID{objectID}}, &mail.SearchSnippetGetResponse{}, `{"accountId":"acc1","list":[],"notFound":[]}`),
		contract(&mail.IdentityGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &mail.IdentityGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&mail.IdentityChanges{AccountID: accountID, SinceState: state}, &mail.IdentityChangesResponse{}, changesArgs()),
		contract(&mail.IdentitySet{AccountID: accountID}, &mail.IdentitySetResponse{}, setArgs()),
		contract(&mail.EmailSubmissionGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &mail.EmailSubmissionGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&mail.EmailSubmissionChanges{AccountID: accountID, SinceState: state}, &mail.EmailSubmissionChangesResponse{}, changesArgs()),
		contract(&mail.EmailSubmissionSet{AccountID: accountID}, &mail.EmailSubmissionSetResponse{}, setArgs()),
		contract(&mail.EmailSubmissionQuery{AccountID: accountID}, &mail.EmailSubmissionQueryResponse{}, queryArgs()),
		contract(&mail.EmailSubmissionQueryChanges{AccountID: accountID, SinceQueryState: queryState}, &mail.EmailSubmissionQueryChangesResponse{}, queryChangesArgs()),
		contract(&mail.VacationResponseGet{AccountID: accountID, IDs: []jmap.ID{"singleton"}}, &mail.VacationResponseGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&mail.VacationResponseSet{AccountID: accountID}, &mail.VacationResponseSetResponse{}, `{"accountId":"acc1","oldState":"state1","newState":"state2","updated":{}}`),
		contract(&mail.MDNSend{AccountID: accountID, IdentityID: objectID, Send: map[jmap.ID]*mail.MDN{}}, &mail.MDNSendResponse{}, `{"accountId":"acc1","sent":{}}`),
		contract(&mail.MDNParse{AccountID: accountID, BlobIDs: []jmap.ID{blobID}}, &mail.MDNParseResponse{}, `{"accountId":"acc1","parsed":{},"notParsable":[],"notFound":[]}`),

		contract(&quota.Get{AccountID: accountID, IDs: []jmap.ID{objectID}}, &quota.GetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&quota.Changes{AccountID: accountID, SinceState: state}, &quota.ChangesResponse{}, changesArgs()),
		contract(&quota.Query{AccountID: accountID}, &quota.QueryResponse{}, queryArgs()),
		contract(&quota.QueryChanges{AccountID: accountID, SinceQueryState: queryState}, &quota.QueryChangesResponse{}, queryChangesArgs()),

		contract(&sharing.PrincipalGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &sharing.PrincipalGetResponse{}, `{"state":"state2","list":[],"notFound":[]}`),
		contract(&sharing.PrincipalChanges{AccountID: accountID, SinceState: state}, &sharing.PrincipalChangesResponse{}, stateChangesArgs()),
		contract(&sharing.PrincipalSet{AccountID: accountID}, &sharing.PrincipalSetResponse{}, stateSetArgs()),
		contract(&sharing.PrincipalQuery{AccountID: accountID}, &sharing.PrincipalQueryResponse{}, stateQueryArgs()),
		contract(&sharing.PrincipalQueryChanges{AccountID: accountID, SinceQueryState: queryState}, &sharing.PrincipalQueryChangesResponse{}, stateQueryChangesArgs()),
		contract(&sharing.ShareNotificationGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &sharing.ShareNotificationGetResponse{}, `{"state":"state2","list":[],"notFound":[]}`),
		contract(&sharing.ShareNotificationChanges{AccountID: accountID, SinceState: state}, &sharing.ShareNotificationChangesResponse{}, stateChangesArgs()),
		contract(&sharing.ShareNotificationSet{AccountID: accountID}, &sharing.ShareNotificationSetResponse{}, `{"oldState":"state1","newState":"state2","destroyed":[]}`),

		contract(&sieve.ScriptGet{AccountID: accountID, IDs: []jmap.ID{objectID}}, &sieve.ScriptGetResponse{}, `{"accountId":"acc1","state":"state2","list":[],"notFound":[]}`),
		contract(&sieve.ScriptSet{AccountID: accountID}, &sieve.ScriptSetResponse{}, setArgs()),
		contract(&sieve.ScriptQuery{AccountID: accountID}, &sieve.ScriptQueryResponse{}, queryArgs()),
		contract(&sieve.ScriptValidate{AccountID: accountID, BlobID: blobID}, &sieve.ScriptValidateResponse{}, `{"accountId":"acc1","error":null}`),
	}
}

func contract(method jmap.Method, response jmap.MethodResponse, responseArgs string) methodContract {
	return methodContract{
		name:         method.Name(),
		method:       method,
		responseType: reflect.TypeOf(response),
		responseArgs: responseArgs,
	}
}

func contractResponseJSON(t *testing.T, contracts []methodContract) string {
	t.Helper()

	responses := make([]json.RawMessage, 0, len(contracts))
	for i, contract := range contracts {
		callID := callIDForIndex(i)
		tuple, err := json.Marshal([]json.RawMessage{
			json.RawMessage(strconvQuote(contract.name)),
			json.RawMessage(contract.responseArgs),
			json.RawMessage(strconvQuote(callID)),
		})
		if err != nil {
			t.Fatalf("marshal response tuple for %s: %v", contract.name, err)
		}
		responses = append(responses, tuple)
	}

	body, err := json.Marshal(struct {
		MethodResponses []json.RawMessage `json:"methodResponses"`
		SessionState    string            `json:"sessionState"`
	}{
		MethodResponses: responses,
		SessionState:    "session-state-2",
	})
	if err != nil {
		t.Fatalf("marshal contract response: %v", err)
	}
	return string(body)
}

func callIDForIndex(i int) string {
	return strings.ToLower(strconv.FormatInt(int64(i), 16))
}

func strconvQuote(s string) string {
	return strconv.Quote(s)
}

func changesArgs() string {
	return `{"accountId":"acc1","oldState":"state1","newState":"state2","hasMoreChanges":false,"created":[],"updated":[],"destroyed":[]}`
}

func setArgs() string {
	return `{"accountId":"acc1","oldState":"state1","newState":"state2","created":{},"updated":{},"destroyed":[]}`
}

func queryArgs() string {
	return `{"accountId":"acc1","queryState":"query2","canCalculateChanges":true,"position":0,"ids":[]}`
}

func queryChangesArgs() string {
	return `{"accountId":"acc1","oldQueryState":"query1","newQueryState":"query2","removed":[],"added":[]}`
}

func copyArgs() string {
	return `{"fromAccountId":"acc2","accountId":"acc1","oldState":"state1","newState":"state2","created":{}}`
}

func stateChangesArgs() string {
	return `{"oldState":"state1","newState":"state2","hasMoreChanges":false,"created":[],"updated":[],"destroyed":[]}`
}

func stateSetArgs() string {
	return `{"oldState":"state1","newState":"state2","created":{},"updated":{},"destroyed":[]}`
}

func stateQueryArgs() string {
	return `{"queryState":"query2","canCalculateChanges":true,"position":0,"ids":[]}`
}

func stateQueryChangesArgs() string {
	return `{"oldQueryState":"query1","newQueryState":"query2","removed":[],"added":[]}`
}

func containsURI(uris []jmap.URI, want jmap.URI) bool {
	return slices.Contains(uris, want)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func jsonResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
		Body: io.NopCloser(strings.NewReader(body)),
	}
}

func textResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header: http.Header{
			"Content-Type": []string{"text/plain"},
		},
		Body: io.NopCloser(strings.NewReader(body)),
	}
}

# jmap-go

[![CI](https://github.com/pr0ton11/jmap-go/actions/workflows/ci.yml/badge.svg)](https://github.com/pr0ton11/jmap-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/pr0ton11/jmap-go.svg)](https://pkg.go.dev/github.com/pr0ton11/jmap-go)
[![Go Version](https://img.shields.io/github/go-mod/go-version/pr0ton11/jmap-go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Go client library implementing all 13 JMAP specifications from
[jmap.io](https://jmap.io/spec.html). Uses Go generics for type-safe
method invocations instead of global registries.

## Supported specifications

| RFC | Specification | Package |
|-----|---------------|---------|
| RFC 8620 | JMAP Core | `jmap` (root) |
| RFC 8887 | JMAP WebSocket | `jmap` (root) |
| RFC 9749 | VAPID Push | `jmap` (root) |
| RFC 9404 | Blob Management | `blob/` |
| RFC 9425 | Quotas | `quota/` |
| RFC 9670 | Sharing | `sharing/` |
| RFC 8621 | JMAP Mail | `mail/` |
| RFC 9007 | MDN | `mail/` |
| RFC 9219 | S/MIME Verification | `mail/` |
| RFC 9661 | Sieve Scripts | `sieve/` |
| RFC 9610 | JMAP Contacts | `contacts/` |
| RFC 9553 | JSContact | `contacts/` |
| draft-ietf-jmap-calendars-26 | JMAP Calendars | `calendar/` |
| draft-ietf-calext-jscalendarbis-15 | JSCalendar | `calendar/` |
| Stalwart | Management schema (`urn:stalwart:jmap`) | `stalwart/` |

## Installation

```sh
go get github.com/pr0ton11/jmap-go
```

Import sub-packages as needed:

```go
import (
    jmap "github.com/pr0ton11/jmap-go"
    "github.com/pr0ton11/jmap-go/mail"
    "github.com/pr0ton11/jmap-go/contacts"
    "github.com/pr0ton11/jmap-go/calendar"
    "github.com/pr0ton11/jmap-go/stalwart"
)
```

## Quick start

### Register capabilities

Before making requests, register the capabilities and method response
types your application uses. Each sub-package provides a `Register()`
function. The root package provides `RegisterAll()` for its own types
(Core, Push, WebSocket, VAPID).

```go
// Register root capabilities (Core, Push, WebSocket, VAPID)
jmap.RegisterAll()

// Register sub-package capabilities as needed
mail.Register()
contacts.Register()
calendar.Register()

// Register Stalwart management object methods as needed
stalwart.RegisterTypes("Account", "Domain")
```

### Create a client

```go
client := &jmap.Client{
    SessionEndpoint: "https://mail.example.com/.well-known/jmap",
}

// Authenticate with Basic auth
client.WithBasicAuth("user@example.com", "password")

// Or with a Bearer token
client.WithAccessToken("your-oauth2-token")

// Or discover the session endpoint via DNS SRV
endpoint, err := jmap.Discover("example.com")
if err != nil {
    log.Fatal(err)
}
client.SessionEndpoint = endpoint
```

### Fetch mailboxes

```go
req := &jmap.Request{}
jmap.Invoke[*mail.MailboxGet, *mail.MailboxGetResponse](req, &mail.MailboxGet{
    AccountID: accountID,
})

resp, err := client.Do(req)
if err != nil {
    log.Fatal(err)
}

mailboxes, err := jmap.GetInvocation[*mail.MailboxGetResponse](resp, 0)
if err != nil {
    log.Fatal(err)
}

for _, mb := range mailboxes.List {
    fmt.Printf("%s: %s (%d total, %d unread)\n",
        mb.ID, mb.Name, mb.TotalEmails, mb.UnreadEmails)
}
```

### Query emails

```go
req := &jmap.Request{}
jmap.Invoke[*mail.EmailQuery, *mail.EmailQueryResponse](req, &mail.EmailQuery{
    AccountID: accountID,
    Filter: &mail.EmailFilter{
        InMailbox: &inboxID,
    },
    Sort: []*mail.EmailSort{{
        Property:    "receivedAt",
        IsAscending: false,
    }},
    Limit: 10,
})

resp, err := client.Do(req)
if err != nil {
    log.Fatal(err)
}

result, err := jmap.GetInvocation[*mail.EmailQueryResponse](resp, 0)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Found %d emails\n", result.Total)
```

### Batch requests

JMAP supports multiple method calls in a single request. Each `Invoke`
call appends to the request and returns a call ID that maps to the
response index.

```go
req := &jmap.Request{}

// Call 0: get mailboxes
jmap.Invoke[*mail.MailboxGet, *mail.MailboxGetResponse](req, &mail.MailboxGet{
    AccountID: accountID,
})

// Call 1: query emails
jmap.Invoke[*mail.EmailQuery, *mail.EmailQueryResponse](req, &mail.EmailQuery{
    AccountID: accountID,
    Limit:     50,
})

resp, err := client.Do(req)
if err != nil {
    log.Fatal(err)
}

// Retrieve each response by index
mailboxes, _ := jmap.GetInvocation[*mail.MailboxGetResponse](resp, 0)
emails, _ := jmap.GetInvocation[*mail.EmailQueryResponse](resp, 1)
```

### Upload and download blobs

```go
// Upload a file
upload, err := client.Upload(accountID, fileReader)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Uploaded blob: %s (%d bytes)\n", upload.BlobID, upload.Size)

// Download a blob
reader, err := client.Download(accountID, blobID)
if err != nil {
    log.Fatal(err)
}
defer reader.Close()
```

### Stalwart management objects

Stalwart exposes management and configuration objects through the
`urn:stalwart:jmap` capability. Object method names use an `x:` prefix on
the wire, for example `x:Domain/get`.

```go
stalwart.RegisterTypes("Domain")

req := &jmap.Request{}
jmap.Invoke[*stalwart.Get, *stalwart.GetResponse](req,
    stalwart.NewGet("Domain", "example.com"))

resp, err := client.Do(req)
if err != nil {
    log.Fatal(err)
}

domains, err := jmap.GetInvocation[*stalwart.GetResponse](resp, 0)
if err != nil {
    log.Fatal(err)
}

for _, domain := range domains.List {
    fmt.Println((*domain)["name"])
}
```

### WebSocket transport

```go
ctx := context.Background()

ws := &jmap.WebSocketClient{
    Client: client,
    PushHandler: func(change *jmap.StateChange) {
        fmt.Printf("State change: %+v\n", change)
    },
}
if err := ws.Connect(ctx); err != nil {
    log.Fatal(err)
}
defer ws.Close()

// Send a request over WebSocket
resp, err := ws.Do(ctx, req)
if err != nil {
    log.Fatal(err)
}

// Enable push notifications
err = ws.EnablePush(ctx, []jmap.EventType{"Email", "Mailbox"}, "")
if err != nil {
    log.Fatal(err)
}
```

### EventSource push

```go
es := &jmap.EventSource{
    Client:          client,
    Events:          []jmap.EventType{"Email", "Mailbox"},
    CloseAfterState: true,
    Handler: func(change *jmap.StateChange) {
        fmt.Printf("State change: %+v\n", change)
    },
}
if err := es.Listen(); err != nil {
    log.Fatal(err)
}
```

## Architecture

```
Session (GET)
  → discover capabilities + account URLs
    → build Request with Invoke[M, R]
      → POST JSON to APIURL (or send over WebSocket)
        → typed Response with GetInvocation[R]
```

The library uses Go generics (`Invoke[M Method, R MethodResponse]` and
`GetInvocation[R MethodResponse]`) for compile-time type safety. Internal
registries exist only for deserializing polymorphic server JSON responses.

Sub-packages export `Register()` functions that must be called explicitly
before making requests — there are no `init()` side effects.

## Extending with custom types

The generic architecture makes it straightforward to add custom JMAP
method types (e.g. for vendor-specific extensions):

```go
// Define your method and response types
type MyCustomGet struct {
    AccountID jmap.ID `json:"accountId"`
}

func (m *MyCustomGet) Name() string      { return "MyCustom/get" }
func (m *MyCustomGet) Requires() []jmap.URI { return []jmap.URI{"urn:vendor:custom"} }

type MyCustomGetResponse struct {
    List []MyCustomObject `json:"list"`
}

func (r *MyCustomGetResponse) Name() string { return "MyCustom/get" }

// Register for deserialization
func init() {
    jmap.RegisterMethod("MyCustom/get", func() jmap.MethodResponse {
        return &MyCustomGetResponse{}
    })
}

// Use with full type safety
req := &jmap.Request{}
jmap.Invoke[*MyCustomGet, *MyCustomGetResponse](req, &MyCustomGet{
    AccountID: accountID,
})
```

## Development

All commands use [just](https://github.com/casey/just):

```sh
just              # default: lint + test + build
just build        # build all packages
just test         # run tests with -race
just test-single Name  # run a single test
just test-verbose # verbose test output
just lint         # gofmt + go vet + go fix + golangci-lint
just vulncheck    # check for known vulnerabilities
just coverage     # print test coverage
just check        # full CI gate (lint + test + vulncheck)
just tidy         # go mod tidy
just clean        # remove build artifacts
```

## License

MIT

package jmap

import "time"

// PushSubscription represents a server-side push notification subscription
// (RFC 8620 Section 7.2).
type PushSubscription struct {
	// ID is the server-assigned identifier for this subscription.
	ID ID `json:"id,omitempty"`

	// DeviceClientID is a client-supplied identifier for the device.
	DeviceClientID string `json:"deviceClientId,omitempty"`

	// URL is the endpoint to deliver push notifications to.
	URL string `json:"url,omitempty"`

	// Keys contains the encryption keys for push delivery.
	Keys *PushKeys `json:"keys,omitempty"`

	// VerificationCode is set by the client after receiving a
	// PushVerification request.
	VerificationCode string `json:"verificationCode,omitempty"`

	// Expires is when this subscription will expire.
	Expires *time.Time `json:"expires,omitempty"`

	// Types lists the event types to subscribe to.
	Types []string `json:"types,omitempty"`
}

// PushKeys contains the P-256 ECDH encryption keys for push notifications.
type PushKeys struct {
	// Public is the P-256 ECDH public key, base64url-encoded.
	Public string `json:"p256dh"`

	// Auth is the authentication secret, base64url-encoded.
	Auth string `json:"auth"`
}

// PushVerification is sent by the server to the push subscription URL
// to verify ownership.
type PushVerification struct {
	// Type MUST be "PushVerification".
	Type string `json:"@type"`

	// PushSubscriptionID is the ID of the subscription being verified.
	PushSubscriptionID string `json:"pushSubscriptionId"`

	// VerificationCode must be set on the subscription to confirm ownership.
	VerificationCode string `json:"verificationCode"`
}

// PushSubscriptionGet retrieves push subscription details
// (RFC 8620 Section 7.2.1).
type PushSubscriptionGet struct {
	IDs        []ID     `json:"ids,omitempty"`
	Properties []string `json:"properties,omitempty"`
}

// Name implements Method.
func (m *PushSubscriptionGet) Name() string { return "PushSubscription/get" }

// Requires implements Method.
func (m *PushSubscriptionGet) Requires() []URI { return []URI{CoreURI} }

// PushSubscriptionGetResponse is the response to PushSubscription/get.
type PushSubscriptionGetResponse struct {
	List     []*PushSubscription `json:"list,omitempty"`
	NotFound []ID                `json:"notFound,omitempty"`
}

// Name implements MethodResponse.
func (r *PushSubscriptionGetResponse) Name() string { return "PushSubscription/get" }

// PushSubscriptionSet creates, updates, or destroys push subscriptions
// (RFC 8620 Section 7.2.2).
type PushSubscriptionSet struct {
	Create  map[ID]*PushSubscription `json:"create,omitempty"`
	Update  map[ID]*Patch            `json:"update,omitempty"`
	Destroy []ID                     `json:"destroy,omitempty"`
}

// Name implements Method.
func (m *PushSubscriptionSet) Name() string { return "PushSubscription/set" }

// Requires implements Method.
func (m *PushSubscriptionSet) Requires() []URI { return []URI{CoreURI} }

// PushSubscriptionSetResponse is the response to PushSubscription/set.
type PushSubscriptionSetResponse struct {
	Created      map[ID]*PushSubscription `json:"created,omitempty"`
	Updated      map[ID]*PushSubscription `json:"updated,omitempty"`
	Destroyed    []ID                     `json:"destroyed,omitempty"`
	NotCreated   map[ID]*SetError         `json:"notCreated,omitempty"`
	NotUpdated   map[ID]*SetError         `json:"notUpdated,omitempty"`
	NotDestroyed map[ID]*SetError         `json:"notDestroyed,omitempty"`
}

// Name implements MethodResponse.
func (r *PushSubscriptionSetResponse) Name() string { return "PushSubscription/set" }

// RegisterPush registers PushSubscription methods.
func RegisterPush() {
	RegisterMethod("PushSubscription/get", func() MethodResponse { return &PushSubscriptionGetResponse{} })
	RegisterMethod("PushSubscription/set", func() MethodResponse { return &PushSubscriptionSetResponse{} })
}

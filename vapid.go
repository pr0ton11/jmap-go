package jmap

// VAPIDCapability represents the urn:ietf:params:jmap:vapid capability
// (RFC 9749) which provides the server's VAPID application server key
// for Web Push authentication.
type VAPIDCapability struct {
	// ApplicationServerKey is the VAPID public key (base64url-encoded).
	ApplicationServerKey string `json:"applicationServerKey"`
}

// URI implements Capability.
func (c *VAPIDCapability) URI() URI { return VAPIDURI }

// New implements Capability.
func (c *VAPIDCapability) New() Capability { return &VAPIDCapability{} }

// RegisterVAPID registers the VAPID capability.
func RegisterVAPID() {
	RegisterCapability(&VAPIDCapability{})
}

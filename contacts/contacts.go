// Package contacts implements the JMAP Contacts protocol (RFC 9610),
// providing AddressBook and ContactCard data types and methods,
// with the JSContact Card data model (RFC 9553).
package contacts

import (
	jmap "github.com/pr0ton11/jmap-go"
)

// Capability represents the urn:ietf:params:jmap:contacts
// capability (RFC 9610 Section 2).
type Capability struct{}

// URI implements jmap.Capability.
func (c *Capability) URI() jmap.URI { return jmap.ContactsURI }

// New implements jmap.Capability.
func (c *Capability) New() jmap.Capability { return &Capability{} }

// Register registers all contacts capabilities and methods with the
// jmap package. Must be called before using contacts types.
func Register() {
	jmap.RegisterCapability(&Capability{})

	jmap.RegisterMethod("AddressBook/get", func() jmap.MethodResponse { return &AddressBookGetResponse{} })
	jmap.RegisterMethod("AddressBook/changes", func() jmap.MethodResponse { return &AddressBookChangesResponse{} })
	jmap.RegisterMethod("AddressBook/set", func() jmap.MethodResponse { return &AddressBookSetResponse{} })

	jmap.RegisterMethod("ContactCard/get", func() jmap.MethodResponse { return &ContactCardGetResponse{} })
	jmap.RegisterMethod("ContactCard/changes", func() jmap.MethodResponse { return &ContactCardChangesResponse{} })
	jmap.RegisterMethod("ContactCard/set", func() jmap.MethodResponse { return &ContactCardSetResponse{} })
	jmap.RegisterMethod("ContactCard/query", func() jmap.MethodResponse { return &ContactCardQueryResponse{} })
	jmap.RegisterMethod("ContactCard/queryChanges", func() jmap.MethodResponse { return &ContactCardQueryChangesResponse{} })
	jmap.RegisterMethod("ContactCard/copy", func() jmap.MethodResponse { return &ContactCardCopyResponse{} })
}

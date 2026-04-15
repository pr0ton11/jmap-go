package contacts

// JSContact Card data model (RFC 9553).
// This file defines the sub-types used by the ContactCard type.

// NameComponent represents a component of a contact's name (RFC 9553 Section 2.2.1).
type NameComponent struct {
	// Type is the type of name component, e.g. "given", "surname", "prefix", "suffix".
	Type string `json:"type"`

	// Value is the value of the name component.
	Value string `json:"value"`

	// Phonetic is the phonetic representation of the name component.
	Phonetic *string `json:"phonetic,omitempty"`
}

// NickName represents a nickname for a contact (RFC 9553 Section 2.2.2).
type NickName struct {
	// Name is the nickname value.
	Name string `json:"name"`

	// Contexts maps context labels to true, e.g. "private", "work".
	Contexts map[string]bool `json:"contexts,omitempty"`
}

// Organization represents an organization affiliation (RFC 9553 Section 2.2.3).
type Organization struct {
	// Name is the organization name.
	Name string `json:"name"`

	// Units is the list of organizational units.
	Units []*OrgUnit `json:"units,omitempty"`
}

// OrgUnit represents an organizational unit within an Organization.
type OrgUnit struct {
	// Name is the unit name.
	Name string `json:"name"`

	// SortAs is the sort string for the unit.
	SortAs *string `json:"sortAs,omitempty"`
}

// Title represents a job title or role (RFC 9553 Section 2.2.4).
type Title struct {
	// Type is "title" or "role".
	Type string `json:"type"`

	// Name is the title or role name.
	Name string `json:"name"`

	// OrganizationID links this title to an organization entry.
	OrganizationID *string `json:"organizationId,omitempty"`
}

// EmailAddress represents an email address (RFC 9553 Section 2.3.1).
type EmailAddress struct {
	// Address is the email address.
	Address string `json:"address"`

	// Contexts maps context labels to true, e.g. "private", "work".
	Contexts map[string]bool `json:"contexts,omitempty"`

	// Pref is the preference order (1 = highest).
	Pref *uint32 `json:"pref,omitempty"`

	// Label is a custom label for the email address.
	Label *string `json:"label,omitempty"`
}

// Phone represents a phone number (RFC 9553 Section 2.3.3).
type Phone struct {
	// Number is the phone number.
	Number string `json:"number"`

	// Features maps phone features to true, e.g. "voice", "fax", "text".
	Features map[string]bool `json:"features,omitempty"`

	// Contexts maps context labels to true, e.g. "private", "work".
	Contexts map[string]bool `json:"contexts,omitempty"`

	// Pref is the preference order (1 = highest).
	Pref *uint32 `json:"pref,omitempty"`

	// Label is a custom label for the phone number.
	Label *string `json:"label,omitempty"`
}

// OnlineService represents an online service or messaging handle
// (RFC 9553 Section 2.3.2).
type OnlineService struct {
	// URI is the service URI or handle.
	URI string `json:"uri"`

	// Type is the service type identifier.
	Type string `json:"type"`

	// Label is a custom label for the service.
	Label *string `json:"label,omitempty"`

	// Pref is the preference order (1 = highest).
	Pref *uint32 `json:"pref,omitempty"`

	// Contexts maps context labels to true, e.g. "private", "work".
	Contexts map[string]bool `json:"contexts,omitempty"`
}

// LanguagePref represents a preferred language (RFC 9553 Section 2.2.7).
type LanguagePref struct {
	// Language is the language tag (e.g. "en", "de").
	Language string `json:"language"`

	// Contexts maps context labels to true.
	Contexts map[string]bool `json:"contexts,omitempty"`

	// Pref is the preference order (1 = highest).
	Pref *uint32 `json:"pref,omitempty"`
}

// Address represents a postal address (RFC 9553 Section 2.5.1).
type Address struct {
	// Components is the list of address components.
	Components []*AddressComponent `json:"components,omitempty"`

	// CountryCode is the ISO 3166-1 alpha-2 country code.
	CountryCode *string `json:"countryCode,omitempty"`

	// Coordinates is the geographic coordinates (e.g. "geo:46.77,7.63").
	Coordinates *string `json:"coordinates,omitempty"`

	// TimeZone is the IANA time zone identifier.
	TimeZone *string `json:"timeZone,omitempty"`

	// Contexts maps context labels to true, e.g. "private", "work".
	Contexts map[string]bool `json:"contexts,omitempty"`

	// Pref is the preference order (1 = highest).
	Pref *uint32 `json:"pref,omitempty"`

	// IsOrdered indicates whether the components are ordered.
	IsOrdered bool `json:"isOrdered,omitempty"`

	// DefaultSeparator is the default separator between components.
	DefaultSeparator *string `json:"defaultSeparator,omitempty"`

	// FullAddress is the full address as a single string.
	FullAddress *string `json:"fullAddress,omitempty"`
}

// AddressComponent represents a component of a postal address.
type AddressComponent struct {
	// Type is the component type, e.g. "street", "locality", "region",
	// "postcode", "country".
	Type string `json:"type"`

	// Value is the component value.
	Value string `json:"value"`
}

// CryptoKey represents a cryptographic key or certificate
// (RFC 9553 Section 2.6.1).
type CryptoKey struct {
	// URI is the URI of the key resource.
	URI *string `json:"uri,omitempty"`

	// Contexts maps context labels to true.
	Contexts map[string]bool `json:"contexts,omitempty"`

	// Pref is the preference order (1 = highest).
	Pref *uint32 `json:"pref,omitempty"`
}

// Anniversary represents a memorable date (RFC 9553 Section 2.5.2).
type Anniversary struct {
	// Type is the anniversary type, e.g. "birth", "death", "wedding".
	Type string `json:"type"`

	// Date is the date in ISO 8601 format.
	Date string `json:"date"`

	// Place is the place associated with the anniversary.
	Place *string `json:"place,omitempty"`
}

// PersonalInfo represents personal information about a contact
// (RFC 9553 Section 2.8.1).
type PersonalInfo struct {
	// Type is the info type, e.g. "expertise", "hobby", "interest".
	Type string `json:"type"`

	// Value is the info value.
	Value string `json:"value"`

	// Level is the proficiency level, e.g. "high", "medium", "low".
	Level *string `json:"level,omitempty"`
}

// Note represents a free-text note (RFC 9553 Section 2.8.3).
type Note struct {
	// Note is the note text.
	Note string `json:"note"`

	// Created is the timestamp when the note was created.
	Created *string `json:"created,omitempty"`

	// Author is the author of the note.
	Author *Author `json:"author,omitempty"`
}

// Author represents the author of a note.
type Author struct {
	// Name is the author's name.
	Name *string `json:"name,omitempty"`

	// URI is the author's URI.
	URI *string `json:"uri,omitempty"`
}

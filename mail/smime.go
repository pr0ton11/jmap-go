package mail

// SMIMEStatus represents the S/MIME verification status of an email
// (RFC 9219).
type SMIMEStatus string

const (
	// SMIMEUnknown indicates the S/MIME status is unknown.
	SMIMEUnknown SMIMEStatus = "unknown"

	// SMIMESigned indicates the email is S/MIME signed.
	SMIMESigned SMIMEStatus = "signed"

	// SMIMEEncrypted indicates the email is S/MIME encrypted.
	SMIMEEncrypted SMIMEStatus = "encrypted"
)

// SMIMEErrors contains S/MIME verification errors for an email (RFC 9219).
type SMIMEErrors struct {
	// EmailID is the ID of the email with S/MIME errors.
	EmailID string `json:"emailId"`

	// Errors is the list of S/MIME verification error strings.
	Errors []string `json:"errors"`
}

package cstorage

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// ErrNoToken is returned when a call is made without an admin token.
var ErrNoToken = errors.New("cstorage: no admin token set")

// ErrEmptyID is returned when a call is made with an empty account or COS id.
var ErrEmptyID = errors.New("cstorage: empty id")

// ErrInvalidLimit is returned, wrapped, when a Limit is rejected before being
// sent: a limited quota needs a value greater than 0, an unlimited one no
// value.
var ErrInvalidLimit = errors.New("cstorage: invalid limit")

// Error is returned when the service answers with an HTTP error status.
//
// The service answers 401 to an invalid or expired token, but also to
// GetAccountQuota on an account that does not exist.
type Error struct {
	StatusCode int
	// Message is the error sent by the service: a plain text message, such as
	// "Limit should be greater than 0", or the title of a JSON error. It may
	// be empty.
	Message string
	// Violations lists the invalid fields of a JSON error, if any.
	Violations []Violation

	err *zimbraConnector.HTTPError
}

// Violation is an invalid field reported by the service.
type Violation struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	var b strings.Builder

	fmt.Fprintf(&b, "cstorage: HTTP %d", e.StatusCode)

	if e.Message != "" {
		b.WriteString(": " + e.Message)
	}

	for i, v := range e.Violations {
		if i == 0 {
			b.WriteString(" (")
		} else {
			b.WriteString(", ")
		}

		fmt.Fprintf(&b, "%s: %s", v.Field, v.Message)

		if i == len(e.Violations)-1 {
			b.WriteString(")")
		}
	}

	return b.String()
}

// Unwrap returns the underlying *zimbraConnector.HTTPError.
func (e *Error) Unwrap() error {
	return e.err
}

// newError turns an *zimbraConnector.HTTPError into an *Error, and returns
// the other errors unchanged.
func newError(err error) error {
	var httpErr *zimbraConnector.HTTPError
	if !errors.As(err, &httpErr) {
		return err
	}

	e := &Error{StatusCode: httpErr.StatusCode, Message: httpErr.Body, err: httpErr}

	// Some errors are JSON documents: {"status":400,"title":"Constraint
	// Violation","violations":[{"field":...,"message":...}]}.
	var body struct {
		Title      string      `json:"title"`
		Violations []Violation `json:"violations"`
	}

	if strings.HasPrefix(httpErr.Body, "{") && json.Unmarshal([]byte(httpErr.Body), &body) == nil {
		e.Message = body.Title
		e.Violations = body.Violations
	}

	return e
}

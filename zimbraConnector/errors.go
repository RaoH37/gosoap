package zimbraConnector

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// ErrResponseTooLarge is returned, wrapped, when a response body exceeds the
// limit set with SetMaxResponseSize.
var ErrResponseTooLarge = errors.New("response too large")

// maxHTTPErrorBody bounds the size of HTTPError.Body.
const maxHTTPErrorBody = 512

// HTTPError is returned when the server answers with an HTTP error status
// and a body that is not a SOAP fault, for example an error page of a proxy.
type HTTPError struct {
	StatusCode int
	// Body is the beginning of the response body, at most 512 bytes, on a
	// single line: control characters are replaced by spaces.
	Body string
}

func (e *HTTPError) Error() string {
	if e.Body == "" {
		return fmt.Sprintf("HTTP %d", e.StatusCode)
	}

	return fmt.Sprintf("HTTP %d: %s", e.StatusCode, e.Body)
}

func newHTTPError(statusCode int, body []byte) *HTTPError {
	if len(body) > maxHTTPErrorBody {
		body = body[:maxHTTPErrorBody]
	}

	text := strings.ToValidUTF8(string(body), "")
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}

		return r
	}, text)

	return &HTTPError{StatusCode: statusCode, Body: strings.TrimSpace(text)}
}

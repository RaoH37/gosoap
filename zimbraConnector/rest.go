package zimbraConnector

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// ErrEmptyResponse is returned, wrapped, when a REST call expecting a
// response gets an empty body.
var ErrEmptyResponse = errors.New("empty response")

// RESTRequest is a request of a REST API, such as the Carbonio services.
type RESTRequest struct {
	// Method is the HTTP method, e.g. http.MethodGet.
	Method string
	// Path is appended to the connector URL. Its segments must already be
	// escaped.
	Path string
	// Header holds headers added to Content-Type and User-Agent, for example
	// an authentication cookie. Headers are never written in debug traces.
	Header http.Header
	// Body is encoded in JSON when it is not nil. It is used by InvokeREST
	// only.
	Body any
	// BodyReader is sent as is, as a stream. It is used by OpenREST only;
	// set the Content-Type in Header.
	BodyReader io.Reader
	// ContentLength is the size of BodyReader in bytes, when known. Otherwise
	// the body is sent with the chunked transfer encoding, except for
	// *bytes.Buffer, *bytes.Reader and *strings.Reader whose size is known.
	ContentLength int64
	// FromServerRoot appends Path to the root of the connector URL (scheme
	// and host) instead of the full connector URL, e.g. for the
	// /service/home and /service/upload servlets of a connector configured
	// with .../service/soap.
	FromServerRoot bool
}

// InvokeREST sends request to the connector URL followed by request.Path
// (see RESTRequest.FromServerRoot), and
// decodes the JSON reply into response (which may be nil). A 204 status or a
// nil response skips the decoding. A status outside 2xx returns an
// *HTTPError. The connector timeout still applies on top of any deadline
// carried by ctx.
func (connector *Connector) InvokeREST(ctx context.Context, request RESTRequest, response any) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if request.BodyReader != nil {
		return errors.New("InvokeREST does not send RESTRequest.BodyReader: use OpenREST")
	}

	targetURL, err := connector.restURL(request)
	if err != nil {
		return err
	}

	var body io.Reader
	var raw []byte

	if request.Body != nil {
		var err error
		if raw, err = json.Marshal(request.Body); err != nil {
			return fmt.Errorf("failed to encode request: %w", err)
		}

		body = bytes.NewReader(raw)
	}

	if logger := connector.debugLogger(ctx); logger != nil {
		logger.LogAttrs(ctx, slog.LevelDebug, "rest request",
			slog.String("method", request.Method),
			slog.String("path", request.Path),
			slog.String("body", redactBody(raw)))
	}

	return connector.send(ctx, connector.timeout, request.Method, targetURL, body, request.Header, func(res *http.Response) error {
		raw, err := io.ReadAll(connector.limitBody(res.Body))
		if err != nil {
			return fmt.Errorf("HTTP %d: failed to read response: %w", res.StatusCode, err)
		}

		if logger := connector.debugLogger(ctx); logger != nil {
			logger.LogAttrs(ctx, slog.LevelDebug, "rest response",
				slog.String("method", request.Method),
				slog.String("path", request.Path),
				slog.Int("status", res.StatusCode),
				slog.String("body", redactBody(raw)))
		}

		if res.StatusCode < 200 || res.StatusCode > 299 {
			return newHTTPError(res.StatusCode, raw)
		}

		if response == nil || res.StatusCode == http.StatusNoContent {
			return nil
		}

		if len(bytes.TrimSpace(raw)) == 0 {
			return fmt.Errorf("HTTP %d: %w", res.StatusCode, ErrEmptyResponse)
		}

		if err := json.Unmarshal(raw, response); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}

		return nil
	})
}

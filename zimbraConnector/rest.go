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
	// Body is encoded in JSON when it is not nil.
	Body any
}

// InvokeREST sends request to the connector URL followed by request.Path, and
// decodes the JSON reply into response (which may be nil). A 204 status or a
// nil response skips the decoding. A status outside 2xx returns an
// *HTTPError. The connector timeout still applies on top of any deadline
// carried by ctx.
func (connector *Connector) InvokeREST(ctx context.Context, request RESTRequest, response any) error {
	if ctx == nil {
		ctx = context.Background()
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

	return connector.send(ctx, request.Method, connector.url+request.Path, body, request.Header, func(res *http.Response) error {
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

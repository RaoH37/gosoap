package zimbraConnector

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
)

// RESTStream is the response of OpenREST. It reads the response body as it
// arrives from the server and must be closed by the caller.
type RESTStream struct {
	io.ReadCloser
	StatusCode int
	Header     http.Header
	// ContentType is the Content-Type header, e.g. "text/plain".
	ContentType string
	// ContentLength is the size of the body in bytes, or -1 when unknown.
	ContentLength int64
	// ContentDisposition is the Content-Disposition header, if any. Filename
	// returns the file name it carries.
	ContentDisposition string
}

// Filename returns the file name carried by the Content-Disposition header
// (filename or RFC 2231 filename* parameter), or "" when there is none.
func (s *RESTStream) Filename() string {
	if s.ContentDisposition == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(s.ContentDisposition)
	if err != nil {
		return ""
	}

	return params["filename"]
}

// OpenREST sends request and returns the response body as a stream, without
// decoding it. It is meant for large or binary content: downloads of
// messages and attachments, uploads.
//
// Unlike InvokeREST:
//   - neither the connector timeout nor the limit of SetMaxResponseSize
//     apply: ctx alone bounds the call, including the reading of the body;
//   - request.BodyReader, when set, is sent as is, as a stream.
//
// A status outside 2xx returns an *HTTPError, and the body is closed. On
// success the caller must close the returned stream.
func (connector *Connector) OpenREST(ctx context.Context, request RESTRequest) (*RESTStream, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	targetURL, err := connector.restURL(request)
	if err != nil {
		return nil, err
	}

	var body io.Reader
	switch {
	case request.BodyReader != nil:
		body = request.BodyReader
	case request.Body != nil:
		return nil, errors.New("OpenREST does not encode RESTRequest.Body: use BodyReader")
	}

	req, err := http.NewRequestWithContext(ctx, request.Method, targetURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if request.ContentLength > 0 {
		req.ContentLength = request.ContentLength
	}

	if connector.userAgent != "" {
		req.Header.Set("User-Agent", connector.userAgent)
	}

	for key, values := range request.Header {
		req.Header[http.CanonicalHeaderKey(key)] = values
	}

	res, err := connector.client.Load().Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if logger := connector.debugLogger(ctx); logger != nil {
		logger.LogAttrs(ctx, slog.LevelDebug, "rest stream",
			slog.String("method", request.Method),
			slog.String("path", request.Path),
			slog.Int("status", res.StatusCode),
			slog.Int64("length", res.ContentLength))
	}

	if res.StatusCode < 200 || res.StatusCode > 299 {
		raw, _ := io.ReadAll(io.LimitReader(res.Body, maxHTTPErrorBody))
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, maxDrainSize))
		_ = res.Body.Close()

		return nil, newHTTPError(res.StatusCode, raw)
	}

	return &RESTStream{
		ReadCloser:         res.Body,
		StatusCode:         res.StatusCode,
		Header:             res.Header,
		ContentType:        res.Header.Get("Content-Type"),
		ContentLength:      res.ContentLength,
		ContentDisposition: res.Header.Get("Content-Disposition"),
	}, nil
}

// restURL returns the URL of request: the connector URL followed by
// request.Path, or the server root (scheme and host) followed by
// request.Path when request.FromServerRoot is set.
func (connector *Connector) restURL(request RESTRequest) (string, error) {
	if !request.FromServerRoot {
		return connector.url + request.Path, nil
	}

	base, err := url.Parse(connector.url)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return "", fmt.Errorf("invalid connector URL %q", connector.url)
	}

	return base.Scheme + "://" + base.Host + request.Path, nil
}

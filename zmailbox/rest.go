package zmailbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"

	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// maxUploadResponseSize bounds the response of the upload servlet, which
// only holds a status and the upload ids.
const maxUploadResponseSize = 64 << 10

// ErrInvalidUploadResponse is returned, wrapped, when the response of the
// upload servlet cannot be parsed.
var ErrInvalidUploadResponse = errors.New("invalid upload response")

// GetMessageContent returns the raw RFC 822 content (.eml) of the message
// id, read from the server as a stream: the caller must close it. It is
// served by the /service/home servlet, authenticated by the current token.
//
// Neither the client timeout nor WithMaxResponseSize apply: bound the
// download with WithContext. An unknown message returns an
// *zimbraConnector.HTTPError with status 404.
func (s *ZMailbox) GetMessageContent(id string) (io.ReadCloser, error) {
	return s.openHome(url.Values{"id": {id}})
}

// GetAttachment returns the MIME part part (MimePart.Part, e.g. "2" or
// "2.1") of the message id, read from the server as a stream: the caller
// must close it. The stream also gives the content type, the size when known
// and the file name (RESTStream.Filename).
//
// Neither the client timeout nor WithMaxResponseSize apply: bound the
// download with WithContext. An unknown part returns an
// *zimbraConnector.HTTPError with status 400 on Carbonio.
func (s *ZMailbox) GetAttachment(id string, part string) (*zimbraConnector.RESTStream, error) {
	return s.openHome(url.Values{"id": {id}, "part": {part}})
}

func (s *ZMailbox) openHome(query url.Values) (*zimbraConnector.RESTStream, error) {
	stream, err := s.Connector.OpenREST(s.context(), zimbraConnector.RESTRequest{
		Method:         http.MethodGet,
		Path:           "/service/home/~/?" + query.Encode(),
		Header:         s.authCookieHeader(),
		FromServerRoot: true,
	})
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", query.Encode(), err)
	}

	return stream, nil
}

// UploadFile uploads the content of r under the file name name, and returns
// the upload id ("aid") to reference it in a message, e.g. in
// MsgToSend.Attach.UploadIDs. r is sent as a stream; its size is sent when
// it is known (bytes and strings readers, or an io.Seeker such as *os.File).
// An empty contentType is sent as application/octet-stream.
//
// The upload servlet reports its status in the response body: a failure
// returns an *zimbraConnector.HTTPError with that status, e.g. 401 (not
// authenticated), 413 (file too large) or 204 (no file name).
//
// The client timeout does not apply: bound the upload with WithContext.
func (s *ZMailbox) UploadFile(name string, contentType string, r io.Reader) (string, error) {
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return "", fmt.Errorf("upload %s: invalid content type %q: %w", name, contentType, err)
	}

	// The name goes in the Content-Type, encoded per RFC 2231 when it is not
	// ASCII, which is what the servlet decodes correctly.
	params["name"] = name
	contentType = mime.FormatMediaType(mediaType, params)
	if contentType == "" {
		return "", fmt.Errorf("upload %s: cannot encode the file name", name)
	}

	header := s.authCookieHeader()
	header.Set("Content-Type", contentType)

	stream, err := s.Connector.OpenREST(s.context(), zimbraConnector.RESTRequest{
		Method:         http.MethodPost,
		Path:           "/service/upload?fmt=extended,raw",
		Header:         header,
		BodyReader:     r,
		ContentLength:  remainingLength(r),
		FromServerRoot: true,
	})
	if err != nil {
		return "", fmt.Errorf("upload %s: %w", name, err)
	}
	defer stream.Close()

	raw, err := io.ReadAll(io.LimitReader(stream, maxUploadResponseSize))
	if err != nil {
		return "", fmt.Errorf("upload %s: failed to read response: %w", name, err)
	}

	aid, err := parseUploadResponse(raw)
	if err != nil {
		return "", fmt.Errorf("upload %s: %w", name, err)
	}

	return aid, nil
}

// uploadedFile is an element of the extended upload response.
type uploadedFile struct {
	AttachmentID string `json:"aid"`
}

// parseUploadResponse parses the response of the upload servlet with
// fmt=extended,raw: `200,'null',[{"aid":...}]` on success, `<status>,'null'`
// on failure.
func parseUploadResponse(raw []byte) (string, error) {
	raw = bytes.TrimSpace(raw)

	statusText, rest, found := bytes.Cut(raw, []byte(","))
	status, err := strconv.Atoi(string(statusText))
	if !found || err != nil {
		return "", fmt.Errorf("%w: %.100q", ErrInvalidUploadResponse, raw)
	}

	if status != http.StatusOK {
		return "", &zimbraConnector.HTTPError{StatusCode: status, Body: string(bytes.TrimSpace(rest))}
	}

	// Skip the quoted request id, then the comma before the upload list.
	if len(rest) == 0 || rest[0] != '\'' {
		return "", fmt.Errorf("%w: %.100q", ErrInvalidUploadResponse, raw)
	}

	end := bytes.IndexByte(rest[1:], '\'')
	if end < 0 {
		return "", fmt.Errorf("%w: %.100q", ErrInvalidUploadResponse, raw)
	}

	list := bytes.TrimPrefix(bytes.TrimSpace(rest[end+2:]), []byte(","))

	var files []uploadedFile
	if err := json.Unmarshal(list, &files); err != nil || len(files) == 0 || files[0].AttachmentID == "" {
		return "", fmt.Errorf("%w: %.100q", ErrInvalidUploadResponse, raw)
	}

	return files[0].AttachmentID, nil
}

// remainingLength returns the number of bytes left in r when it can be known
// without reading it, or 0.
func remainingLength(r io.Reader) int64 {
	switch v := r.(type) {
	case interface{ Len() int }:
		return int64(v.Len())
	case io.Seeker:
		current, err := v.Seek(0, io.SeekCurrent)
		if err != nil {
			return 0
		}

		end, err := v.Seek(0, io.SeekEnd)
		if err != nil {
			return 0
		}

		if _, err := v.Seek(current, io.SeekStart); err != nil {
			return 0
		}

		return max(end-current, 0)
	}

	return 0
}

// authCookieHeader returns the headers authenticating a REST call with the
// current token. Headers are never written in debug traces.
func (s *ZMailbox) authCookieHeader() http.Header {
	header := http.Header{}
	if token := s.GetToken(); token != "" {
		header.Set("Cookie", "ZM_AUTH_TOKEN="+token)
	}

	return header
}

package zimbraConnector

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRedactBody(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "admin auth request",
			in:   `{"Body":{"AuthRequest":{"name":"admin@example.com","password":"p4ss","_jsns":"urn:zimbraAdmin"}}}`,
			want: `{"Body":{"AuthRequest":{"_jsns":"urn:zimbraAdmin","name":"admin@example.com","password":"***"}}}`,
		},
		{
			name: "header token",
			in:   `{"Header":{"context":{"_jsns":"urn:zimbra","authToken":"0_abc_def"}},"Body":{}}`,
			want: `{"Body":{},"Header":{"context":{"_jsns":"urn:zimbra","authToken":"***"}}}`,
		},
		{
			name: "auth response token nodes",
			in:   `{"Body":{"AuthResponse":{"authToken":[{"_content":"0_abc_def"}],"lifetime":43200000}}}`,
			want: `{"Body":{"AuthResponse":{"authToken":"***","lifetime":43200000}}}`,
		},
		{
			name: "preauth node",
			in:   `{"preauth":{"timestamp":1,"expires":0,"_content":"hmac"},"account":{"by":"name","_content":"user@example.com"}}`,
			want: `{"account":{"_content":"user@example.com","by":"name"},"preauth":"***"}`,
		},
		{
			name: "change password",
			in:   `{"oldPassword":"old","password":"new","newPassword":"new"}`,
			want: `{"newPassword":"***","oldPassword":"***","password":"***"}`,
		},
		{
			name: "grant password and access key",
			in:   `{"grant":[{"gt":"guest","d":"guest@example.com","pw":"p4ss"},{"gt":"key","key":"k3y"}]}`,
			want: `{"grant":[{"d":"guest@example.com","gt":"guest","pw":"***"},{"gt":"key","key":"***"}]}`,
		},
		{
			name: "sensitive attributes",
			in: `{"a":[{"n":"userPassword","_content":"p4ss"},{"n":"zimbraPreAuthKey","_content":"k3y"},` +
				`{"n":"zimbraAuthTokenKey","_content":"k3y"},{"n":"displayName","_content":"John"}]}`,
			want: `{"a":[{"_content":"***","n":"userPassword"},{"_content":"***","n":"zimbraPreAuthKey"},` +
				`{"_content":"***","n":"zimbraAuthTokenKey"},{"_content":"John","n":"displayName"}]}`,
		},
		{
			name: "named attributes",
			in:   `{"attr":[{"name":"ldap_root_password","_content":"p4ss"}]}`,
			want: `{"attr":[{"_content":"***","name":"ldap_root_password"}]}`,
		},
		{
			name: "html is not escaped",
			in:   `{"content":"<b>a & b</b>"}`,
			want: `{"content":"<b>a & b</b>"}`,
		},
		{
			name: "not json",
			in:   "<html>\r\n<body>Bad Gateway</body>\n</html>",
			want: "<html> <body>Bad Gateway</body> </html>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redactBody([]byte(tt.in)); got != tt.want {
				t.Errorf("redactBody() =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestRedactBodyTruncates(t *testing.T) {
	long := `{"content":"` + strings.Repeat("é", maxTraceSize) + `"}`

	got := redactBody([]byte(long))

	if !strings.HasSuffix(got, "... (truncated, "+strconv.Itoa(len(long))+" bytes)") {
		t.Errorf("missing truncation marker: %q", got[len(got)-40:])
	}

	if len(got) > maxTraceSize+64 {
		t.Errorf("trace is %d bytes, want at most about %d", len(got), maxTraceSize)
	}

	if !utf8.ValidString(got) {
		t.Error("trace is not valid UTF-8")
	}

	if !strings.HasPrefix(got, `{"content":"éé`) {
		t.Errorf("unexpected trace start: %q", got[:20])
	}
}

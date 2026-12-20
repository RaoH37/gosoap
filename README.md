# gosoap

Go SDK for the Zimbra and Carbonio SOAP APIs (admin and user), and for the
Carbonio Services Storage quota API.

SOAP requests are sent as SOAP serialized in JSON.

## Installation

```sh
go get github.com/RaoH37/gosoap/v2
```

## Packages

| Package | Role |
|---|---|
| `zadmin` | Admin client (port 7071) |
| `zmailbox` | User (mailbox) client |
| `cstorage` | Carbonio Services Storage client (quotas, REST) |
| `zimbraAdmin`, `zimbraAccount`, `zimbraMail` | Request and response types, per SOAP namespace |
| `zimbraCommon` | Shared nodes (`ByNode`, `AttrsNode`, `ZBool`…) and `Token` |
| `zimbraConnector` | SOAP and REST transport, SOAP `Fault` handling |

## Admin client

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/RaoH37/gosoap/v2/zadmin"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

func main() {
	admin := zadmin.NewZAdmin(
		"https://server.domain.tld:7071",
		"admin@domain.tld",
		"secret",
		zadmin.WithTimeout(30*time.Second),
	)

	auth, err := admin.AuthRequest()
	if err != nil {
		log.Fatal(err)
	}
	admin.SetToken(auth.Content.TOKEN[0].Content)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := admin.WithContext(ctx).GetAccountRequest("", "foo@domain.tld", []string{"zimbraMailHost"}, false)
	if zimbraConnector.IsFault(err, "account.NO_SUCH_ACCOUNT") {
		log.Fatal("no such account")
	}
	if err != nil {
		log.Fatal(err)
	}

	for _, account := range resp.Content.Account {
		fmt.Println(account.ID, account.Name)
	}
}
```

## User client

```go
mbox := zmailbox.New(
	"https://server.domain.tld",
	zmailbox.WithAccountByName("user@domain.tld"),
	zmailbox.WithPassword("secret"), // or WithPreauthKey(key), or WithToken(token)
)

auth, err := mbox.AuthRequest()
if err != nil {
	log.Fatal(err)
}
mbox.SetToken(auth.Content.TOKEN[0].Content)

resp, err := mbox.SearchRequest([]string{"message"}, 0, 10, "in:inbox")
if err != nil {
	log.Fatal(err)
}

for _, m := range resp.Content.Messages {
	fmt.Println(m.ID, m.Subject)
}
```

### Detecting changes

`FolderResponse.ImapModSeq` changes whenever a message enters or leaves a
folder, or when its flags, tags or read state change. Keep it between two
`GetFolderRequest` calls, then fetch only what changed:

```go
query := zimbraMail.InFolderQuery("2") + " " + zimbraMail.ModifiedSinceQuery(lastModSeq)

resp, err := mbox.SearchRequest([]string{zimbraMail.SearchTypeMessage}, 0, 1000, query,
	func(req *zimbraMail.SearchRequest) {
		req.Content.ResultMode = zimbraMail.ResultModeModseq // fills m.ModifiedSequence
	})
```

Messages that left the folder are not returned: compare the ids of the folder
(`ResultModeIDs`) to detect them. The server caps `limit` at 1000.

### Change notifications

With `WithSoapSession`, the server reports the changes of the mailbox in the
header of every response, and `NoOpRequest` can wait for them instead of
polling. It works on Carbonio CE, without ActiveSync.

```go
mbox := zmailbox.New("https://server.domain.tld",
	zmailbox.WithToken(token),
	zmailbox.WithSoapSession(func(u zimbraMail.SessionUpdate) {
		if u.Refresh != nil {
			// new session: reload the folders
		}
		for _, n := range u.Notifications {
			// n.Created, n.Modified (messages, folders, tags), n.Deleted.IDList()
		}
	}))

for {
	resp, err := mbox.WithContext(ctx).NoOpRequest(func(req *zimbraMail.NoOpRequest) {
		req.Content.Wait = true
		req.Content.Timeout = 300000 // ms, bounded by the server to [30 s, 20 min]
	})
	if err != nil || resp.Content.WaitDisallowed {
		// back off, or poll GetFolderRequest
	}
}
```

The first call creates the session and answers at once with its refresh.
Notifications are acknowledged on the next call; the handler only sees each
of them once.

### Downloads and uploads

Message contents, attachments and uploads go through the REST servlets of the
server, authenticated by the current token. Bodies are streamed: neither the
client timeout nor `WithMaxResponseSize` apply, bound them with `WithContext`.

```go
eml, err := mbox.WithContext(ctx).GetMessageContent("280") // raw RFC 822
if err != nil {
	log.Fatal(err)
}
defer eml.Close()
_, err = io.Copy(file, eml)

part, err := mbox.GetAttachment("280", "2") // MimePart.Part
// part.ContentType, part.ContentLength, part.Filename()

aid, err := mbox.UploadFile("report.pdf", "application/pdf", file)
msg.Attach = &zimbraMail.AttachmentsToSend{UploadIDs: aid}
```

### Sending without duplicates

A send whose response is lost (connection cut after the server sent the
message) is not safe to replay: the recipient could get the message twice.
Set a send id, stable from one attempt to the next and unique per message; the
server then answers a retry with the result of the first send instead of
sending the message again:

```go
resp, err := mbox.SendMsgRequest(msg, func(r *zimbraMail.SendMsgRequest) {
	r.Content.SendUID = uid // e.g. the id of the message in the outbox
})
```

The server only remembers the last 5 send ids of each mailbox, in memory (they
are lost when it restarts): retry before 5 other messages are sent with a send
id.

## Carbonio storage quotas

Carbonio no longer enforces `zimbraMailQuota`: the quota of accounts and
classes of service is held by the Services Storage service, reached through
the proxy (port 6071 by default). The calls need the admin token of a real
admin account; the token of the `zimbra` user is refused.

```go
storage := cstorage.New("https://proxy.domain.tld:6071", cstorage.WithToken(admin.GetToken()))

quota, err := storage.GetAccountQuota(accountID) // zimbraId
if err != nil {
	log.Fatal(err)
}
fmt.Println(quota.Total.Used, quota.Total.ComputedLimit.Source, quota.Total.ComputedLimit.Value)

err = storage.SetAccountQuota(accountID, cstorage.Limited(10<<30)) // bytes, > 0
err = storage.SetCosQuota(cosID, cstorage.Unlimited())
err = storage.ResetAccountQuota(accountID) // inherit the limit of the COS
err = storage.ResetCosQuota(cosID)         // inherit the global limit
```

Unlike `zimbraMailQuota`, 0 does not mean unlimited: a limit must be greater
than 0, and `Unlimited()` is a distinct type. An HTTP error is returned as a
`*cstorage.Error`. Note that the service answers 401 both to an invalid token
and to an unknown account, and does not check that a COS exists.

## HTTP proxy

By default, the clients use the proxy set in the `HTTPS_PROXY`, `HTTP_PROXY`
and `NO_PROXY` environment variables. `WithProxy` sets it explicitly, in
`zadmin`, `zmailbox` and `cstorage`:

```go
proxyURL, _ := url.Parse("http://user:password@squid.example.com:3128")
zm := zmailbox.New(serverURL, zmailbox.WithProxy(http.ProxyURL(proxyURL)), ...)
```

HTTPS requests are tunneled with `CONNECT`. Use `zimbraConnector.NoProxy` to
connect directly whatever the environment. Only Basic proxy authentication is
supported; for NTLM or Kerberos, pass a suitable client with `WithHTTPClient`.

## Errors

A SOAP fault is returned as a `*zimbraConnector.Fault`. Use
`zimbraConnector.FaultCode(err)` or `zimbraConnector.IsFault(err, code)` to
check the Zimbra error code.

## Concurrency

A client can be shared between goroutines. `WithContext(ctx)` returns a copy
of the client bound to `ctx`.

## Migrating from v1

The module path is now `github.com/RaoH37/gosoap/v2` and the code is split
into sub-packages. The v1 `zsoap.ZAdmin` API is gone: use `zadmin.NewZAdmin`
and `zmailbox.New` instead.

## License

MIT, see [LICENSE](LICENSE).

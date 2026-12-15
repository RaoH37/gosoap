# gosoap

Go SDK for the Zimbra and Carbonio SOAP APIs (admin and user).

Requests are sent as SOAP serialized in JSON.

## Installation

```sh
go get github.com/RaoH37/gosoap/v2
```

## Packages

| Package | Role |
|---|---|
| `zadmin` | Admin client (port 7071) |
| `zmailbox` | User (mailbox) client |
| `zimbraAdmin`, `zimbraAccount`, `zimbraMail` | Request and response types, per SOAP namespace |
| `zimbraCommon` | Shared nodes (`ByNode`, `AttrsNode`, `ZBool`…) and `Token` |
| `zimbraConnector` | Transport and SOAP `Fault` handling |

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

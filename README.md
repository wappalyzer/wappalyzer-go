# Wappalyzer for Go

Official Wappalyzer API v3 client. Requires Go 1.21+.

```sh
go get github.com/wappalyzer/wappalyzer-go
```

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/wappalyzer/wappalyzer-go"
)

func main() {
    client := wappalyzer.New("")
    response, err := client.CreateLookup(context.Background(), map[string]any{"targets": []string{"store.example"}}, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(response.Data)
}
```

The sample returns a Shopify store without a key. For live requests pass a server-side key to New.
Pass a pointer to `wappalyzer.Options` for `IdempotencyKey` and `QuoteID`. Responses contain
`Status`, `Headers` and `Data`. HTTP errors have type `*wappalyzer.APIError`.

Save a unique idempotency key before each billable request and reuse it only for identical retries.
For HTTP 202, wait for the indicated delay and fetch the job by ID.

[API guide and runnable examples](https://www.wappalyzer.com/docs/api/v3/sdks)

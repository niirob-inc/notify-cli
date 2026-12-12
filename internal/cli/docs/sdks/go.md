---
title: "Go"
description: "github.com/niirob-inc/notify-me-go: context-first, no dependencies, Go 1.23+."
sidebar:
  order: 2
---

```sh
go get github.com/niirob-inc/notify-me-go@latest
```

The package name is `notifyme`:

```go
import notifyme "github.com/niirob-inc/notify-me-go"
```

```go
client, err := notifyme.New(os.Getenv("NOTIFY_ME_API_KEY"))
if err != nil {
	return err
}
sent, err := client.Messages.Send(ctx, notifyme.SendOutboundBody{
	ClientRef: "order-1042-shipped", // your id for this send: a retry never sends it twice
	Recipient: notifyme.OutboundRecipientBody{Ref: "cust_1", Phone: notifyme.Ptr("+233200000005")},
	Category:  notifyme.SendOutboundBodyCategoryUtility,
	Content:   notifyme.Content{Sms: &notifyme.SMSContent{SenderId: "YourSender", Text: notifyme.Ptr("Hello")}},
})
```

- Options: `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithMaxRetries`,
  `WithAPIVersion`, `WithOnRequest` (telemetry; never sees the key or bodies).
- Errors: `errors.Is(err, notifyme.ErrRateLimit)` and the other `Err*` kinds,
  or `errors.As` into `*notifyme.APIError` for the status, code, field
  errors, request id and `Retry-After`.
- Lists: `for m, err := range client.Messages.Iterate(ctx, params)`.
- Webhooks: `notifyme.VerifyWebhook(body, r.Header, secret)`.
- Any operation: `client.Do(ctx, method, path, query, body, &out)`.

The source is at [github.com/niirob-inc/notify-me-go](https://github.com/niirob-inc/notify-me-go).

---
title: "Lists and pagination"
description: "Cursor pagination, filters, and following one message live."
sidebar:
  order: 5
---

Lists are newest first and use a cursor: pass `limit`, then the answer's
`nextAfter` as `after` for the next page. There are no page numbers, so a
page never shifts under you.

```sh
curl "https://api.notify.sys.codeinsyt.com/v1/outbound-messages?status=failed&limit=50" \
  -H "Authorization: Bearer $NOTIFY_ME_API_KEY"
```

The SDKs walk the pages lazily:

```ts
for await (const message of notify.messages.iterate({ status: "failed" })) { … }
```

```go
for m, err := range client.Messages.Iterate(ctx, &notifyme.ListOutboundMessagesParams{Status: notifyme.Ptr(notifyme.ListOutboundMessagesParamsStatus("failed"))}) {
	if err != nil {
		return err
	}
	_ = m
}
```

For many messages at once, `POST /v1/outbound-messages/statuses` reads up to
1,000 statuses in one call. To follow one message as it happens,
`GET /v1/outbound-messages/{id}/stream` is a server-sent event stream.

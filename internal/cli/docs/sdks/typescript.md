---
title: "TypeScript"
description: "@codeinsyt/notify for Node, Deno, Bun, Cloudflare Workers and edge functions."
sidebar:
  order: 1
---

Install with your package manager:

```sh
npm install @codeinsyt/notify
pnpm add @codeinsyt/notify
yarn add @codeinsyt/notify
bun add @codeinsyt/notify
deno add jsr:@codeinsyt/notify   # Deno, from JSR
```

The package has no dependencies and ships ESM and CommonJS with its types.
The same release is on [npm](https://www.npmjs.com/package/@codeinsyt/notify)
and [JSR](https://jsr.io/@codeinsyt/notify).

```ts
import { NotifyMe, TestAddresses } from "@codeinsyt/notify"

const notify = new NotifyMe({ apiKey: process.env.NOTIFY_ME_API_KEY })
const sent = await notify.messages.send({
  clientRef: "order-1042-shipped", // your id for this send: a retry never sends it twice
  recipient: { ref: "cust_1", phone: TestAddresses.sms.delivered },
  category: "utility",
  content: { sms: { senderId: "YourSender", text: "Your order is on its way." } },
})
```

- No dependencies; `fetch` only; ESM and CommonJS; Node 20+.
- Every operation is typed from the OpenAPI document; `notify.request(method,
  path, args)` reaches any of them.
- Typed errors with the stable `code`; retries with backoff for idempotent
  requests; `iterate()` for lists; `verifyWebhook()` for webhooks.
- Options: `baseUrl`, `timeoutMs`, `maxRetries`, `apiVersion`.

The package is published to npm and JSR once the release is cut.

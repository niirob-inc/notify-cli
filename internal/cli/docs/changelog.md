---
title: "Changelog"
description: "API versions and notable changes."
---

## 2026-12-12

Additions within API version 2026-12-11; nothing existing changed.

- **SDKs published** (0.1.0): `@codeinsyt/notify` on npm and JSR,
  `codeinsyt-notify` on PyPI and `github.com/niirob-inc/notify-me-go`
  ([SDKs](/sdks/typescript/)).
- **Python SDK** (`codeinsyt-notify`): sync and async clients, passing the same
  conformance suite as TypeScript and Go ([Python](/sdks/python/)).
- **`notify` CLI**: sign in from a terminal, send test messages, tail your
  request log and forward test-mode webhook events to your machine
  ([CLI](/sdks/cli/)).
- **Request logs**: `GET /v1/request-logs` and **Developers › Request logs**
  show every request your keys made in the last 30 days
  ([Request logs](/guides/request-logs/)).
- **Supabase**: send Supabase Auth's SMS codes and emails through notify-me,
  and message people when a row changes ([Supabase](/guides/supabase/)).
- **AI agents**: `/llms.txt`, every page as Markdown, an agent skill, and
  `notify mcp`, an MCP server for using a workspace from an agent
  ([AI agents](/guides/ai-agents/)).
- **Sender IDs**: once we accept a request we register it with the mobile
  networks for you, and it goes live as soon as one approves. Requests show
  a new `registering` state and a `networks` summary of how many have
  approved. An optional `otpUrl` names where one-time codes are used, which
  some networks require before they carry codes.
- **Background batches**: `POST /v1/outbound-batch-jobs` takes the same 1 to
  1,000 items as `POST /v1/outbound-messages/batch` but answers at once;
  `GET /v1/outbound-batch-jobs/{id}` reports how many are handed over and
  each item's result as it lands. The portal's Send page now uses it, so its
  progress bar moves while a large send is accepted. Batches are also
  accepted about twice as fast.

## 2026-12-11 (current API version)

The first dated version. Keys created from now on are pinned to it; send
`Notify-Version` to choose one per request ([Keys, scopes and versions](/start/authentication/)).

- The public OpenAPI document (`/openapi.json`) describes exactly the
  developer API, with examples.
- TypeScript and Go SDKs, sharing one conformance suite.

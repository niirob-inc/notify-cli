---
title: "Python"
description: "codeinsyt-notify: sync and async (asyncio or trio), httpx and pydantic v2, typed, Python 3.10+."
sidebar:
  order: 3
---

Install with your package manager:

```sh
pip install codeinsyt-notify
uv add codeinsyt-notify
poetry add codeinsyt-notify
```

The package is `codeinsyt-notify` on [PyPI](https://pypi.org/project/codeinsyt-notify/);
you import it as `codeinsyt_notify`.

```python
import os
from codeinsyt_notify import Client

with Client(os.environ["NOTIFY_ME_API_KEY"]) as client:
    sent = client.messages.send({
        "clientRef": "order-1042-shipped",  # your id for this send: a retry never sends it twice
        "recipient": {"ref": "cust_1", "phone": "+233200000005"},
        "category": "utility",
        "content": {"sms": {"senderId": "YourSender", "text": "Hello"}},
    })
```

`AsyncClient` has the same calls, awaited: `await client.messages.get(id)`,
`async for m in client.messages.iterate(status="delivered")`.

- Options: `base_url`, `timeout`, `max_retries`, `api_version`,
  `http_client` (your own httpx client), `on_request` (telemetry; never sees
  the key or bodies).
- Inputs: a model from `codeinsyt_notify.models` or a dict with the API's names.
  Responses are pydantic models that keep fields added later.
- Errors: `except codeinsyt_notify.RateLimitError as e` and one class per kind, all
  `APIError` with `status`, `code`, `fields`, `request_id` and
  `retry_after`.
- Webhooks: `codeinsyt_notify.verify_webhook(raw_body, request.headers, secret)`.
- Any operation: `client.request("GET", codeinsyt_notify.path("/v1/outbound-messages/{id}", message_id))`.

The package is published with the first release.

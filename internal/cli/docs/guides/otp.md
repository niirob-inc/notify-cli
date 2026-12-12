---
title: "One-time passcodes"
description: "Send and verify passcodes that notify-me generates, stores hashed and never shows anyone."
sidebar:
  order: 6
---

notify-me makes the code, sends it, and checks it. The plaintext code is never
returned to you or stored.

```sh
curl https://api.notify.sys.codeinsyt.com/v1/otp/send \
  -H "Authorization: Bearer $NOTIFY_ME_API_KEY" -H "Content-Type: application/json" \
  -d '{"from": "YourSender", "to": "+233200000005"}'
# {"otpId": "…", "expiresAt": "…", "batchId": "…"}

curl https://api.notify.sys.codeinsyt.com/v1/otp/verify \
  -H "Authorization: Bearer $NOTIFY_ME_API_KEY" -H "Content-Type: application/json" \
  -d '{"otpId": "…", "code": "123456"}'
# {"verified": true, "reason": "verified", "attemptsLeft": 0}
```

- **Policy:** 6 digits, valid 5 minutes, 3 tries, single use, one send per
  destination per minute (`429` `otp_cooldown`).
- **A wrong, expired or used code** answers `200` with `verified: false`, so
  an attacker cannot tell the cases apart by status.
- **Custom text:** `message` must contain `{code}`.
- **Over WhatsApp:** `"channel": "whatsapp"` with `template` naming an approved
  WhatsApp **authentication** template, synced with
  `POST /v1/templates/whatsapp/sync`. A custom `message` is refused there.
- **Keys:** use a key with only `otp:send` and `otp:verify`; it cannot send
  any other message.

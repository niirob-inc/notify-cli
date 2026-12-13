> **Deprecated.** notify-me is now **Sendgong**. Use [github.com/sendgong/cli](https://github.com/sendgong/cli) (`curl -fsSL https://raw.githubusercontent.com/sendgong/cli/main/install.sh | sh`) instead; this repository is archived and gets no further releases.

# notify

The command line for [notify-me](https://docs.notify.sys.codeinsyt.com):
sign in from a terminal, send test messages, forward test-mode webhook events
to your machine, follow your API request log, and let an AI agent use your
workspace through the Model Context Protocol.

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/niirob-inc/notify-cli/main/install.sh | sh
```

The script downloads the release for your system, checks it against the
release's `SHA256SUMS` and installs `notify` in `~/.local/bin`
(`NOTIFY_INSTALL_DIR` to choose another place, `NOTIFY_VERSION=v0.1.0` for a
given release). Read it first if you like: it is short.

With Go 1.25 or later:

```sh
go install github.com/niirob-inc/notify-cli/cmd/notify@latest
```

Or download an archive for macOS, Linux or Windows (amd64 and arm64) from
[Releases](https://github.com/niirob-inc/notify-cli/releases) and check it:
`shasum -a 256 -c SHA256SUMS --ignore-missing`.

## Use

```sh
notify login                                   # approve the sign-in in the portal
notify trigger delivered                       # a test message with a known outcome
notify listen --forward-to localhost:3000/webhooks
notify logs tail --status errors
claude mcp add notify-me -- notify mcp          # serve your workspace to an AI agent
```

`notify help` lists every command; `notify <command> -h` its options. The
guide: [CLI](https://docs.notify.sys.codeinsyt.com/sdks/cli/) and
[AI agents](https://docs.notify.sys.codeinsyt.com/guides/ai-agents/).

## About this repository

Each release is a snapshot of the CLI's source from the notify-me monorepo,
published here so `go install` works and the binaries can be checked against
the code. Report problems to info@codeinsyt.com.

MIT licensed.


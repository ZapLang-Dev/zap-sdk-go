# zepa-sdk-go — Go SDK for Zepa

Zero-dependency Go (>=1.22) SDK for the
[Zepa](https://zepalang-dev.github.io/Zepa-Docs/) programming language:
CLI client with structured JSON diagnostics + AI-agent tool SDK.

Status: v0.2.0. Requires a `zepa` binary on PATH (or set
`Client.Binary`) — download Zepa v2.12.0 from
https://github.com/hidecard/zepa/releases/tag/v2.12.0 or build from
source. Honest status: the shipped CLI is still the Rust reference
(`self_hosted=false`); full B4 evidence on the renamed code is still
being re-earned, so no B4/full-green claim is made here. The AI-agent
registry governs calls made through it only — it is not an OS sandbox;
native `[permissions]` enforcement is a later increment.

## Install

```bash
go get github.com/ZepaLang-Dev/zepa-sdk-go@v0.2.0
```

## CLI client

```go
import "github.com/ZepaLang-Dev/zepa-sdk-go/zepa"
client := zepa.NewClient() // or set Binary/BinaryArgs/Timeout/Dir
result, err := client.Check(ctx, "./my-api")
if err == nil && !result.OK {
    for _, d := range result.Diagnostics { log.Println(d.Code, d.Message) }
}
client.Run(ctx, "main.zp", "--port", "8080")
client.Test(ctx, "."); client.Build(ctx, ".")
client.Fmt(ctx, "main.zp", true); client.Lint(ctx, "main.zp")
client.Doctor(ctx, "."); client.Version(ctx)
```

| Method | CLI | Result |
|---|---|---|
| Check(path) | `zepa check --json <path>` | parsed diagnostics (schema v1 + legacy), exit 1 = data, exit 2 = error |
| Run(file, args...) | `zepa run <file> [args]` | raw code/stdout/stderr |
| Test(path) / Build(path) | `zepa test/build --json <path>` | JSON envelope when present, else raw |
| Fmt(file, check) | `zepa fmt [--check] --json <file>` | raw result |
| Lint(file) / Doctor(dir) | `zepa lint/doctor --json` | JSON envelope when present |
| Init/Add/Remove/Clean | same-named CLI commands | raw result |
| Version() | `zepa --version` | trimmed string |

Exit contract: 0 ok / 1 diagnostics (data) / 2 usage (`*CliError`).
Context timeout, no shell, output cap (default 8 MiB).

## AI-agent SDK

Deny-by-default tool registry, same contract in every language:

- Tool: name, description, input schema (field -> type), permission,
  timeout, retry, handler.
- Grants are resource-scoped: `fs.read:./data` covers `./data/x`,
  not `./database`; `pure:` covers pure tools. No grant = denied.
- Invalid input = structured `schema_error` naming the missing field,
  never a crash. Unknown tool and step-budget overflow are also data.
- Every call appends an audit event (schema v1): seq, agent/session
  id, tool, input hash, output hash, permission
  (`allowed`/`denied`/`not_checked`), status, error, attempts.
  Secret values are never logged.
- `Replay()` returns the audit sequence for deterministic review.

```go
tools := zepa.NewToolRegistry([]string{"fs.read:./data", "pure:"})
tools.Define(zepa.Tool{Name: "read_note",
    InputSchema: map[string]string{"path": "string"},
    Permission: "fs.read",
    Handler: func(i map[string]any) (any, error) { return i["path"], nil }})
r := tools.Call("read_note", map[string]any{"path": "./data/n.txt"}, "./data/n.txt")
```

Example: `examples/main.go` · Tests: `go test ./...` · MIT.

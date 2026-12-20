# zap-sdk-go — Go SDK for Zap

Zero-dependency Go (>=1.22) SDK for the
[Zap](https://github.com/ZapLang-Dev/ZAP-Docs) programming language:
CLI client with structured JSON diagnostics + AI-agent tool SDK.

Status: v0.2.0 scaffold, not yet published to a registry (name/scope
ownership is owner-gated). Requires a `zap` binary on PATH; native
binary assets for v2.11.19 were still being finalized when this was
written, so build-from-source may be needed. Zap B4 acceptance contract
is certified; `self_hosted=false` (shipped CLI is the Rust reference).
The AI-agent registry governs calls made through it only — it is not
an OS sandbox; native `[permissions]` enforcement is a later increment.

## Install (after publish)

```bash
go get github.com/ZapLang-Dev/zap-sdk-go
```

## CLI client

```go
import "github.com/ZapLang-Dev/zap-sdk-go/zap"
client := zap.NewClient() // or set Binary/Timeout/Dir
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
| check(path) | `zap check --json <path>` | parsed diagnostics (schema v1 + legacy), exit 1 = data, exit 2 = error |
| run(file, args) | `zap run <file> [args]` | raw code/stdout/stderr |
| test(path) / build(path) | `zap test/build --json <path>` | JSON envelope when present, else raw |
| fmt(file, check) | `zap fmt [--check] --json <file>` | changed flag on check |
| lint(file) / doctor(dir) | `zap lint/doctor --json` | JSON envelope when present |
| init/add/remove/clean | same-named CLI commands | raw result |
| version() | `zap --version` | trimmed string |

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
- `replay()` returns the audit sequence for deterministic review.

```go
tools := zap.NewToolRegistry([]string{"fs.read:./data", "pure:"})
tools.Define(zap.Tool{Name: "read_note",
    InputSchema: map[string]string{"path": "string"},
    Permission: "fs.read",
    Handler: func(i map[string]any) (any, error) { return i["path"], nil }})
r := tools.Call("read_note", map[string]any{"path": "./data/n.txt"}, "./data/n.txt")
```

Example: `examples/main.go` · Tests: `go test ./...` · MIT.

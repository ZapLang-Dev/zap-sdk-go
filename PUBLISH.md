# Publish plan — zepa-sdk-go v0.2.0

Go has no registry upload: publishing = pushing this tree to
`github.com/ZepaLang-Dev/zepa-sdk-go` (main) and tagging `v0.2.0`.
The module proxy (proxy.golang.org) and pkg.go.dev pick it up on
first `go get`.

## Steps (Browser / GitHub web UI, per standing rule)
1. Upload tree preserving paths: root (`go.mod`, README, CHANGELOG,
   LICENSE, PUBLISH.md), `zepa/` (client.go, agent.go, zepa_test.go),
   `examples/main.go`, `.github/workflows/ci.yml`.
   Note: web upload loses exec bits — no file here needs one.
2. Wait for CI (`.github/workflows/ci.yml`: gofmt check, `go vet`,
   `go test ./...`) green on main. This is the first real compile —
   the prep VM had no Go toolchain, so do not tag before CI passes.
3. Create release/tag `v0.2.0` on that main commit (GitHub Releases
   UI), notes from CHANGELOG 0.2.0. Never move the tag afterwards.
4. Verify from a clean module:
   `go get github.com/ZepaLang-Dev/zepa-sdk-go@v0.2.0` and check
   https://pkg.go.dev/github.com/ZepaLang-Dev/zepa-sdk-go/zepa
   (indexing can lag; proxy fetch is the proof).
5. Real-binary integration check (not done in prep): point
   `Client.Binary` at released Zepa v2.12.0, run Check/Version.

## Versioning
Module path has no `/v2` suffix, so stay on v0.x/v1.x tags; a future
breaking v2 needs module path `.../zepa-sdk-go/v2`.

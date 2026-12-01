# Default initialization and GitHub release verification

Run date 2026-12-01. Native host macOS arm64.

| Command or scenario | Result |
| --- | --- |
| `go test ./internal/cli -count=1` | PASS. Covers default creation, idempotence, preview modes, explicit targets, and rejection of mixed plans and unmanaged output. |
| `GOTOOLCHAIN=go1.25.0 GOPROXY=off make check` | PASS. Formatting, vet, full race suite, eight schemas, documentation links, and the task DAG. |
| `go build -mod=readonly -o <temporary-path>/ombp ./cmd/ombp` and `go install -mod=readonly ./cmd/ombp` | PASS with Go 1.27.3. A clean temporary project retained no generated files after dry run. Default init created all four files, and the next invocation left their SHA-256 digests unchanged. A fresh login zsh used the installed executable in a separate temporary project and generated the expected files. |
| `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 .github/workflows/ci-release.yml` and `goreleaser check` | PASS. Workflow lint, and GoReleaser v2.13.0 configuration validation. |
| `GOTOOLCHAIN=go1.25.0 GOPROXY=off GORELEASER_CURRENT_TAG=v0.1.0 goreleaser release --clean --skip=publish` | PASS in a disposable Git repository with matching `cmd` and `internal` sources. All six target archives matched the SHA-256 manifest. The extracted macOS arm64 CLI reported `0.1.0`, initialized a test project, and reported no changes on the next invocation. |
| `GOTOOLCHAIN=go1.25.0 GORELEASER_CURRENT_TAG=v0.1.0-rc.1 goreleaser release --clean --skip=publish` | PASS for a prerelease tag in a disposable repository. All six archives matched their checksums and the native CLI reported `0.1.0-rc.1`. This run used the baseline CLI sources. |
| GitHub Actions run [46654371873](https://github.com/bingooyong/ai-agent-project-bootstrap/actions/runs/46654371873) for tag `v0.1.0` | PASS. Verification and release jobs completed successfully. The published [release](https://github.com/bingooyong/ai-agent-project-bootstrap/releases/tag/v0.1.0) contains six archives and `checksums.txt`. Downloaded all six archives and verified them against the published manifest. The extracted macOS arm64 CLI reports version `0.1.0` with Go `1.25.0`. |

The macOS arm64 executable was the only archive executed during this release verification. Windows archives were built and checked for expected contents and digests.

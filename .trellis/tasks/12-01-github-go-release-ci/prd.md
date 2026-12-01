# GitHub Go Release CI

## Goal

Make `ombp init` initialize a project in one command. Validate changes to the OMBP CLI in GitHub Actions and provide versioned binaries through GitHub Releases.

## Background and confirmed facts

- The repository is a Go module at `github.com/bingooyong/oh-my-blueprint` with Go `1.25.0` in `go.mod`.
- The CLI entry point is `cmd/ombp/main.go` and the binary name is `ombp`.
- The CLI version is exposed as `internal/cli.Version`, defaulting to `0.1.0-dev`, and can be overridden with Go linker flags.
- Bare `ombp init` currently prints planned `create` operations and exits without writing project files. This is why a new project still looks empty after a successful invocation.
- The root `Makefile` defines local build and verification targets. There is no current workflow, GoReleaser configuration, or release document.
- The implementation DAG lists CI and distribution under WP-14. This task delivers the GitHub build and release path.

## Requirements

### Default initialization

1. `ombp init` uses the current directory, the default Codex adapter, and the existing configuration defaults to write `AGENTS.md`, `.ombp/profile.json`, `.ombp/project.yaml`, and `.ombp/lock.yaml` in an uninitialized project. Users need no flags, interactive prompt, or saved plan file. `ombp init <path>` uses the same behavior for the selected project.
2. Automatic application is create-only. A second run with unchanged inputs succeeds without writing. When a plan would replace an existing file, direct the user to preview and apply a saved plan. Preserve the current ownership, stale-input, symlink, concurrency, and recovery checks. Retain explicit config selection when an existing lock requires it.
3. Preserve preview for `--dry-run`, `--print-diff`, `--plan-out`, `--ci`, and report-only `--output` uses. Keep the explicit `--apply --plan` flow. Report created files after successful writes and make previews visibly distinct.

### GitHub release

1. Run Go verification on pull requests, pushes to `main`, and candidate release tags. Grant repository write access only to the publish job, which runs after verification succeeds.
2. Publish on version tags such as `v0.1.0` and `v0.1.0-rc.1`. Mark releases from prerelease tags as GitHub prereleases.
3. Package `ombp` for Linux, macOS, and Windows on amd64 and arm64. Include SHA-256 checksums and embed the tag version without its leading `v`.
4. Document the trigger, artifact matrix, local verification, repository settings, and failed-release recovery in `docs/implementation/RELEASE.md`.

## Acceptance criteria

- A real binary invoked as `ombp init` from a temporary project creates the four files. A repeat run leaves all four bytes unchanged and reports no changes. The explicit target path works the same way.
- `ombp init --dry-run` and `ombp init --ci` leave the project untouched. The existing plan, report, and explicit apply flows pass their regression tests.
- A project with a manually authored `AGENTS.md`, or an existing managed file that this plan would modify, gets a clear refusal or review instruction. No project file changes on that path.
- Workflow lint and GoReleaser configuration validation pass. The Go race tests, vet, formatting check, and CLI build pass locally.
- An isolated unpublished build from a test tag yields six archives and one checksum manifest. Each checksum matches its archive. The native binary reports the version derived from the test tag.
- Pull request and branch events cannot run the publish job. A valid release tag can run it only after the verification job succeeds. The default GitHub token is sufficient.
- The release document records local verification and identifies publishing on GitHub as pending until an authorized hosted run reaches GitHub Releases.

## Out of scope

- Additional distribution channels, signing, and attestations.
- Publishing a tag or release to the live repository during implementation.
- Automatic upgrades or completion of the broader WP-14.

## Release tool

Use a pinned GoReleaser version for cross-compilation, archives, checksums, and publishing. Use TGZ archives for Linux and macOS and ZIP archives for Windows.

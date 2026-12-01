# GitHub Go Release CI design

## Default initialization

Keep plan construction and application in the existing updater. For ordinary `init`, build an in-memory plan using the existing target and configuration defaults. A plan with zero changes returns a no-op. If every planned change lacks a prior file digest, apply the full plan with the existing transaction, fresh fingerprint comparison, and expected prior digests. A non-empty prior digest anywhere in the change set requires the saved-plan workflow. Keep the update guard on the write path so a mixed create/update plan cannot be partially applied.

Route `diff` and explicit preview options to the existing preview path. Preserve reviewed apply and its validation. CLI help, text output, and JSON operation mode identify what actually occurred. Check report-only behavior and existing callers before changing dispatch.

## GitHub release

One workflow runs Go verification on pull requests and pushes to `main` or a `v*` tag. It derives Go setup from `go.mod`. The verification job uses read-only permissions. The release job depends on verification and requires a version-tag push. GoReleaser validates the release tag and uses its checked-out commit and Git history. Only that job can write release contents through the built-in `GITHUB_TOKEN`.

Pin GitHub Actions to reviewed commit SHAs and pin the GoReleaser version. Build `./cmd/ombp` with CGO disabled and `-trimpath`. Set `internal/cli.Version` from GoReleaser's version template. Name the platform archives by version, target OS, and architecture. Include the license and generate a SHA-256 checksum manifest. Enable prerelease classification for version tags with prerelease identifiers.

Serialize publication attempts for the same tag. Document how to inspect an incomplete release and how to verify public assets after the first authorized hosted run. Local checks run without release credentials or uploads.

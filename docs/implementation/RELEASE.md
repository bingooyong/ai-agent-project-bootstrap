# Build and release OMBP

## What triggers a release

The [Go CI and release workflow](../../.github/workflows/ci-release.yml) checks formatting, runs `go vet` and the race-enabled test suite, and builds `ombp`. Pull requests and pushes to `main` run those checks. A push of a version tag also runs the checks, then publishes a GitHub Release after they pass. A tag such as `v0.1.0-rc.1` produces a GitHub prerelease.

GitHub Actions must be enabled for the repository and allowed to run the three actions pinned in the workflow. The release job requests `contents: write` for its built-in `GITHUB_TOKEN`. No personal token or additional repository secret is needed. Restrict the creation of release tags to trusted maintainers through the repository's tag ruleset.

When ready to release an approved commit from `main`, check out that commit and push one new tag. Choose the version for the release. For example:

```sh
git tag -a v0.1.0 -m 'Release v0.1.0'
git push origin refs/tags/v0.1.0
```

Follow the run in GitHub Actions. Check that the published entry points to the intended tag and commit, has the expected prerelease status, and includes the six archives and `checksums.txt`.

## Release assets

| Platform | Architectures | Archive | Executable |
| --- | --- | --- | --- |
| Linux | amd64, arm64 | `ombp_<version>_linux_<arch>.tar.gz` | `ombp` |
| macOS | amd64, arm64 | `ombp_<version>_darwin_<arch>.tar.gz` | `ombp` |
| Windows | amd64, arm64 | `ombp_<version>_windows_<arch>.zip` | `ombp.exe` |

Each archive includes `LICENSE`. The version in the filenames and in `ombp version --format json` is the tag without its leading `v`. After downloading all six archives and `checksums.txt` to one directory, run `sha256sum -c checksums.txt` on Linux or `shasum -a 256 -c checksums.txt` on macOS.

GoReleaser cross-compiles the Windows binaries. See the project's [acceptance record](ACCEPTANCE.md) for the current status of native Windows file access.

## Verify locally

Use Go from `go.mod` and GoReleaser v2.13.0. Run the release build from a clean checkout of a tag, or create a test tag in a disposable local repository. The `--skip=publish` flag prevents any upload.

```sh
go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12 .github/workflows/ci-release.yml
goreleaser check
goreleaser release --clean --skip=publish
(cd build/release && shasum -a 256 -c checksums.txt)
```

The hosted `v0.1.0` run passed on 2026-12-01 and published all six archives plus `checksums.txt`. Downloaded assets passed checksum verification, and the macOS arm64 binary reported version `0.1.0`. See the [run](https://github.com/bingooyong/ai-agent-project-bootstrap/actions/runs/46654371873) and [release](https://github.com/bingooyong/ai-agent-project-bootstrap/releases/tag/v0.1.0).

## Recover a failed release

Check the failed Actions job before retrying. GoReleaser uploads assets to a draft before publishing. If a failed run left an incomplete draft, inspect it and remove only the incomplete draft, keeping the Git tag in place. Then rerun the failed job. If the release already appears as published, verify its assets and checksums before taking further action. Use a new version tag to ship a source or workflow correction and keep the original tag for traceability.

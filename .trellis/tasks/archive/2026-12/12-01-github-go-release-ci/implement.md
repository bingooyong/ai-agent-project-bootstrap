# GitHub Go Release CI implementation plan

1. Add regression coverage for default creation, a no-op rerun, preserved previews, and protection of existing outputs. Change the init dispatch to use the existing updater transaction for create-only plans.
2. Update the CLI help, README, product requirements, CLI design, and implementation contracts where they describe default initialization. Smoke-test the built binary from a temporary directory and reinstall the verified build in the local Go bin directory.
3. Add the verification and tag publication workflow under `.github/workflows`. Add a GoReleaser v2 configuration and document release creation, local verification, package checksums, and failure recovery. Link the release document from the README.
4. Check the Actions workflow and run `goreleaser check`. Run Go formatting checks, `go vet ./...`, `go test -race -count=1 ./...`, and a CLI build in the module root.
5. In a disposable local Git repository, create a version tag and run `goreleaser release --clean --skip=publish`. Inspect the six archives and the checksum manifest, and execute the native binary to verify its version.
6. Record the local results, review workflow permissions and event scoping, and run `git diff --check`. The GitHub-hosted release requires a separate authorized tag push.

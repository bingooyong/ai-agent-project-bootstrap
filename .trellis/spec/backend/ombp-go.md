# OMBP Go conventions

Read docs/implementation/CONTRACTS.md and the active task PRD/design/implementation/context manifests before editing. Module root is the repository root; `cmd/ombp` is a thin entry, `internal` contains domain and application packages. Do not copy the unrelated HostSec backend layout.

Commands: `go test -race -count=1 ./...`, `go vet ./...`, `gofmt -l cmd internal`, `go build ./cmd/ombp`. Exact flags and coverage belong to task evidence. No database or frontend exists.

Project inspection is offline and read-only. Treat manifests, rules and plans as untrusted data. Never execute project scripts while scanning, never read credential contents, never overwrite unmanaged files. Use anchored safeio I/O and strictio for YAML; return errors, context cancellation and incomplete coverage rather than manufacturing success.

Use manual construction, narrow package boundaries and standard testing. Fixed dependencies only as selected in the implementation decision. No speculative SDKs. Tests cover business behavior and negative safety cases, not merely code shape. Source and test naming are idiomatic Go; use golang-how-to for relevant task skills.

## Verified invariants from core integration

- Editable lock hashes establish consistency, not provenance. Verify required rule inventories and deterministic managed content as well as file hashes; never certify missing engineering rules as clean simply because a lock was edited to match them.
- Codex loading includes every ancestor instruction/override, including intermediate directories without manifests. Budget checks and bound plans must inspect that real chain, not just generated outputs.
- Explicit external plan I/O must check all sensitive components and reject user-created ancestor symlinks. Only documented OS aliases may be normalized; selecting a parent directory must not silently discard the full path policy.
- Recover previews first and applies only the reviewed journal or orphaned-mutex digest. Validate journal ownership before changing its mutex. An orphaned-mutex review binds the canonical root and the mutex; apply rechecks journal absence and the dead owner. Use real child-process exit tests for crash windows; a panic unwinds defers and cannot alone prove retained-lock recovery.
- Validation evidence uses a new directory each run. Capture source hashes before and after the command matrix and reject drift; preserve failed runs rather than relabeling them PASS.
- An explicit configuration is a plan input: bind its relative path and raw bytes, and replay against that source. A lock can describe the source but must not silently authorize reading an alternate file during inspection.
- Report output is a separate create-only action. Preserve findings when report persistence fails, and do not copy full preview or recovery payloads into a saved report. Check local instruction links with bounded, no-follow metadata only.
- Bind parsed custom rules and overrides to raw source digests from the same read. Record exact replacement lineage without free-form notes in lock and persisted report data. A local override is not enterprise policy authority or permission to change a locked version.
- Strict YAML/JSON typed decoding rejects missing required fields recursively. `omitempty` and `schema:"optional"` mark optional fields; explicit null values remain invalid.
- The Go scanner validates dependency version tokens in both inline and block `require` directives. Unquoted requirements must also match Go path-major rules. A mismatched /vN or a nested directive returns incomplete. Other directive bodies remain outside full module grammar validation.

## Static evidence and preview contracts

- Scope dependency names to their manifest ecosystem before emitting a fact. A Python requirement named react cannot activate the npm React rule. Return incomplete for TOML triple quotes before interpreting lines in the string as declarations.
- Only an external GitHub Actions workflow may use a null scalar directly under an event in the top-level `on` mapping. OMBP config, lock, plan and stored profile still use strict typed decoding.
- A stored profile requires complete coverage and every command marked `NOT_RUN`. The profile reader returns 2 for an invalid snapshot. A check of an otherwise readable project reports a blocking `PROFILE_INVALID` finding.
- Text previews list changed paths. `diff` and `init --print-diff` display individual patch lines with terminal controls escaped. JSON retains structured changes. Saved reports contain paths and digests. Exercise the dry-run, saved plan, apply and clean replay through the CLI.
- Default `init` uses the existing transaction for in-memory create-only plans. Check the whole plan before writing. If any target would be updated, require the saved-plan path. Keep explicit previews and CI free of project writes.

Codex template 1.1.0 groups rules for reading while resolution and lock ordering follow dependencies. Preserve every selected body and its effective scope. Bind source package and relative path to each lock entry and verify against fresh resolution. Show the resolution fingerprint once per instruction file. Seed root project notes only on first creation, outside the end marker. Preserve edits, including removal of the starter, in subsequent plans.

## Scenario: default create-only initialization

### 1. Scope / Trigger

- Trigger: `ombp init` now applies a plan when every output is new, so the command contract and write authorization boundary changed.
- Scope: root-level Codex outputs generated by `internal/updater.BuildWithConfig` and applied through the existing updater transaction.

### 2. Signatures

- `ombp init [path]` initializes the current directory when path is omitted, or the selected project when supplied.
- `ombp init [path] --dry-run|--print-diff|--plan-out <file>|--ci|--output <file>` previews product changes.
- `ombp init [path] --apply --plan <file>` applies an explicitly reviewed update plan.

### 3. Contracts

- With no arguments, apply only if every planned output has an empty `BeforeSHA256`. Use `updater.Apply` to revalidate the plan and perform the guarded transaction.
- A plan with no changes succeeds and reports `No file changes.`
- Default text output lists files after application. Preview text explicitly states that project files remain unchanged. JSON reports local-write mode for actual generated output.
- A mixed plan that would update any existing output is rejected before writes and directs the caller to save and review a plan.
- Generated files remain `AGENTS.md`, `.ombp/profile.json`, `.ombp/project.yaml`, and `.ombp/lock.yaml`.

### 4. Validation & Error Matrix

| Condition | Result |
| --- | --- |
| New project and ordinary init | Apply create-only plan and return 0 |
| Unchanged initialized project | Return 0 without writes |
| Any planned existing output update | Return 4 before applying any output |
| Invalid or unsafe source/target or transaction failure | Preserve updater protection and return a blocking error |
| Dry run, CI, diff flag, saved plan, or report-only output | Preview project changes without applying them |
| Explicit reviewed plan | Revalidate root, inputs, outputs, and plan fingerprint before applying |

### 5. Good/Base/Bad Cases

- Good: run `ombp init` in a new project and receive four generated paths.
- Base: run it again with unchanged inputs and receive no changes.
- Bad: a plan mixes a new output with a managed output requiring replacement. It must not partially create the new file.

### 6. Tests Required

- CLI tests assert all four generated files, idempotent bytes, current-directory and explicit-target operation, preview-only modes, and the `local-write` JSON mode.
- Negative tests assert unmanaged output preservation and all-or-nothing refusal for mixed create/update plans.
- Full race suite covers interaction with updater transaction and recovery tests.

### 7. Wrong vs Correct

#### Wrong

Apply every ordinary init plan and rely on per-file replacement checks to fail when a later output is protected. Earlier outputs may already have changed.

#### Correct

Inspect the complete plan first. Apply only when every output is a create, using the existing transaction to verify source hashes and target state again before writing.

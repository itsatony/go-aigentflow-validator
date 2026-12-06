# Why this workflow is disabled

GitHub Actions is off for this repository: the workflow file lives here rather
than in `.github/workflows/`, **and** Actions is disabled at the repository level
(`actions.enabled: false`). Either alone is not enough. Moving the file makes
_this_ workflow inert, but a workflow added later would start running again with
no sign that the repository decided against it.

This mirrors the reference implementation (`aigentflow`) and the JavaScript port,
where hosted CI is disabled and a local gate is the only one.

## What replaces it

`make ci-local`, step for step against `ci.yml`:

| `ci.yml` step | `make ci-local` |
|---|---|
| gofmt (fail on any unformatted file) | `fmt-check` (same command, never rewrites) |
| go vet (both modules) | `vet` |
| golangci-lint v2.12.2 (both modules) | `lint`: the **pinned** version through `go run …@$(GOLANGCI_VERSION)`, so a locally installed linter cannot change what is checked |
| test with the race detector (both modules) | `test` |
| wasm build | `wasm-check` |
| tidy check (both modules) | `tidy-check` (`go mod tidy -diff`, never rewrites) |
| (none) | `parity-check` against the JS port, which a hosted runner never had; a skipped comparison FAILS |

`TestLocalGateCoversTheDisabledWorkflow` keeps this table honest: it fails when
`ci.yml` and the Makefile disagree on the linter pin, when `ci-local` loses a
gate, or when `.github/workflows/` comes back.

The one thing the workflow had that the local gate does not is `check-latest: true`
on Go 1.25: the local gate runs the Go toolchain installed on the machine.

## What makes the local gate run

`.githooks/pre-push` runs `make ci-local`. Install it once per clone with
`make hooks` (`git config core.hooksPath .githooks`).

## Re-enabling

```bash
git mv .github/workflows-disabled/ci.yml .github/workflows/ci.yml
gh api -X PUT repos/itsatony/go-aigentflow-validator/actions/permissions -F enabled=true -f allowed_actions=all
```

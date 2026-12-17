# go-aigentflow-validator

Static, offline validator for [AIgentFlow](https://aigentflow.dev.ai.vaud.one) workflow YAML — in **Go**.

It catches the structural and semantic problems in a flow definition *before* it reaches a server:
missing required fields, dangling step references, malformed executor URIs, broken Go-template
syntax, invalid `input_schema` fields, unbalanced query/response schemas, and more. It reproduces
the **static** checks of the AIgentFlow Go engine, so a flow that passes here passes the server's
structural validation.

This is the Go counterpart of
[`aigentflow-flow-validator-js`](https://github.com/itsatony/aigentflow-flow-validator-js). The two
share one vendored enum surface and one conformance corpus, and agree on error `code` — see
[PARITY.md](./PARITY.md).

- **Zero-config, offline, deterministic.** No network, no filesystem, no credentials, no server.
- **One dependency.** `gopkg.in/yaml.v3` and nothing else.
- **WASM-safe.** Builds for `GOOS=js GOARCH=wasm`, so the same rules run in a server, a CLI, and a browser.
- **Positioned findings.** Every finding resolves to a line and column in the source.
- **Parity-tracked.** Mirrors a pinned AIgentFlow flow-schema version, with a test that diffs against the JS implementation.

> **Scope:** static checks only. It does **not** check credentials, the model-compliance catalogue,
> or runtime template field-resolution — those need a live server. See
> [What it does not check](#what-it-does-not-check).

---

## Install

```bash
go get github.com/itsatony/go-aigentflow-validator
```

Requires Go 1.25+.

## Usage

```go
import aifvalidate "github.com/itsatony/go-aigentflow-validator"

result := aifvalidate.ValidateFlow(yamlSource, aifvalidate.Options{})
if !result.Valid {
    for _, e := range result.Errors {
        fmt.Printf("%s [%s] line %d: %s\n", e.Code, e.Field, e.Line, e.Message)
    }
}
for _, w := range result.Warnings {
    fmt.Printf("warning: %s [%s]: %s\n", w.Code, w.Field, w.Message)
}
```

Already have a decoded document? Use `ValidateFlowObject(map[string]any, Options)`. It gives the
same verdict, but cannot set `Line`/`Column` — there is no source to locate findings in.

### Errors vs warnings

`Valid` is `false` if and only if `Errors` is non-empty. **Warnings never lower the verdict**, and a
consumer that treats them as blocking will reject legitimate flows: the vendored allow-lists
(executor schemes, template functions) can lag the live AIgentFlow registries,
so an unrecognised-but-real name is reported as a warning on purpose.

Set `Options{StrictRegistries: true}` to promote unrecognised-name findings to errors. That is
right for an authoring-time lint and wrong for admission control.

Know the cost of leaving it off: AIgentFlow itself refuses a template that calls a function it does
not have. Without `StrictRegistries` this library only warns (`template_function_unknown`), so such
a flow passes here and is refused at AIgentFlow's save door. At spec v2.788.0 the vendored function
list equals AIgentFlow's registry, so the warning is a real problem unless your AIgentFlow is newer.

`Errors` and `Warnings` are always non-nil, so they encode as `[]` and never `null`.

### Exons documents

Since v0.19.0 (AIgentFlow v2.838.0) a flow carries no inline `.exons` document this library
judges: the `exons://` step executor was removed in v0.17.0 (`executor_removed`), and the
orchestrator, whose `orchestrator.exons` was the last such document, was removed in v0.19.0 (its
block is refused whole as `orchestrator_removed`). `Options.Exons` and the `ExonsInspector` type are
kept so existing callers compile, but no rule consults them: passing
`exonsinspect.New()` changes no verdict. The companion module
`github.com/itsatony/go-aigentflow-validator/exonsinspect` still judges a single `.exons`
document on its own (`exonsinspect.New().InspectExons(source)`).

### Reporting which schema version judged a flow

`Result.SpecVersion` (and `SpecVersion()`) names the AIgentFlow flow-schema version whose rules
produced the verdict. **Surface it wherever you block on an error.** A pinned validator can
legitimately reject a flow written against a newer schema, and an author who cannot see which
version rejected them has no way to understand it.

## What it checks

| Area | Examples |
| --- | --- |
| Basic structure | required top-level fields, step-map shape, per-step executor, reserved `.` in step IDs, reserved step ID `orchestrator` |
| Unknown keys and value kinds | any key a flow type does not declare, at every level (`unknown_yaml_key`); a value of the wrong kind, e.g. `next: end` (`invalid_type`) |
| Retired keys | flow-root `budget:` and `max_retries:`, step and loop sub-step `max_retries:` (all refused as `unknown_yaml_key`) |
| Executors | the reference's executor-URL shape, `scheme://authority/path` (error; templated URLs skipped), unknown scheme (warning) |
| Removed agent surfaces | `executor_removed` (an `exons://` or `agent://` step, or the `exons_uploads` key) and `agentic_param_removed` (an `ai://` step carrying `agentic`, `max_tool_turns`, `mcp_server_url`, …) — both errors |
| Connectivity | `next.default` / `next.conditions[].goto` existence (error; only `null` and `orchestrator` need no step, so `end` must name one; `orchestrator` itself is `orchestrator_removed`), unreachable steps + cycles (warning) |
| `next.parallel` | rendezvous + member existence, non-empty fan-out |
| `error_strategy` | action enum, `goto_step` existence, Go durations, `backoff_multiplier > 0`, `retry_on` categories, a `goto_step` no action can take (warning) |
| `query` schema | param types, nested `properties`, array `items` types, `min_items`/`max_items` |
| `response_expectation` | field data types, array `items`, `required` as bool-or-template, an expectation nothing reads (warning) |
| `for_each` / `loop` / `throttle` | mutual exclusions, `max_iterations` bounds, sub-step ids, loop sub-step `next:` targets, throttle ceilings |
| Loop body | templates and processing operations inside `loop.steps` (warnings), `goto_step` in a sub-step (warning), reserved sub-step ids (warning) |
| Processing operations | undispatchable operation type, config keys the handler never reads (warnings) |
| Step `max_duration` | unparseable, or on a loop step (warning) |
| Credential bindings | `credential` vs `credentials` exclusivity, `stored/{provider}/{name}` form, `inject_as` |
| `input_schema` / `output_schema` | version, field names, types, constraint/type compatibility, `visible_when`, RE2 patterns |
| `quality_gate` | rubric, threshold range, `on_fail` enum, self-goto, composite/parallel-member scope |
| Removed surfaces | `executor_removed`, `agentic_param_removed` (v2.833.0); `signal_removed`, `flow_modification_removed`, the `removed_key_ignored` warning (v2.834.0); `campaign_removed` (v2.836.0); `orchestrator_removed` (v2.838.0: the `orchestrator:` block refused whole, the flow-level `tool_discovery` / `discoverable_tools`, and `next: orchestrator`) |
| Assets | the flow-level `assets:` block and `asset://<name>` step values: `asset_declaration_invalid`, `asset_reference_unknown`, `asset_reference_placement` (v2.913.0); inline content over 262144 bytes and more than 32 assets are `asset_declaration_invalid` (v2.914.0) |
| Catalogue sub-flows and partials | `flow://aiv/<org>/<name>`, `include://aiv/<org>/<name>` and `flow_version`: `catalog_ref_invalid`, `flow_version_invalid`, `flow_version_not_catalog` (v2.912.0) |
| Nexus agent steps | `nexus://agent/run`, `nexus://capability/<ref>` and the `atlas://` alias: the `atlas_*` rules (an agent run's `skills` must be literal: `atlas_skills_not_literal`, v2.890.0; the v2.1015.0 warning `atlas_agent_no_capabilities` was retired in v2.1016.0: an agent run without `capabilities` gets the agent's own tools, `[]` means none, a list adds to them) |
| `executor_config` | a `${VAR}` reference may name only the variables of the key it is written under |
| Examples | the optional top-level `examples:` block: ids, limits, input against `input_schema` (unknown / missing / wrong kind / enum), file references (https only), expectations, checkpoints, variants, credential-shaped literals (`example_*`, `examples_*`) |
| Display name | the optional top-level `display_name` is at most 80 characters, counted in runes (`display_name_too_long`) |
| Server-owned parameters | a step or loop sub-step `query:` may not declare `aiv_api_key`, `aiv_base_url` or `aiv_delegation` |
| Credential endpoints | an endpoint a server-supplied credential will never be sent to: an `ai://` `<provider>_base_url` (or a literal `executor_config.<provider>.base_url`) with no key of the flow's own, a family secret that is a server `${AIGENTFLOW_…}` variable beside a literal non-default endpoint (warning, `credential_endpoint_unpaired`) |
| Templates | Go `text/template` syntax across `query`, `pre_processing`, `post_processing`, `conditions[].if` |
| Human answers | a read of a human step's answer under a key no answer door commits: `.data.<h>.<x>` for an `async://human/…` step, or `.step.response.<x>` in its own `next:` conditions and `post_processing`, `x` not `response` / `comments` / `timed_out` (warning, `human_answer_field`, v2.878.0) |
| `expression_functions` | exactly one of `package` / `function`; `package:` refused; `function:` must be in the fixed catalog; a template calling an `fn_` name must declare it |
| Other save-door rules | mock-scenario `delay` durations, empty `output:` entries, a `for_each.items` that is neither a template nor a JSON array (`for_each_items_unresolvable`, v2.841.0) |

## What it does not check

- **Credentials.** Only the reference *form* is validated. Nothing is read, resolved, or transported.
- **The model-compliance catalogue.** Whether a named model is permitted is a server question.
- **Runtime template field resolution.** Whether `.data.fetch.title` will exist at run time needs the
  live state graph. The companion `unresolvable_data_path` rule is therefore out of scope.
- **Plugin pre-validation.** AIgentFlow's executor plugins can add save-time checks of their own
  (the `script://` plugin compiles its script). Those depend on the plugin registry and are out of scope.

## Development

```bash
make ci             # fmt + vet + lint + test + wasm-check
make parity-check   # diff verdicts against the sibling JS implementation
make differential   # diff verdicts against the reference's, from AIF_REFERENCE_VERDICTS (PARITY.md)
```

`make parity-check` needs the JS checkout (`JS_VALIDATOR_REPO`, default
`~/code/aigentflow-flow-validator-js`) and rebuilds it first — the harness compares against the
*built* CLI and skips loudly if that build trails this library's pinned schema version, so a stale
build can never masquerade as parity drift.

## Licence

MIT — see [LICENSE](./LICENSE).

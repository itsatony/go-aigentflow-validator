# Parity with the AIgentFlow reference validator and the JavaScript port

This document defines how this Go implementation stays in step with two things:

1. the **AIgentFlow Go engine's static checks** — the ultimate reference, closed-source; and
2. **[`aigentflow-flow-validator-js`](https://github.com/itsatony/aigentflow-flow-validator-js)** —
   the MIT-licensed JavaScript port this library was ported *from*, and whose `PARITY.md` maps every
   rule back to the reference.

**Tracks AIgentFlow flow schema: `v2.917.0`** (`specVersion` in
[`spec/aigentflow-spec.json`](./spec/aigentflow-spec.json)), plus `server_owned_query_key`
(v0.6.1, below) from the AIgentFlow release after v2.790.0, and `credential_endpoint_unpaired`
(v0.6.2, below) from AIgentFlow v2.793.0 and the release after it, plus `display_name_too_long`
(v0.6.3, below) from AIgentFlow v2.802.0, plus the `examples:` block (v0.7.0, below) from
AIgentFlow v2.811.0, then v0.8.0 (AIgentFlow v2.819.0), which only **removes** (below), then
v0.9.0 (AIgentFlow v2.820.0), which adds two orchestrator keys and one rule (below), then
v0.10.0 (AIgentFlow v2.821.0), which adds one warning (below), then
v0.11.0 (AIgentFlow v2.827.0), which adds a scheme, a flow key and one rule (below), then
v0.12.0 (AIgentFlow v2.828.0), which adds one rule (below), then
v0.13.0 (AIgentFlow v2.831.0), which adds one rule and sharpens one warning message (below), then
v0.14.0, which narrows `potential_infinite_loop` (below), then
v0.15.0, which adds the `atlas://` scheme and seven rules (below), then
v0.16.0, which adds three rules and aligns the atlas rules with the reference (below), then
v0.17.0 (AIgentFlow v2.833.0), which **removes** the `exons://` / `agent://` executors and the `ai://` agent-loop parameters and adds two errors for them (below), then
v0.18.0 (AIgentFlow v2.834.0 – v2.837.0), which makes `nexus://` the canonical agent-runtime scheme with `atlas://` as its alias, **removes** signals, dynamic flow modification and campaigns with four new codes, and drops share links from the removal advice (below), then
v0.19.0 (AIgentFlow v2.838.0), which **removes** the orchestrator with one new code, then
v0.20.0 (AIgentFlow v2.841.0), which adds one save-door error for a `for_each.items` that can never be a list (below), then
v0.20.1 (AIgentFlow v2.842.0), which makes `aiflow` a known executor scheme (below), then
v0.21.0 (AIgentFlow v2.851.0), which adds the `StoredBytes` option (below), then
v0.22.0 (AIgentFlow v2.854.0), which adds six standard template functions (below), then
v0.23.0, which adds the reference's "did you mean" to `unknown_yaml_key` (below), then
v0.24.0 (AIgentFlow v2.878.0), which adds one warning, `human_answer_field` (below), then
v0.25.0 (AIgentFlow v2.890.0), which adds one error, `atlas_skills_not_literal` (below), then
v0.26.0 (AIgentFlow v2.912.0), which adds catalogue sub-flows and partials: the `include` scheme, the `flow_version` step key and three errors (below), then
v0.27.0 (AIgentFlow v2.913.0), which adds assets: the flow-level `assets` key and three errors (below), then
v0.28.0 (AIgentFlow v2.914.0), which makes the inline asset size and the asset count save-door findings of `asset_declaration_invalid` (below), then
v0.29.0 (AIgentFlow v2.917.0), which counts the `EUROPE` residency code as EU-bound for `compliance_residency_unenforced` (below), then
v0.30.0 (AIgentFlow v2.940.0), which adds one error, `reserved_step_id_flow_data` (below), then
v0.31.0 (AIgentFlow v2.964.0), which adds two warnings, `template_default_reversed` and `ai_step_param_unread` (below), then
v0.32.0 (AIgentFlow v2.966.0), which extends `human_answer_field` to messenger prompt / confirm / choice steps (below), then
v0.33.0 (AIgentFlow v2.967.0), which adds one error, `executor_excluded`, and drops `here` from the executor schemes (below), then
v0.34.0 (AIgentFlow v2.971.0), which adds one error, `parallel_branch_parks` (below), then
v0.35.0 (AIgentFlow v2.972.0), which retires the deepr family's default endpoint (below), then
v0.36.0 (AIgentFlow v2.981.0), which accepts `region` and `enforce_region` on `quality_gate` (below), then
v0.37.0 (AIgentFlow v2.982.0), which excludes `e2b` (below), then
v0.38.0 (AIgentFlow v2.1015.0), which adds one warning, `atlas_agent_no_capabilities` (below), then
v0.39.0 (AIgentFlow v2.1016.0), which **removes** that warning again (below), then
v0.40.0 (AIgentFlow v2.1054.0), which adds one warning, `mcp_step_param_unread` (below), then
v0.41.0 (AIgentFlow v2.1055.0), which adds one warning, `nexus_step_param_unread` (below).

> **v0.41.0.** **`nexus_step_param_unread` (new WARNING).** `specVersion` is `2.1055.0`.
> A `nexus://agent/run` step (alias `atlas://`) reads a fixed set of query keys; any other key is dropped
> and nothing says so. Spec `nexusStepParams`: `knownParams` is derived by the reference from its
> executor schema (a reference gate holds the pinned Go port's spec to it), `hints` is the advice
> for keys often meant for another one, `suggestion` the text for every other key. Not judged: `gateParams`
> and keys ending in `readSuffixes` (a `quality_gate` on the step reads them for its judge), a
> `nexus://capability/<ref>` step (its query IS the tool's own arguments), keys starting with `_`,
> server-owned keys and the keys `atlas_param_refused` already names. The surfaces are those of
> `mcp_step_param_unread`. Fixtures, shared byte for byte between the ports:
> `warn-nexus-step-param-unread.yaml`, `valid-nexus-step-params-read.yaml`.

> **v0.40.1.** (v0.40.0 guessed the key meant; withdrawn, a guess could advise a credential into the tool's inputs.) **`mcp_step_param_unread` (new WARNING).** `specVersion` is `2.1054.0`.
> On an `mcp://` step the tool's own inputs belong under `arguments`. Written directly under `query`
> they are not read, so the tool is called without them and nothing says so. Spec `mcpStepParams`:
> `knownParams` is derived by the reference from its executor schema (a reference gate holds the
> pinned Go port's spec to it), `suggestion` is one text for every
> key (whether `url` or `token` belongs to the tool or to the server cannot be known). Keys starting with `_` and
> server-owned keys (refused by their own rule) are not judged. The surfaces are those of
> `ai_step_param_unread`: a step's `query` and a loop sub-step's. Fixtures, shared byte for byte
> between the ports: `warn-mcp-step-param-unread.yaml`, `valid-mcp-step-params-read.yaml`.

> **v0.39.0 — `atlas_agent_no_capabilities` is retired.** `specVersion` is `2.1016.0`. The block
> `atlasExecutor.agentNoCapabilities` leaves the spec and `checkAtlasStep` no longer emits the code.
>
> Why: Nexus (atlas 0.997.0) now gives a flow agent step what a chat turn gets. A step with no
> `capabilities` runs with the agent's OWN tools; `capabilities: []` means no tools; a non-empty list
> is ADDED to the agent's own tools. "No capabilities, no tools" is no longer true, so the warning
> would be wrong advice. The reference removed it in the same release.
>
> - **Unchanged**: `atlas_capabilities_not_literal` (a templated entry is still refused) and every
>   other atlas rule.
> - **Fixtures**: `warn-atlas-agent-no-capabilities.yaml` and
>   `warn-atlas-agent-no-capabilities-loop-substep.yaml` became `valid-atlas-agent-no-capabilities.yaml`
>   and `valid-atlas-agent-no-capabilities-loop-substep.yaml` (same steps; name and description
>   changed). They and the three v0.38.0 controls FORBID the retired code as a warning and as an
>   error, so it cannot come back silently. The spec and both fixtures are
>   byte copies of the JS port's (0.49.0). The Go constant `codeAtlasAgentNoCapabilities`
>   stays only for those expectations. Test: `validate_v0390_test.go` (absent, null, `[]`, non-empty,
>   both spellings: no warning; templated: still refused); it replaces `validate_v0380_test.go`.

> **v0.38.0 — an agent run that lists no tools (`atlas_agent_no_capabilities`, WARNING; retired in
> v0.39.0, above).** `specVersion`
> is `2.1015.0`. Contract: the reference's `atlasAgentListsNoCapabilities`, called from
> `validateAtlasSteps` beside the atlas errors. Spec block: `atlasExecutor.agentNoCapabilities` (code,
> message format, suggestion).
>
> Why: Nexus builds a flow agent turn's tools ONLY from the step's `capabilities`. The agent's own tool
> setting (even `tools: all`) narrows that list and never adds to it, and the person's connector (MCP)
> tools are offered only when `conduit_call_tool` is listed. A step without the key ran with zero tools,
> and every run settled `succeeded` with an answer written without tools, so nothing pointed at the
> missing list.
>
> - **Fires** in `checkAtlasStep` on a `nexus://agent/run` step (and its `atlas://agent/run` spelling),
>   top level or loop sub-step, whose `query` has no `capabilities` key or a null one (`capabilities:`
>   with no value; a step with no `query` at all counts as absent).
> - **Silent** on `capabilities: []` (the author states "no tools"), on any other non-null value (a
>   templated list gets `atlas_capabilities_not_literal` instead), on `nexus://capability/<ref>`, on an
>   unknown operation (`nexus://agent/foo`, which is `atlas_operation_unknown`) and on a templated
>   executor.
> - **Severity**: WARNING everywhere, never an error, never demoted or promoted by position (a loop
>   body); `Valid` is unaffected. The only atlas code that is not an error.
> - **Addressing**: as every atlas finding: `steps.<id>`, a loop sub-step
>   `steps.<id>.loop.steps[<index>]` with the composite step id. Message and suggestion are the
>   reference's text, the step id quoted with `strconv.Quote`.
>
> Existing fixtures with an agent run and no `capabilities` now also carry this warning (the
> conformance cases assert wanted and forbidden codes, not exact sets, so none changed). New fixtures:
> `warn-atlas-agent-no-capabilities.yaml`, `warn-atlas-agent-no-capabilities-loop-substep.yaml` (a null
> key in a loop body) and the controls `valid-atlas-agent-capabilities-listed.yaml` (the connector
> tools), `valid-atlas-agent-capabilities-empty.yaml` (`[]`, both spellings, top level and loop) and
> `valid-atlas-capability-no-capabilities.yaml` (a capability step, a templated executor); each control
> forbids the code. Test: `validate_v0380_test.go`.

> **v0.37.0 — E2B code sandboxes are no longer offered (`executor_excluded` for `e2b`).** `specVersion` is
> `2.982.0`. The reference deleted its `e2b://` executor; the scheme stays named so a step on it gets the
> replacement instead of `unknown_executor_scheme`. `e2b` leaves `executorSchemes` and joins
> `excludedExecutors.schemes` with the reference's advice, byte-for-byte. The rule is unchanged (v0.33.0).
> Fixtures: `invalid-executor-excluded-e2b.yaml`, `invalid-executor-excluded-e2b-loop-substep-case.yaml`,
> `valid-executor-excluded-e2b-not-refused.yaml` (the replacements are not refused).

> **v0.36.0 — a quality gate's judge has its own region (`quality_gate.region`, `quality_gate.enforce_region`).**
> `specVersion` is `2.981.0`. The reference's gate judge now names its own provider, model and region:
> an unset judge is `mistral` / `mistral-large-4` at region `eu`, and it no longer inherits the host
> step's model. `shapes.QualityGateDefinition` gains both keys, so they no longer raise
> `unknown_yaml_key`. No new rule. Fixture: `valid-quality-gate-region.yaml` (forbids `unknown_yaml_key`).

> **v0.35.0 — deepr has no default endpoint (`credential_endpoint_unpaired`).** `specVersion` is
> `2.972.0`. The reference stopped dialling `http://localhost:28081` long ago and sends a server
> credential only to the deployment's configured endpoint, so at run time that old address is an
> author's address like any other. The spec still listed it as the family's default, so a server key
> beside it passed here and was refused at run time. `credentialEndpointPairing.families.deepr.defaultEndpoints`
> is now empty: such a step warns. Fixture: `warn-credential-endpoint-retired-default.yaml`; the
> counter-fixture's deepr step now uses the deployment variable.

> **v0.34.0 — a parallel branch that waits for a person (`parallel_branch_parks`, ERROR).** `specVersion` is
> `2.971.0`. A parallel fan-out cannot wait for a branch that waits for a person or an external answer;
> the reference refused it only when the fan-out was reached, so every run paid for the steps before it.
> Now one finding per member of `next.parallel.steps` whose step parks by construction (spec
> `parallelBranchParks`: an `async://human/` executor whose mode is not `announce`, a `wait` scheme, an
> `async` executor on an `external` provider, a `messenger` prompt/confirm/choice), at
> `steps.<parent>.next.parallel.steps[<index>]`. A templated executor is not judged. Tolerated on stored
> bytes. Fixtures: `invalid-parallel-branch-parks.yaml`, the control `valid-parallel-branch-not-parking.yaml`.

> **v0.33.0 — an executor a legal ruling excludes (`executor_excluded`, ERROR).** `specVersion` is
> `2.967.0`. HERE Maps is excluded (TomTom is the only maps service) and the reference deleted its
> `here://` executor, so `here` leaves `executorSchemes`. A step or loop sub-step whose scheme
> (trimmed, lower-cased; a templated executor is not judged) is a key of `excludedExecutors.schemes` is
> refused with that key's advice, and is then NOT also `unknown_executor_scheme` or an executor-URL
> finding. Field `steps.<id>` / `steps.<id>.loop.steps[<index>]`, message `messageFormat` with the step
> id as written in the finding (a sub-step as `parent.child`). The code is in `storedBytesTolerated`:
> a stored flow loads and is refused at run start. Fixtures: `invalid-executor-excluded-here.yaml`,
> `invalid-executor-excluded-loop-substep-case.yaml`, the control
> `valid-executor-excluded-not-refused.yaml` (the two `valid-executor-here*.yaml` fixtures are gone).

> **v0.32.0 — a messenger answer is read only under its answer keys (no new code).** `specVersion` is
> `2.966.0`. A messenger step that waits for a person (`messenger://<driver>/prompt|confirm|choice`, the
> operation being the URL's LAST path segment as the reference reads it) commits the person's answer,
> which REPLACES the parked output: afterwards only `response`, `prompt_type`, `platform`,
> `slack_user_id`, `slack_user_name` exist, and a read of a park-time key (`token`, `callback_url`,
> `status`, `message_id`, …) renders "<no value>". Such steps are now human answer steps for
> `human_answer_field` (WARNING, same two findings and scope as for `async://human`), with their own
> key set and advice: spec `humanAnswerField.messengerAnswer` (`scheme`, `operations`, `answerKeys`,
> `suggestionFormat`). A `send` step does not wait and keeps its own fields. Fixtures:
> `warn-human-answer-field-messenger.yaml` and the control `valid-human-answer-field-messenger-reads.yaml`.

> **v0.31.0 — two warnings for values that silently never arrive.** `specVersion` is `2.964.0`.
>
> 1. **`template_default_reversed`** (WARNING everywhere, never an error, never demoted). `default`
>    takes the VALUE first. `default "fallback" .x` passes the literal as the value; a non-empty
>    literal is never empty, so it is always the result and `.x` is never used. The walk is over the
>    same `text/template` parse tree as `template_default_piped`, so a field `.query.default`, a
>    variable `$default`, a string literal, a comment or plain text never match. It fires only when the
>    first argument is a NON-EMPTY literal (a string other than `""`, a non-zero number, `true`) and the
>    second is not a literal: `default "" .x`, `default 0 .x` and `default false .x` fall back to `.x`
>    (emptiness as the reference's `defaultFunc`), and `default "a" "b"` is a constant, not this
>    mistake. It is a warning, unlike its piped twin (an error), because the reference must not start
>    refusing flows that run today. Spec: `templateDefaultReversed`.
> 2. **`ai_step_param_unread`** (WARNING). An `ai://` step query key that the operation never reads
>    (`user_message`, `system`, a top-level `content_parts`, `input` on embed) means the value never
>    reaches the model, and nothing fails. Spec `aiStepParams`: `knownParams` is derived by the
>    reference from its executor schema (declared parameters plus the ones it reads without
>    publishing); a reference gate holds this block to its derivation. A key is read when it is
>    known, ends in a `readSuffixes` entry (`<provider>_api_key`, `<provider>_base_url`), starts with
>    `enginePrefix`, is a server-owned key or a removed agentic parameter (each refused by its own rule,
>    so not reported twice). A `messageLevelParams` key (`content_parts`) is read only inside a
>    `messages[]` entry, so at the top of the query it is warned with its hint. The `openOperations`
>    (`audio`, whose transcription path passes unknown keys to the provider) are not judged. The
>    operation is the executor URL's LAST path segment, as the reference reads it, so a templated
>    provider is still judged. The suggestion names the key meant (`operationAliases` first, then
>    `aliases`), or the generic advice. Scanned: a step's `query:` and a loop sub-step's `query:`.
>
> Both are mirrored in the JS port (package 0.41.0). Fixtures: `warn-template-default-reversed.yaml`,
> `valid-template-default-reversed-lookalikes.yaml`, `warn-ai-step-param-unread.yaml`,
> `valid-ai-step-params-read.yaml` (each control forbids its code).

> **v0.30.0 — a step id may not name engine state (one new error).** `specVersion` is `2.940.0`.
> A step's output is stored under its id in the mission's `.data` namespace, the same map the engine
> keeps its own bookkeeping in (the untrusted-input taint lists, loop and run context). A step named
> like one of those keys would overwrite it. The reference refuses such an id at save and at run start
> (`RefuseReservedStepID`); this library reports `reserved_step_id_flow_data` (ERROR).
>
> - **Reserved** exactly as `flowDataReservedKeys` reserves a `data:` key: its exact keys and its
>   prefixes (`_`, `.`, the engine namespaces), with the same reasons.
> - **Not reported twice:** an id that already draws `reserved_step_id_char` or
>   `reserved_step_id_orchestrator` does not also draw this code.
> - **Loop sub-step ids are not covered:** their outputs are stored under the parent step's id.
> - **Does not fire** on lookalikes: `a__b`, `untrusted_steps`, `Memory` (matching is case-sensitive).
>
> Spec: `reservedStepIdFlowData` (code, messageFormat, suggestion). Fixtures, byte-identical to the
> JS port's: `invalid-reserved-step-id-flow-data.yaml` and the control
> `valid-step-id-flow-data-lookalikes.yaml`. Test: `validate_v0300_test.go`.

> **v0.29.0 — `EUROPE` is EU-bound (no new code).** `specVersion` is `2.917.0`. go-vaibstract
> v1.369.0 split the residency codes: `EU` is the 27 member states only, and the new `EUROPE` is the
> EU plus the GDPR-safe European countries (EEA, Switzerland, the UK, a few others). A vendor "EU" lane
> that may process in EEA/CH (Mistral `eu`, the OpenAI EU lane, Azure EU Data Zone) is now `EUROPE`.
> Such a code binds a call to a jurisdiction exactly as `EU` does, so the reference's
> `euOnlyResidency` accepts it. Spec: `complianceResidency.euResidencyCodes` gains `EUROPE`,
> byte-identical to the JS port's (0.39.0).
>
> - **Fires** under `['EUROPE']`, `['EU', 'EUROPE']`, `[' europe ']` and `['DE', 'Europe']` beside
>   an unpinned region-lane call.
> - **Does not fire** under `['EUROPE', 'US']` (not EU-bound), or on an unknown code such as `EEA`.
>
> Fixtures, byte-identical to the JS port's: `warn-compliance-residency-unenforced-europe.yaml` and
> the control `valid-compliance-residency-europe-pinned.yaml`. Test: `validate_v0290_test.go`.

> **v0.28.0 — the inline size and the count are save-door rules (no new code).** `specVersion` is
> `2.914.0` (the AIgentFlow release that ships assets; 2.913.0 became a credential fix, so v0.27.0's
> label names a release that does not carry them). Contract: the reference's `AssetDeclarationProblem`
> and `validateAssets`, after AIgentFlow's critical review found the save door accepting what every run
> then refused. Spec: `assetGrammar.declarationInvalid.problems.inlineTooLarge` and
> `assetGrammar.declarationInvalid.tooManyFormat`; the `$comment` says both.
>
> - **Inline size**: right after the inline-pin problem and before the sha256 one, inline `content`
>   longer than `maxBytes` (262144) **bytes** in UTF-8 is `asset "<name>": inline content is larger
>   than 262144 bytes`. Go measures `len(string)`, the byte length, as the reference does.
> - **Count**: before the per-asset findings, more than `maxCount` (32) declared assets is ONE finding at
>   field `assets` (no step): `the flow declares <n> assets, more than 32`, with the declaration
>   suggestion.
> - **Does not fire** at exactly 32 assets or exactly 262144 bytes.
>
> Fixtures, byte-identical to the JS port's: `invalid-asset-too-many.yaml` (33 assets),
> `invalid-asset-inline-too-large.yaml` (131073 two-byte characters: over the limit in bytes, under it
> in characters, so a port that counts characters fails it) and the control
> `valid-assets-at-the-limits.yaml` (32 assets, one inline of exactly 262144 bytes). The two large
> fixtures are about 257 KiB each, under the corpus's largest (`examples-invalid-examples-block-too-large.yaml`,
> 265 KiB). Test: `validate_v0280_test.go`.

> **v0.27.0 — assets (three new ERRORS, one flow key).** `specVersion` is `2.913.0`. Contract: the
> reference's `validateAssets` (validation.assets.go) and `AssetDeclarationProblem` (flow.assets.go).
> Spec block: `assetGrammar` (`referencePrefix`, `namePattern`, `sha256Pattern`, `maxCount`,
> `maxBytes`, `sites`, and the three rules; the declaration rule carries its problem texts), copied
> byte for byte from the JS port (0.37.0); `assets` joins the `Flow` key set as `map<AssetDefinition>`,
> a new type with the scalar keys `aiv_ref`, `content`, `sha256`, `trove_key`, `version`. A step string
> value that is exactly `asset://<name>` (one token, no whitespace) is replaced by that asset's text
> before the flow is validated or run.
>
> - **`asset_declaration_invalid`**, per asset sorted by name, field `assets.<name>`, message
>   `asset %q: %s` with the FIRST problem in the reference's order (name, no source or a null
>   declaration, more than one source, inline content with a pin, a remote asset without a 64-hex
>   `sha256`, a `trove_key` with a `version`, an `aiv_ref` without a semver `version`, an `aiv_ref` that
>   is not two catalogue segments). Fields are read as Go `string`s.
> - **`asset_reference_placement`**, per step sorted by id: each distinct name referenced outside the
>   step's `query` (any depth), `quality_gate.rubric` and a loop sub-step's `query`; field `steps.<id>`.
> - **`asset_reference_unknown`**, per step after its placement findings: each distinct name referenced
>   anywhere in the step that `assets` does not declare (a null declaration counts as undeclared).
> - **Does not fire** on prose that mentions `asset://`, on a value with whitespace after the prefix,
>   or on a map key. Existence, size, count and the sha256 match are the reference server's checks.
> - **Severity**: ERRORS everywhere. The reference emits a step's unknown names in its reflection walk
>   order (map order is random); this port sorts them (the contract is codes and verdict).
>
> Fixtures, byte-identical to the JS port's: `invalid-asset-declaration.yaml`,
> `invalid-asset-reference-unknown.yaml`, `invalid-asset-reference-placement.yaml`,
> `invalid-asset-loop-substep-placement.yaml` and the control `valid-assets.yaml` (forbids all three
> codes and `unknown_yaml_key`). Test: `validate_v0270_test.go`.

> **v0.26.0 — catalogue sub-flows and partials (three new ERRORS, one scheme, one key).**
> `specVersion` is `2.912.0`. Contract: the reference's `validateCatalogFlowSteps`
> (validation.catalogflow.go). Spec block: `catalogFlow` (`refPrefixes`, `segmentPattern`,
> `versionPattern`, and the three rules), copied byte for byte from the JS port (0.36.0); `include`
> joins `executorSchemes`; `flow_version` joins the `StepDefinition` and `LoopStepDefinition` key sets.
>
> - **`catalog_ref_invalid`**: an untemplated `flow://aiv/…` or `include://aiv/…` URL whose resource is
>   not exactly two segments of `segmentPattern` (field `steps.<id>.executor`).
> - **`flow_version_invalid`**: a catalogue step whose `flow_version` is not a strict semver (a
>   pre-release is allowed), field `steps.<id>.flow_version`.
> - **`flow_version_not_catalog`**: `flow_version` on any other step, field `steps.<id>.flow_version`.
> - **Does not fire** on a templated catalogue URL, on a pinned, floating or pre-release version, or on
>   a partial. Resolution, the output contract and partial expansion are the reference server's checks.
> - **Severity**: ERRORS, never demoted in a loop body; a loop sub-step is addressed
>   `steps.<id>.loop.steps[<index>]` with the composite step id. The message takes the step id first,
>   unquoted, and the version through `%q`, as the reference prints them.
>
> Fixtures, byte-identical to the JS port's: `invalid-catalog-flow-version-not-semver.yaml`,
> `invalid-catalog-flow-version-placement.yaml`, `invalid-catalog-ref.yaml`,
> `invalid-catalog-loop-substep-flow-version.yaml` and the control `valid-catalog-flows.yaml`
> (forbids all three codes and `unknown_executor_scheme`). Test: `validate_v0260_test.go`.

> **v0.25.0 — `atlas_skills_not_literal` (new ERROR).** `specVersion` is `2.890.0`. Contract: the
> reference's agent-run branch of its Nexus step rules, beside `atlas_model_not_literal`. Spec block:
> `atlasExecutor.skillsNotLiteral` (code, message format, suggestion), in the spec copied byte for
> byte from the JS port (0.35.0). On an agent run, `query.skills` names the organization's templates
> the run starts with; like the agent, the model and the capabilities, that choice is fixed in the
> flow, so data from a run's inputs or from outside can never pick it.
>
> - **Fires** in `checkAtlasStep` on a `nexus://agent/run` step (and its `atlas://agent/run`
>   spelling), top level or loop sub-step, whose `query.skills` holds `{{` anywhere: a string entry,
>   an object entry's `ref` or `version`, any nested value, or a templated scalar in place of the
>   list (`anyTemplate`, the walk `capabilities` and `model` use).
> - **Does not fire** on a `nexus://capability/<ref>` step (`skills` there is a tool argument), on
>   literal skills (`['@a/s', {ref: '@a/t', version: '1.2.0'}]`), or on a templated `query.files`:
>   files are run input, and no save rule judges them.
> - **Severity**: an ERROR everywhere, never demoted in a loop body, like every atlas code.
>   **Addressing**: the step (`steps.<id>`; a loop sub-step `steps.<id>.loop.steps[<index>]` with the
>   composite step id). Message and suggestion are the reference's text, the step id quoted with
>   `strconv.Quote`.
>
> Fixtures, byte-identical to the JS port's: `invalid-atlas-skills-not-literal.yaml` (a string entry),
> `invalid-atlas-skills-object-template.yaml` (a templated `version`, the `atlas://` spelling),
> `invalid-nexus-loop-substep-skills-not-literal.yaml` (a loop sub-step: an error, not a warning) and
> the control `valid-atlas-skills-lookalikes.yaml` (literal skills with a versioned object, templated
> `files` on an agent run, templated `skills` and `files` on a capability step; forbids every atlas
> code). Test: `validate_v0250_test.go`.

> **v0.24.0 — `human_answer_field` (new WARNING).** `specVersion` is `2.878.0`. Contract: the
> reference's `humanAnswerFieldWarnings` (`validation.humananswer.go`), called from
> `validateTemplateExpression` on every template that parses. Spec block: `humanAnswerField` (code,
> executor prefix, non-parking modes, answer keys, both message formats and the suggestion format).
>
> Every door a person answers a human step through commits the same envelope: `response`, plus
> `comments` when they wrote one and `timed_out` when a default_response was applied, and nothing
> else. A read of any other key renders "<no value>" with no error at all. The motivating incident: a
> demo flow read `.step.response.content` on a human step, the answer rendered `<no value>`, a guard
> ran `atoi` over it and the run could not continue.
>
> - **Human answer steps H**: TOP-LEVEL steps whose `executor` string starts with `async://human/`,
>   whose remainder is non-empty, and whose mode (the remainder up to its first `/`) is not
>   `announce` (an announcement never parks). This is the reference's `AsyncHumanParkURL` exactly, so
>   `async://human//x` (empty mode) IS a human step and `async://human/` is not. Loop sub-steps are
>   never in H. The prefix match is exact (`ASYNC://human/…` is not one).
> - **Sites**: every template the template walk checks (`validate.templates.go` `templateWalker.check`:
>   step `query` values recursively, `pre_processing` / `post_processing` operation values and `if`
>   guards, `next.conditions[].if`, and the loop body's `condition`, `query`, processing operations
>   and `next.conditions[].if`), and only a template that parses with no finding (the reference judges
>   only a template whose parse succeeds; an unknown function fails its parse).
> - **Finding 1**: a ROOT field chain `.data.<h>.<x>`, h in H, x not an answer key, in any site.
> - **Finding 2**: a root chain `.step.response.<x>`, x not an answer key, only in a human step's OWN
>   `next.conditions[i].if` and OWN `post_processing[i]` (values and `if` guard): the two places
>   `.step.response` is the answer. Not its query or pre_processing (they run before the park), not any
>   other step.
> - **Root chains** are `parse.FieldNode`s reached by the reference's `walkRootFieldChains`, ported
>   verbatim: `if` bodies and else branches, pipelines, function arguments, `define` / `block` bodies
>   and `template` arguments are judged; `range` and `with` bodies and their else branches are not
>   (the dot is rebound); a variable (`$.data.h.x`) and a parenthesised chain (`(expr).data.h.x`) are
>   not fields; `index .data "h" "x"` is not judged. A 2-segment `.data.h` is not judged, and
>   `.data.h.response.city` is fine.
> - **Severity**: WARNING everywhere: never an error, never demoted or promoted by position (a loop
>   body), untouched by `StoredBytes` and `StrictRegistries`; `Valid` is unaffected.
> - **Addressing**: `Field` is the site's path (the paths the walk already produces, which are the
>   reference's: `steps.ask.post_processing[0].picked`, `steps.ask.next.conditions[0].if`,
>   `steps.after.query.message`); `StepID` is the step whose template it is (a loop sub-step's
>   template carries its parent's id, as everywhere in the walk). AIgentFlow's save door dedupes this
>   port's findings against its own by (code, field). One finding per distinct reference per site,
>   ordered by message (the reference's order). Messages and suggestion are the reference's text,
>   `%q` being `strconv.Quote`.
>
> Fixtures, byte-identical to the JS port's (0.34.0): `warn-human-answer-field-post-processing.yaml`,
> `warn-human-answer-field-next-condition.yaml`, `warn-human-answer-field-data-read.yaml`,
> `warn-human-answer-field-loop-substep.yaml` (each one warning, valid) and the control
> `valid-human-answer-field-lookalikes.yaml` (forbids the code: the answer keys, `.response.city`, an
> announce step, a non-human `async://external/…` step, the human step's own query and
> pre_processing, a range / with body, `$.data`, `index`, a parenthesised chain, a string, a comment,
> a non-human step's `.step.response.content`). The manifest
> `testdata/conformance/human-answer-field-cases.json` (51 cases, also byte-identical) pins every
> finding's exact field, step id, message and suggestion; its expectations were produced by running
> the reference over those very flows. Test: `validate_v0240_test.go`. No divergence from the
> reference was found over the manifest, the fixtures, or the conformance corpus.

> **v0.23.0 — `unknown_yaml_key` says which key was meant (no new rule, no new code).** `specVersion`
> stays `2.854.0`: no grammar changed, the spec only gains the data block `keyAliases` (precedent: the
> `serverOwnedQueryKeys` and `credentialEndpointPairing` blocks, both added with `specVersion`
> unchanged). It is the reference's `KEYHINT_ALIASES` verbatim (AIgentFlow #322), an object of
> lower-cased guess -> ordered list of grammar keys; AIgentFlow gates its own table against this block.
> `keyhints.go` ports the reference's `closeKeys` (`aigentflow.parser.keyhints.go`): the alias targets
> of `strings.ToLower(guess)` first, in table order, only those the parent type declares; then every
> declared key whose rune Levenshtein distance from the guess (both lower-cased) is at most
> `max(2, len(guess)/3)` (`len` in BYTES, integer division), nearest first; deduplicated. When
> non-empty, the message gains `` Did you mean `a` or `b`?`` at its end; the suggestion
> ("Known keys here: …") is unchanged. Two choices that are this port's, shared with the JS port
> (0.33.0), which reproduces the Go string semantics exactly (simple case fold, so U+0130 is `i`;
> code-point distance; UTF-8 byte length):
>
> - **Ties** keep the SORTED key order both ports print as "Known keys here"; the reference keeps its
>   struct declaration order, which the spec does not carry, so two keys at the same distance may be
>   listed in the other order there. The set offered is the same.
> - **A retired key gets no hint.** It was spelled right; it names a key the grammar deleted, and its
>   removal sentence tells the author to delete it. A hint would read as "typo" and point at a
>   neighbour: `binary_results` under a mock step would offer `binary_assets`, which is a different
>   key, not its new name. The reference appends both. The retired-key and connectivity sites with
>   their own advice (`validate.retiredkeys.go`, `goto_step`) are untouched.
>
> Fixture, byte-identical to the JS port's: `invalid-unknown-key-did-you-mean.yaml`, with the manifest
> `unknown-key-hints-cases.json`, which pins every finding's exact message (alias, distance, multi-match
> order, `İD`, a 13-byte guess, and the three that must carry NO hint), asserted by
> `TestUnknownKeyHintsManifest` here and by `test/v0330-key-did-you-mean.test.ts` there.
>
> **Also in v0.23.0: the two ports agree byte for byte again.** `make parity-check` had been red since
> v0.11.0: each port had written its own spec text and fixtures for `template_default_piped`,
> `strict_templates`, `here://`, `flow_data_key_reserved` and `unknown_function_operation`.
>
> - **Spec.** The JS port's copy is authoritative and `spec/aigentflow-spec.json` is again a byte copy
>   of it. This port now reads from it what it had hard-coded or spelt differently: the block
>   `templateDefaultPiped` (code, the function name, message format, suggestion), and `code`, `scheme`
>   and `suggestionFormat` of `functionOperations` and `code` of `flowDataReservedKeys`. Both message
>   formats now take the key / step id already quoted; this port quotes it with `strconv.Quote`, which
>   is exactly the reference's `%q` (`ERR_MSG_FLOW_DATA_KEY_RESERVED`, `ERR_MSG_STEP_FUNCTION_UNKNOWN`),
>   so every MESSAGE is byte-identical to v0.22.0's (checked over the whole fixture corpus, and by
>   `validate_specread_test.go` with keys holding `"`, U+00A0, BEL and DEL). The
>   `unknown_function_operation` SUGGESTION is now the spec's: "Use one of the built-in function
>   operations: <list>. For custom logic use a script://, http:// or ai:// executor instead."
> - **A real verdict difference, fixed toward the reference.** This port lower-cased the scheme
>   before `unknown_function_operation`, so `FUNCTION://nope/nothing` was refused. The reference's
>   `ParseExecutorURLString` keeps the scheme as written and only `function` is a function:// step;
>   the match is now exact (fixture `valid-function-operation-scheme-case.yaml`).
> - **Fixtures.** Both ports carry the UNION, byte-identical. Where the two had different files under
>   one name, the JS port's keeps the name and this port's is renamed `-alt` (eight:
>   `invalid-function-operation-unknown[-loop-substep]`, `invalid-template-default-piped`,
>   `valid-executor-here`, `valid-function-operation-{builtins,templated}`, `valid-strict-templates`,
>   `warn-template-default-piped-loop`). No case was loosened; each port passes every fixture.
> - **New API (Go only):** `KeyAliases() map[string][]string`, the `keyAliases` table as a deep copy,
>   for AIgentFlow to gate its own `KEYHINT_ALIASES` against with `reflect.DeepEqual`. The JS index
>   exports no spec tables, so it has no counterpart.

> **v0.22.0 — six standard template functions (no new rule).** `specVersion` is `2.854.0`. AIgentFlow
> 2.854.0 registers `list`, `dict`, `first`, `last`, `floor` and `ceil` (Sprig names, Sprig meaning), so
> they join `templateFunctions`; before the bump a template using them drew `template_function_unknown`.
> ⚠ Release order: AIgentFlow 2.854.0 must be live on a fleet before a validator carrying this list runs
> there, or the validator would pass a template that fails at run time. Fixture, byte-identical to the JS
> port's: `valid-template-collection-functions.yaml`.

> **v0.21.0 — `Options.StoredBytes` (new option, no new rule).** `specVersion` is `2.851.0`; no grammar
> changed between 2.842.0 and 2.851.0 (the parser and the flow/step types are untouched). Contract: the
> reference LOADS a stored flow that trips a rule it tightened after the flow was saved and refuses it
> only at the SAVE door (`FlowParser.refuseRetroactively`); the removed agent surfaces are logged on load
> and refused at run start. A caller that re-judges STORED bytes (aigentverse's read path) sets
> `Options{StoredBytes: true}` and gets the codes in the spec block `storedBytesTolerated` reported as
> WARNINGS: `executor_config_env_scope`, `mock_delay_invalid`, `for_each_items_unresolvable`,
> `invalid_executor_url`, `unknown_function_operation`, `loop_substep_next_*` (3), the two
> `expression_function_*_use` rules and the six removed-surface codes. Only the severity changes (code,
> field, message, suggestion), `Valid` follows the remaining errors, every other error stays an error, a
> parse failure is never demoted. A save or publish gate leaves the option off. Test:
> `TestStoredBytesDemotesExactlyTheToleratedCodesOnEveryFixture` (every conformance fixture, and every
> listed code must be raised by some fixture). NOT mirrored (AIF-only advisories, PARITY #14):
> `cel_unknown_reference`, `data_read_before_write`, `script_compile_error` (needs a CEL parser),
> `subflow_not_found` / `subflow_reference_unresolvable` (need the store).

> **v0.20.1 — `aiflow://` is a known scheme (no new rule).** `specVersion` is `2.842.0`. AIgentFlow
> resolves `aiflow://{org_handle}/{flow_handle}[/v{n}]` as the alias for a stored flow
> (`FlowResolver.ResolveFlowByAlias`, `ParseFlowAlias`), but the vendored list lacked it, so the
> validator warned `unknown_executor_scheme` with "Did you mean 'flow'?" and an author followed it to
> `flow://stored/<handle>`, which fails at run time. `aiflow` is now in `executorSchemes`; nothing else
> changes. Shape: the shared executor-URL parser already needs authority plus path, so
> `aiflow://onlyone` stays `invalid_executor_url` (the reference's save-door parser refuses it too).
> NOT mirrored: `ParseFlowAlias`'s own checks (org id form, handle grammar, `/v<n>` revision) run in
> the reference at run time, not at save, so no rule is added; `aiflow://org/flow/v3` draws no finding
> here. Shared conformance fixtures: `valid-executor-aiflow-alias.yaml` (no error, no
> `unknown_executor_scheme`) and `invalid-executor-aiflow-one-segment.yaml` (`invalid_executor_url`).

> **v0.20.0 — `for_each.items` shape (new ERROR).** `specVersion` is `2.841.0`. Contract: the
> reference's save-door rule "for_each items shape" (pure function of the document; AIgentFlow
> refuses the flow at save and tolerates it when LOADING an old stored flow). Spec block:
> `forEachItemsShape`.
>
> **`for_each_items_unresolvable`** (ERROR, a new code): field `steps.<stepID>.for_each.items`
> (the addressing of `for_each_items_required`), `StepID` set, top-level steps with a `for_each`
> block only (the scope of `validateForEach`; loop sub-steps are not judged). It fires when
> `for_each.items` is a NON-EMPTY string whose text, trimmed of surrounding whitespace, contains NO
> `{{` AND is not a JSON ARRAY, where "is a JSON array" means: the trimmed text parses as valid JSON
> and the decoded top-level value is an array. An empty or missing `items` stays
> `for_each_items_required` alone; a non-string `items` (a mapping, a list) gets no finding. A
> number or boolean scalar is read as its source text, as everywhere in this library for a Go
> `string` field (`items: 5` is the text `5` and fires).
>
> | `items` text | verdict |
> |---|---|
> | `.data.seed.list`, `a, b, c`, `{"a": 1}`, `null`, `42`, `"str"`, `[1,` (invalid JSON) | `for_each_items_unresolvable` |
> | any text containing `{{` (a template: nothing can be said statically) | no finding |
> | `["a","b"]`, `[]`, ` [1,2] ` (surrounding whitespace) | no finding |
>
> Message (the JS port copies it verbatim; `<value>` is the text, truncated to its first 60 runes
> with `…` appended when longer, placed inside literal double quotes, not escaped):
> `for_each.items "<value>" is neither a template ({{ … }}) nor a JSON array, so it can never resolve to a list; write {{ .data.<step>.<field> }} to read a value, or a JSON array literal such as '["a","b"]'`
> Suggestion: `Wrap the path in braces: {{ .data.<step>.<field> }}`.
>
> Shared conformance fixtures: `invalid-for-each-items-bare-path.yaml`,
> `invalid-for-each-items-null-literal.yaml`, `invalid-for-each-items-object-literal.yaml` and
> `invalid-for-each-items-plain-text.yaml` (each exactly the one new error), and
> `valid-for-each-items-forms.yaml` (a template, a `fromJson` template, `'["a", "b"]'` and `"[]"`:
> no error; the false-positive side).

> **v0.19.0 — the orchestrator is removed (BREAKING).** `specVersion` is `2.838.0`. Contract:
> the reference's validator contract for the orchestrator removal, which amends the v0.18.0 ones.
>
> **`orchestrator_removed`** (ERROR, a new code): (a) a top-level `orchestrator` key with ANY
> non-null value (a mapping of any shape, `{}` included, or a scalar or list; field
> `orchestrator`); (b) a top-level `tool_discovery` or `discoverable_tools` with any non-null value
> (`''` and `[]` included; field = the key); (c) a top-level step whose `next.default`, or any
> `next.conditions[].goto`, is exactly `orchestrator` (one finding per step, field `steps.<id>`, with
> the step id; with or without a block). A YAML null is absent. The three keys stay in `knownKeys`,
> typed `any`, so none is an unknown key. Loop sub-steps keep `loop_substep_next_sentinel`; the step
> id `orchestrator` stays reserved (`reserved_step_id_orchestrator`); step query keys are never
> judged by this code (`tool_discovery` on `ai://` stays `agentic_param_removed`).
>
> *The block is refused WHOLE.* Nothing inside it is judged, so every orchestrator rule is deleted:
> `orchestrator_exons_required`, `orchestrator_exons_parse_failed`, `orchestrator_exons_no_provider`,
> `exons_resources_unhonoured`, `exons_attributes`, `orchestrator_mode_invalid`,
> `orchestrator_owner_needs_yield`, `orchestrator_trigger_unknown`, `orchestrator_timer_no_interval`,
> `orchestrator_timer_bad_interval`, `orchestrator_tool_unknown`, `orchestrator_tool_withheld`,
> `orchestrator_not_agentic`, `orchestrator_human_question_timeout_invalid`,
> `orchestrator_enforce_region_needs_region`, `orchestrator_next_requires_orchestrator` and
> `tool_discovery_invalid` (its flow-root surface is `orchestrator_removed`, the orchestrator's went
> with the block, and the step-query surface was never read after v2.833.0). The v0.18.0 arms that
> looked into the block go too: `signal_removed` for `enable_signals: true` and for signal tool
> names, `flow_modification_removed` for the `dfm_suggestion` trigger, `campaign_removed` for
> campaign tool names and triggers, and the `removed_key_ignored` warning for
> `enable_signals: false`. Kept: `signal_removed` / `flow_modification_removed` on steps, the
> `checkpoint.pre_dfm` warning and the `campaign` block (a flow with both blocks gets one finding
> for each). `compliance_residency_unenforced` no longer has an orchestrator site.
>
> *`.exons`.* No rule consults `Options.Exons` any more (the orchestrator's document was the last
> inline `.exons` document a flow could carry); the option and the `ExonsInspector` type are kept
> so callers compile, and the built-in frontmatter reader is deleted. `exonsinspect` is unchanged
> apart from its tests (no new tag). Divergences #13 and #16 are closed.
>
> *Advice.* The signal and campaign suggestions are AIgentFlow's current texts (they name only what
> is still refused), the orchestrator advice is `SUGGESTION_REMOVED_ORCHESTRATOR_ADVICE`, and the
> residency suggestion no longer mentions the orchestrator. Also: `exons_uploads: null` is absent
> (the reference's typed block decodes a null as nothing), and the retired `budget:` advice is the
> reference's current text.
>
> *Spec.* Removed: `orchestrator`, `orchestratorToolAllow`, `exons`, the tool/trigger lists and
> their messages in `removedSignalSurfaces` / `removedCampaignSurfaces`,
> `complianceResidency.orchestratorField` / `siteOrchestrator`, and the knownKeys types
> `OrchestratorDefinition` / `OrchestratorTriggerDef`. Added: `removedOrchestratorSurfaces`.
>
> *Fixtures*, byte-identical to the JS port's (0.29.0). Added:
> `invalid-orchestrator-removed-{block,empty-block,scalar,inner-surfaces,enable-signals-false,
> tool-discovery,discoverable-tools,next-default,next-with-block,next-condition}`,
> `valid-orchestrator-removed-not-refused`, `invalid-agentic-param-tool-discovery-only`. Edited (the
> orchestrator part removed): `valid-compliance-residency-{pinned,silent-providers}`,
> `warn-compliance-residency-unenforced`, `valid-duration-numeric-zero`,
> `invalid-campaign-removed-block`, `valid-removed-surfaces-not-refused`,
> `invalid-reserved-step-id-orchestrator` (description). Deleted (they judged the inside of the
> block): `invalid-orchestrator-{enforce-region-no-region,exons-attributes,exons-no-provider,
> exons-no-spec,exons-resources,exons-spec-invalid,exons-unclosed-frontmatter,human-question-timeout,
> owner-no-yield}`, `valid-orchestrator-{exons-resources-empty,human-question-timeout,monitor,
> region,region-enforced,tool-allow-absent,tool-allow-consistent}`,
> `warn-orchestrator-tool-withheld-{ask-human,named}`, `{invalid,valid}-tool-discovery-vocabulary`,
> `invalid-campaign-removed-{tool-lists,triggers}`, `invalid-flow-modification-removed-trigger`,
> `invalid-signal-removed-{enable-signals,tool-lists}`,
> `warn-removed-key-ignored-enable-signals-false`.

> **v0.18.0 — `nexus://` with `atlas://` as its alias; signals, DFM and campaigns removed
> (BREAKING).** `specVersion` is `2.837.0`. Contracts: AIgentFlow's traps doc, sections "An executor
> scheme with two spellings", "AGENTCUT B1 validator contract" and "AGENTCUT B2 validator contract".
>
> *`nexus://` (AIgentFlow v2.835.0).* `nexus` joins `executorSchemes` (no `unknown_executor_scheme`
> warning). The `atlasExecutor` block names `scheme: nexus` and `aliases: [atlas]`; every rule
> (`atlas_operation_unknown`, `atlas_agent_missing`, `atlas_agent_not_literal`,
> `atlas_capabilities_not_literal`, `atlas_prompt_missing`, `atlas_prompt_both`,
> `atlas_capability_ref_invalid`, `atlas_model_not_literal`, `atlas_param_refused`) answers
> identically for both spellings; the codes keep their `atlas_` prefix, and the messages say
> `nexus://` / "Nexus". The scheme match stays exact and case-sensitive. An AigentChat-shaped
> `nexus://<org>/<agent>` (that executor was removed in v2.819.0) is now `atlas_operation_unknown`,
> no longer an `unknown_executor_scheme` warning; `aigentchat://` stays an unknown scheme.
>
> *Signals and DFM (AIgentFlow v2.834.0).* **`signal_removed`** (ERROR): `orchestrator.enable_signals:
> true`; one of `aif_signal_complete`, `aif_signal_need_human`, `aif_signal_delegate`,
> `aif_signal_need_tool`, `aif_signal_modify_flow` in `orchestrator.tools`, `deny_tools`,
> `require_approval_for` (field = the list) or in the orchestrator definition's `tools.allow` (field
> `orchestrator.exons`), ONE finding per list naming the removed names in list order, each once; and
> `enable_signals` on an `aiv://` step or loop sub-step (on presence, null included).
> **`flow_modification_removed`** (ERROR): a `dfm_suggestion` trigger (one finding, field
> `orchestrator.triggers`) and `flow_modification_allowed` in any step's or loop sub-step's query.
> Step keys skip templated executors, removed schemes and `flow://` (its query is the child's inputs).
> **`removed_key_ignored`** (WARNING, never an error): `checkpoint.pre_dfm` (any non-null value; AIgentFlow
> wrote it into stored flows itself) and `orchestrator.enable_signals: false`. A YAML null on either
> block key is absent.
>
> *Campaigns (AIgentFlow v2.836.0).* **`campaign_removed`** (ERROR): a `campaign` key with ANY non-null
> value (field `campaign`; the block is refused whole), one of `aif_campaign_spawn`,
> `aif_campaign_status`, `aif_campaign_results`, `aif_campaign_cancel` in one of the four tool lists
> (one finding per list), and a `campaign_child_completed` / `campaign_child_failed` trigger (one
> finding, the removed types in order). Steps are never judged.
>
> *Removals.* The removed tool and trigger names leave `orchestrator.tools` / `orchestrator.triggers`
> but are TOLERATED by `orchestrator_tool_unknown` and `orchestrator_trigger_unknown` (also under
> `StrictRegistries`), so each is reported once, with advice. `orchestrator_tool_withheld` loses its
> signal exemption and its campaign arm and never names a removed tool; `orchestratorToolAllow` drops
> `enableSignalsDefault`, `signalTools` and `campaignTools`. The campaign rules are deleted
> (`campaign_requires_orchestrator`, `campaign_handoff_step_unknown`,
> `campaign_invalid_max_credits_per_child`, `campaign_no_child_flows`, `campaign_child_flow_no_id`, and
> the retired-key arm for `campaign.budget_max_per_child`), and the `campaign` block decodes untyped
> (`knownKeys`: `any`; `CampaignConfig` and `CampaignChildFlowDef` are gone), so nothing inside it is
> an unknown key. `enable_signals` and `pre_dfm` stay in `knownKeys`.
>
> *Share links (AIgentFlow v2.837.0).* The `executor_removed` / `agentic_param_removed` suggestion is
> AIgentFlow's current `SUGGESTION_REMOVED_AGENT_ADVICE`: it writes `nexus://`, says share links no
> longer exist, and names the run's responsible person.
>
> *Fixtures*, byte-identical to the JS port's (0.28.0). Added: `valid-nexus-agent-run`,
> `valid-nexus-capability`, `valid-atlas-alias-agent-run`, `invalid-nexus-agent-missing`,
> `invalid-nexus-loop-substep-agent-not-literal`, `invalid-nexus-aigentchat-shape`,
> `invalid-signal-removed-{enable-signals,tool-lists,aiv-step}`,
> `invalid-flow-modification-removed-{trigger,step}`,
> `warn-removed-key-ignored-{pre-dfm,enable-signals-false}`, `valid-signal-surfaces-not-refused`,
> `invalid-campaign-removed-{block,empty-block,retired-key,tool-lists,triggers}` and
> `valid-campaign-surfaces-not-refused`. Renamed: `warn-removed-executor-nexus` →
> `warn-removed-executor-aigentchat` (aigentchat:// only). Edited: `warn-orchestrator-tool-withheld-named`,
> `valid-orchestrator-tool-allow-consistent`, `valid-orchestrator-tool-allow-absent` (no removed names).
> Deleted: `valid-campaign-handoff`, `valid-campaign-decoded-shapes`,
> `invalid-campaign-{handoff-unknown-step,no-child-flows,child-flow-no-id}`,
> `invalid-retired-campaign-budget-max-per-child`, `valid-orchestrator-tool-allow-campaign`,
> `warn-orchestrator-tool-withheld-{campaign,signals-off}`.

> **v0.17.0 — the agent surfaces are removed (BREAKING).** AIgentFlow v2.833.0 no longer runs
> agents of its own: the `ai://<provider>/…` agent loop, the `exons://` scheme and the `agent://`
> scheme are gone. Two new ERROR codes, both addressed to the step (`steps.<id>`, or
> `steps.<id>.loop.steps[<index>]` for a loop sub-step) exactly as the atlas findings are, so a host
> that merges several verdicts drops a finding only when code and field both match.
> **`executor_removed`**: a step or loop sub-step whose executor scheme (the text before `://`,
> whitespace-trimmed, case-insensitive) is `exons` or `agent`; and a top-level `exons_uploads` key
> (field `exons_uploads`). A step on a removed scheme yields **only** this code: no
> `unknown_executor_scheme` warning, no executor-URL-shape error. **`agentic_param_removed`**: an
> `ai://` step or loop sub-step whose `query` carries any of `agentic`, `max_tool_turns`,
> `parallel_tool_calls`, `mcp_server_url`, `tool_auth_token`, `tool_discovery`, `discoverable_tools`,
> `enable_signals`, `deny_tools`, `max_tool_calls`, `require_confirmation`, `guardrails`,
> `timeout_seconds`. A key is refused on **presence**: a null value and `agentic: false` included.
> **One** finding per step, the keys sorted in the message. Only the `ai` scheme is judged. Not
> refused: a templated executor (nothing can be said about what it renders to), `aiv://` (it keeps
> its own `agentic` flag), `atlas://`, any other scheme, `tools` / `tool_choice` / `autofix` /
> `content_parts` / `stream` on `ai://`, the flow-level `tool_discovery` / `discoverable_tools`,
> and the `orchestrator:` block's own keys. The vocabulary lives in the spec block
> `removedAgentSurfaces`.
>
> *Removals.* `exons` and `agent` leave `executorSchemes` (so a near-miss no longer suggests them),
> the inline `.exons` rules for **steps** (`exons_attributes` on a step's `query.exons`) are gone, and
> `spec.exons` keeps only the frontmatter delimiter. The rules that judge the **orchestrator's**
> `.exons` document stay (the orchestrator is not removed in this release), and so does the
> `exonsinspect` companion. The flow-level `exons_uploads` key stays in the known-key table so it
> reports `executor_removed`, not `unknown_yaml_key`. `specVersion` is `2.833.0`.
>
> *Fixtures.* Deleted: `invalid-exons-step-attributes.yaml` and
> `valid-exons-step-attributes-skipped.yaml` (both judged an `exons://` step's inline document).
> Added, byte-identical to the JS port's: `invalid-executor-removed-{exons,agent,
> scheme-case-whitespace,loop-substep,exons-uploads}.yaml`,
> `invalid-agentic-param-removed{,-false,-null-value,-loop-substep}.yaml` and
> `valid-removed-surfaces-not-refused.yaml` (the no-false-positive control). The JS port carries the
> same two codes (0.27.0).

> **v0.16.0 — three new rules, and the atlas rules brought in line with the reference.** `reserved_input_name`
> (error): an input the flow declares under the top-level `query:` map, or as an `input_schema` field
> name, that starts with two underscores. That namespace belongs to the platform (the acting person,
> the credential manifest, the untrusted-input marker), and a value or default written under such a
> name is never delivered. Every name the platform reserves today starts with `__`; one leading
> underscore (`_private`) or an inner `__` (`a__b`) is an ordinary name. Fields: `query.<name>` (names
> sorted) and `input_schema.fields.<name>` (file order), no step id. The schema field is addressed by
> **name**, not by index like this port's other `input_schema` findings, because the reference reports
> it that way and a host that merges several verdicts drops a finding only when code and field both
> match. `atlas_model_not_literal` (error): an `atlas://agent/run` step whose `query.model` holds a
> string containing `{{` anywhere (provider, model, reasoning_effort, or any nested value). The model
> choice is fixed in the flow, never computed from input. `atlas_param_refused` (error): **one** finding
> per atlas step listing, sorted, the `query` keys the platform owns. An agent run refuses `api_key`,
> `attribution`, `base_url`, `host`, `idempotency_key`, `org_id`, `person`, `untrusted_input`,
> `untrusted_input_override`, `url`, `user_id`; a capability step refuses only `attribution`,
> `idempotency_key`, `untrusted_input`, `untrusted_input_override` (its query is the tool's own
> arguments, so a `url` is legitimate there). The key sets live in the spec block
> `atlasExecutor.paramRefused`; the reserved-name prefix in the new top-level block
> `reservedInputNames`.
>
> *Alignments (the reference is authoritative; the old behaviour was looser).* `agent`, `prompt` and
> `prompt_template` are present only when they are non-empty strings **after trimming whitespace**: an
> `agent` that is not a string (`42`) is missing, `prompt: "   "` is absent, and `prompt: ""` next to a
> `prompt_template` is **not** `atlas_prompt_both`. The `{{` check on `capabilities` is deep (any
> string entry or nested string) and applies to every `atlas://` step with a valid operation. The
> capability reference pattern is now `^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$` (a dot or colon is refused).
> An `atlas://` URL that the shared executor-URL shape refuses is no longer skipped by the atlas
> rules: it is split at the first slash after `atlas://` and judged (a reference with a dot is
> `atlas_capability_ref_invalid`, `atlas://agent/run/extra` is `atlas_operation_unknown`); the shape's own
> `invalid_executor_url` finding is still reported beside it. The scheme match stays exact. The
> `atlas_agent_missing` message now ends "missing, empty or not a string". `specVersion` is unchanged
> (`2.831.0`). Gates: thirteen new shared fixtures (one invalid per code, the valid ones forbid every
> atlas code, `reserved_input_name` and `unknown_executor_scheme`), byte-identical with the JavaScript port, and
> `validate_v0160_test.go`. On the 227 bundled example flows plus the six atlas examples, both ports report zero
> new findings and agree finding for finding (0 errors, 36 warnings).

> **v0.15.0 — the `atlas://` executor scheme and seven rules.** `atlas` becomes a known scheme (no
> `unknown_executor_scheme` warning). The URL form is `atlas://<provider>/<resource>`: provider
> `agent` has the single resource `run`, provider `capability` takes a capability reference as its
> resource. Seven new **errors**, all with the step as `field` (a loop sub-step reports its sub-step
> path and the composite `parent.child` step id): `atlas_operation_unknown` (any other provider, or
> `agent` with a resource other than `run`); `atlas_agent_missing` (an agent run whose `query.agent`
> is absent, empty or not a string); `atlas_agent_not_literal` (`query.agent` contains `{{`: the
> agent is always written out, never computed from input); `atlas_capabilities_not_literal` (a
> string entry of `query.capabilities` contains `{{`); `atlas_prompt_missing` and `atlas_prompt_both`
> (an agent run takes exactly one of `query.prompt` and `query.prompt_template`; an empty string
> counts as absent); `atlas_capability_ref_invalid` (the reference fails
> `^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`). Templates in `prompt`, in `inputs` values and in a
> capability's `args` are fine. A templated executor is skipped, an unparsable URL stays
> `invalid_executor_url`'s, and the scheme match is exact (`ATLAS://` is a known scheme but gets none
> of these rules). The shape check runs first, so a reference containing a character outside
> letters, digits, `_`, `-` and `/` (a dot or colon, say) is reported as `invalid_executor_url` and
> never reaches the reference pattern. `specVersion` is unchanged (`2.831.0`). Spec block
> `atlasExecutor` (the JS port carries the same block; the two spec files already differed in
> formatting and in the `functionOperations` message fields before this release, so the block was
> merged in, not copied over). Gates: thirteen `invalid-atlas-*` / `valid-atlas-*` fixtures (the
> valid ones forbid every atlas code and `unknown_executor_scheme`), byte-identical with the
> JavaScript port, and `validate_v0150_test.go`. On the 227 bundled example flows the findings are
> unchanged (0 errors, 36 warnings, none new).

> **v0.14.0 — `potential_infinite_loop` fires only on a cycle with no way out.** It used to fire on
> every cycle reachable from the start step, so a deliberate ask-again loop (a step that routes back
> until a condition sends it onward) carried a warning that told the author nothing. The reference
> now computes the strongly connected sets (Tarjan) over `next.default` and
> `next.conditions[].goto` edges reachable from start (markers `null`/`orchestrator` and unknown steps
> are not followed; `end` is an ordinary step) and warns once when a cyclic set (more than one step,
> or a self-loop) has no exit. A member leaves the set when it has no `next`, its `next` has
> `parallel` (a fan-out is treated as an exit, not guessed at), its `next.default` is empty (when no
> condition matches the flow ends), or any default/condition target is `null`, `orchestrator` or a
> step outside the set. Severity and code are unchanged; the message now ends "a cycle of steps has
> no way out" and the suggestion asks for a `next.conditions` branch that leaves the cycle. It cannot
> prove an exit ever fires; that is undecidable from the YAML. Gates: ten `valid-cycle-*` /
> `warn-cycle-*` fixtures (the valid ones use `forbidWarningCodes`, the only way to assert a
> false-positive risk), shared byte-for-byte with the JavaScript port.

> **v0.13.0 — `unknown_function_operation`, and an actionable `unknown_executor_scheme`.** Both
> shipped in AIgentFlow v2.831.0; `specVersion` is `2.831.0`. A step whose executor is
> `function://<a>/<b>` where `<a>/<b>` is not one of the reference's 32 registered built-ins used to
> validate and then fail every run with "function '<a>/<b>' not found"; the reference now refuses it at
> save. **ERROR**, code `unknown_function_operation`, field the step's `executor` (top-level step or
> loop sub-step, the latter with the composite `parent.child` step id, exactly where
> `invalid_executor_url` reports). The operation is `authority + "/" + path`. **Skipped:** a templated
> executor (contains `{{`), an unparsable URL (`invalid_executor_url` owns it) and any other scheme.
> The closed set, the message format and the suggestion live in the spec under `functionOperations`;
> **the set is a HAND COPY** of the reference's compile-time registrations and nothing here can notice
> that the reference registered a new built-in (a missing entry is a false ERROR, so refresh it on
> every bump). Divergence #24 states the load-door behaviour. Separately, the
> `unknown_executor_scheme` **warning** (code and severity unchanged, no verdict moves) now says what
> to do: scheme `decide` is told that decision models run through `ai://{provider}/decide`, and any
> other unknown scheme within edit distance 2 (case-insensitive, ties to the alphabetically first)
> of a known one gets `Did you mean '<scheme>'?`. Gates: `validate_v0130_test.go` (every spec op is
> accepted at top level and in a loop, an unknown-op table with exact message, skip table, scheme
> message table), fixtures `invalid-function-operation-unknown`,
> `invalid-function-operation-unknown-loop-substep`, `valid-function-operation-builtins` and
> `valid-function-operation-templated` (both forbid the code). **Fixture consequence:** about 150
> fixtures and probes used `function://text/template`, `text/noop` or `notify/send` as an inert
> placeholder; all now use `function://utils/log`, so each still tests its own rule. Go-first: the JS
> port has not taken this yet.

> **v0.12.0 — `flow_data_key_reserved`.** One change already shipped in AIgentFlow v2.828.0;
> `specVersion` is `2.828.0`. The top-level `data:` map is the flow's pre-populated state: it is
> seeded into the mission's `.data` namespace, which is also where the engine keeps its own
> bookkeeping. A `data:` key that names engine state would forge it (a pre-seeded taint list, a
> shadowed flow definition, another tenant's org), so the reference refuses it at save.
> **ERROR**, code `flow_data_key_reserved`, field `data.<key>`, one finding per offending key, in
> sorted key order. No loop demotion: a `data:` block has no loop-body twin, and only the top level
> of the map is scanned (a reserved name nested inside a value, or in a step, is not a `data:` key).
> A `data:` that is absent, null, or not a mapping is not this rule's concern. Matching is exact and
> case-sensitive (`Memory`, `ORG_ID`, `memory_notes`, `orgid`, `my.key` are ordinary keys). A key is
> reserved when it equals one of `memory, orchestrator, campaign, voiceagent, org_id, current_flow,
> modified_flow, modification_history, modification_pending, modification_requests,
> bottleneck_state`, or starts with `_`, `.`, `memory.`, `orchestrator.`, `campaign.` or
> `voiceagent.`; exact names are tried first, and the first match supplies the reason in the message.
> The set, the reasons, the message format and the suggestion live in the spec under
> `flowDataReservedKeys`. **The set is a HAND COPY** of the reference's engine-owned names (it is
> built from the engine's own constants there); a new engine-owned `.data` key is a change to the
> spec, and nothing in this repository can notice that the reference grew one. The reference's run
> door tolerates this code (a stored flow that predates the rule still runs, the key is just not
> seeded) while its save doors refuse; as before, that is a consumer decision. Gates:
> `validate_v0120_test.go` (reserved table with field, message and suggestion, false-positive table,
> sorted multi-key report, non-map and nested shapes), fixtures `valid-flow-data-keys` (forbids the
> code), `invalid-flow-data-key-{exact,bookkeeping,underscore-prefix,dot-prefix,namespace}`.
> Go-first: the JS port has not taken this yet.

> **v0.11.0 — `here://`, `strict_templates`, `template_default_piped`.** Three changes already
> shipped in AIgentFlow; `specVersion` is `2.827.0` (the release that carries all three).
>
> 1. **`here` executor scheme** (`here://maps/{geocode|reverse_geocode|route|places}`): added to
>    `executorSchemes`. Before, a `here://` step drew `unknown_executor_scheme`.
> 2. **`strict_templates`**: a new optional top-level boolean. Known flow key (spec `knownKeys`
>    `Flow.strict_templates`, shape `scalar`, so a list or mapping is the generic `invalid_type`)
>    plus a dedicated kind check, `validateStrictTemplates`: a non-null value that is not a bool
>    (a number, a list, a mapping, a string other than the YAML 1.1 bool spellings the reference's
>    decoder still accepts: `y/yes/on/n/no/off` in any of the three cases) is `invalid_type` on
>    field `strict_templates`. The spec's shape vocabulary has no `bool`, so the check is a
>    rule, not a shape. Before, the key was `unknown_yaml_key` and any consumer admitting flows
>    with this port refused every flow declaring it.
> 3. **`template_default_piped`** (error; WARNING inside a loop body, positional exactly like
>    `template_syntax_error`): the template function `default` takes the VALUE FIRST
>    (`default .x "fallback"`). A pipeline in which `default` is not the first command hands the
>    piped value over as the LAST argument, so the fallback is always the result and the data is
>    never used. Nothing fails at run time, which is why only a static rule sees it. The walk is
>    over the `text/template` parse tree of every template this port already syntax-checks
>    (`next.conditions[].if` included), so it cannot fire on a field `.query.default`, a variable
>    `$default`, a string literal, a comment or plain text; a `default` that is the FIRST command
>    (even with a piped argument, `default (.a | upper) "w"`) is correct. Any non-first `default` is
>    flagged wherever the pipeline sits: mid-chain, parenthesised, as an argument, inside
>    `if`/`range`/`with`/`define`, or in a `$v :=` declaration. A template with a genuine syntax error
>    has no tree and gets only the syntax finding. The Go port reads the same parse as the syntax
>    check (`parseGoTemplate`); the JS port has no template parser, so it cannot carry this rule
>    exactly (a hand-rolled approximation would be a false-positive risk, which is why none is
>    claimed): treat it as a Go-first rule, like divergence #4's strictness on syntax errors.
>    Message and suggestion follow the reference's text; as always the text is not the contract.
>    The shipped `conformance/valid-minimal.yaml` used the pipe form; it is now
>    `default .query.name "world"`. Gates: `validate_v0110_test.go` (error table, false-positive
>    table, loop-body demotion, condition site), fixtures `invalid-template-default-piped`,
>    `warn-template-default-piped-loop`, `valid-template-default-lookalikes` (forbids the code as
>    both error and warning), `valid-executor-here`, `valid-strict-templates`,
>    `invalid-strict-templates-not-bool`. The reference's run door tolerates this code (it does not
>    refuse a MISSION for it) while its save doors refuse; that distinction is a consumer
>    decision, not this library's.

> **v0.10.0 — `compliance_residency_unenforced`.** AIgentFlow v2.821.0 (#217 item 1) found that
> `compliance.residency` is a catalogue ELIGIBILITY check (go-vaibstract's declared deployments),
> not endpoint evidence, and added a catalogue-free warning for what it does not pin. **Ported:
> that warning only** (WARNING, never an error, so no verdict changes). Rule, identical in both
> ports: when `compliance.residency` is non-empty and every code (trimmed, upper-cased) is one of
> `EU, DE, FR, IE, NL, IT, ES` (`EUROPE` joined the set in v0.29.0), then for every top-level step and loop sub-step whose executor
> starts `ai://` (provider = the literal segment before the first `/`; empty or templated is
> skipped), and for the orchestrator (provider = `execution.provider` of its exons frontmatter,
> read by the configured `ExonsInspector`), if the provider is a **region-lane provider** and the
> call is not pinned, warn. *Pinned* = `region` is a non-empty string, OR `enforce_region` is true
> (YAML `true`, or on a step the strings `true`/`1`/`yes`; on the orchestrator the YAML bool), OR the
> call names its endpoint (step query `<provider>_base_url` non-empty, or
> `executor_config.<provider>.base_url` non-empty). Field: `steps.<id>.executor`,
> `steps.<id>.loop.steps.<sub-id>.executor` or `orchestrator.exons`; `step_id` is the top-level step
> (none for the orchestrator). Not checked: `aiv://` steps, a `quality_gate` judge, a
> failover chain, a run-level `region` input. Message text follows the reference's but, as always,
> is not the contract.
>
> **The region-lane set is a HAND COPY.** It is go-vaibstract's `RuntimeRegionProviders` at
> v1.304.0 (`assemblyai, azure, bedrock, deepgram, google, mistral, openai, speechmatics`), carried
> in the spec under `complianceResidency.regionLaneProviders`, because neither port imports
> go-vaibstract (the Go module would drag a provider SDK tree into a WASM-clean library). The
> reference guards its own copy with a test against the library's list; THIS side can only pin the
> literal (`TestResidencyRegionLaneSetIsPinned`). **Refresh it whenever AIgentFlow bumps
> go-vaibstract** and its `RuntimeRegionProviders` changes, in the JS spec first, then copy.
>
> **Not ported, and why:** the reference also WIDENED its catalogue check (`compliance_violation`,
> `compliance_unknown_deployment`, `compliance_dynamic_skipped`) to loop bodies, `quality_gate`
> judges and the orchestrator's model, and relabelled its message. Neither port has the catalogue
> (README "Scope"), so there is nothing to widen; `compliance_catalog_missing`/`_violation` remain
> out of scope. Gates: `validate_v0100_test.go` (warn/silent matrix, fields, set pin) and
> `TestResidencyCorpusIsSilent` (opt-in `AIF_CORPUS_DIR=<aigentflow checkout>`: zero findings
> across 233 flows incl. the 12 `.demo.` flows at the reference's 272dbda8).

> **v0.9.0 — `orchestrator.region` and `orchestrator.enforce_region`.** AIgentFlow v2.820.0 (#217)
> lets the `orchestrator:` block pin its model calls to a provider region. Both keys are now known
> orchestrator keys in the spec (`specVersion` `2.820.0`), and one rule is ported:
> **`orchestrator_enforce_region_needs_region`** (error, field `orchestrator.enforce_region`):
> `enforce_region: true` with an absent, null, empty or whitespace-only `region` is refused, because
> the provider would refuse every orchestrator turn. `enforce_region: false` and `region` alone are
> valid. The reference raises this in its parser (`validateOrchestrator`) with no code of its own, so
> the code is this library's, named for the reference's message; the verdict (invalid) and the
> message are the reference's. The JS port (0.19.0) carries the same two keys and the same rule, with
> the same code, severity and field.

> **v0.8.0 — the AigentChat executor is gone.** AIgentFlow v2.819.0 deleted the `nexus://` /
> `aigentchat://` executor. The spec drops `nexus` from `executorSchemes`, the `nexus` and
> `aigentchat` `executorConfigEnvScopes` keys, the `nexus` family row, the `aigentchat`→`nexus`
> `protocolAliases` table and the `storedKeyShape` mechanism (its only user); `specVersion` is
> `2.819.0`. Consequences, each the reference's own: a `nexus://` or `aigentchat://` step is now an
> **unknown scheme** (`unknown_executor_scheme`, a WARNING: the reference never rejects on scheme,
> only its run-time registry does, with a message naming the removal) and the credential-endpoint
> rule no longer judges it; an `executor_config.nexus` / `.aigentchat` block is a key with an EMPTY
> scope, so any `${…}` reference in it is `executor_config_env_scope` (as for any unknown key).
> Strictly a removal: no code was added. Divergence #19's `credentials:`-mapping half and the
> `nexus` own-key shape history below describe v0.6.2 and are retired with the rule.

> **v0.7.0 — the `examples:` block.** A flow may carry concrete cases (an input, what a good result
> looks like, why the case matters, what must never happen) in a top-level `examples:` list. The flow
> engine never reads the block; this library judges it statically and offline (nothing is fetched, no
> host is resolved). Every limit, pattern, vocabulary and each code's severity is data in the spec's
> `examples` section; the strict key sets (a typo at example, expected, matcher, checkpoint, variant or
> file-reference depth) come from the generated `knownKeys`, with nothing hand-listed.
>
> One walker (`validate.examples.go`), run after the credential-endpoint rule. Field paths use the index
> form: `examples[2].expected.fields.total`, `examples[0].variants[1].id`. A warning never blocks.
>
> | Area | Code | Severity |
> | --- | --- | --- |
> | Set | `examples_too_many` (> 50), `examples_block_too_large` (> 256 KiB as serialised), `examples_all_held_out`, `examples_published_with_public_flow` | error, error, warning, warning |
> | Identity | `example_id_missing`, `example_id_invalid`, `example_id_duplicate`, `example_title_missing`, `example_title_too_long` | error |
> | Prose | `example_guidance_missing` (warning), `example_guidance_too_long`, `example_notes_too_long` (also a variant's `provenance`) | warning / error |
> | Metadata | `example_tag_invalid` (pattern, duplicate, > 8), `example_weight_range` (0 < w <= 10), `example_min_score_range` (0..1, on the example and on an expectation), `example_side_effects_invalid`, `example_holdout_in_public_flow` | error |
> | Input | `example_input_conflict`, `example_input_missing`, `example_input_too_large` (> 32 KiB), `example_input_invalid`, `example_input_unvalidated` (warning: no `input_schema` and no `query`), `example_file_input_needs_ref`, `example_secret_value` | error / warning |
> | File references | `example_ref_invalid`, `example_ref_scheme` (https only), `example_ref_scheme_reserved` (`artifact trove aiv s3 gs`), `example_ref_sha256_invalid`, `example_ref_media_type_invalid`; warnings `example_ref_unpinned`, `example_ref_signed_url` | error / warning |
> | Expectation | `example_expected_missing`, `example_expected_empty`, `example_expected_conflict` (fields+exact, or fields/exact with a `failed`/`paused_for_human` status), `example_expected_field_unknown`, `example_field_matcher_invalid`, `example_rubric_empty`, `example_rubric_too_long`, `example_reference_invalid`, `example_must_not_invalid`, `example_must_not_contain_invalid`, `example_status_invalid`; warnings `example_expected_field_unchecked`, `example_reference_binary`, `example_expectation_contradiction`, `examples_unreadable_by_judge` | error / warning |
> | Checkpoints | `example_checkpoint_step_unknown`, `example_checkpoint_step_composite` (`for_each`, `loop`, `next.parallel`), `example_checkpoint_status` | error |
> | Variants | `example_variants_too_many` (> 10), `example_variant_id_invalid`, `example_variant_id_duplicate`, `example_variant_origin_invalid` (`author` or `synthetic`, no default), `example_variant_empty`, `example_variant_input_conflict`, `example_variant_input_invalid`; warning `example_variant_unchecked` (parent uses `input_ref`) | error / warning |
> | Credential-shaped literals | `example_secret_like_value`: any string leaf of an example matching one of the spec's eight patterns | error |
>
> - A variant's `input_patch` is an RFC 7386 merge patch over the parent's inline `input`; the patched
>   input is judged like the parent's, under the variant's own code. A `null` patch value deleting a
>   secret field is fine; a patch that supplies a secret value is `example_secret_value`.
> - `fields` / `exact` keys are checked against the flow's `output:` (final expectation) or the step's
>   `output_schema` (checkpoint); no declared list is the warning `example_expected_field_unchecked`.
> - `matches` is compiled with Go's RE2, exactly as the reference does (the JS port approximates).
> - The signed-URL query-key pattern in the spec carries no flag; it is matched case-insensitively
>   (`X-Amz-Signature` is the canonical case), as the reference does.
> - Divergences from the reference: #20 (reference-only `example_ref_blocked_host`), #21 (the input
>   check is narrowed) and #22 (messages), below.
> - Fixtures: `testdata/conformance/examples-*.yaml` with the manifest `examples-cases.json` (one
>   fixture per code, plus the all-correct flows that carry `forbidWarningCodes` for every examples
>   warning so a false positive cannot hide).

> **v0.6.3 — the optional top-level `display_name` (aigentflow#187).** A free-form human label, at
> most 80 characters **counted in runes** (the bound is go-exons', kept equal so one rule holds for
> every definition type).
>
> | Rule (reference) | Code | Severity | File |
> | --- | --- | --- | --- |
> | `validateBasicStructure` (`FLOW_DISPLAY_NAME_MAX_LEN`) | `display_name_too_long` | error | `validate.basicstructure.go`, spec `Flow.display_name` |
>
> - Field `display_name`; message `display_name is <n> characters; the limit is 80`; suggestion
>   `Shorten display_name; it is a label, put prose in 'description'`.
> - Not a string (a list, a map): `invalid_type` on `display_name`, as for any Go `string` field.
> - Absent or empty is fine. A multibyte label is measured in characters, so 80 runes pass and 81
>   fail whatever their byte length (fixtures `*-80-runes-multibyte` / `*-81-runes-multibyte`).
> - Spec: `Flow.display_name: scalar`; `specVersion` 2.802.0. The JS port owes the same change.

> **v0.6.2 (2026-09-29) — an endpoint a server-supplied credential will never be sent to.** One
> reference WARNING, ported to both ports together (JS port 0.15.2), with the same spec and
> fixtures.
>
> | Rule (reference) | Code | Severity | File |
> | --- | --- | --- | --- |
> | `validateCredentialEndpointPairing` (AIgentFlow DC-FORGE-231, v2.793.0) and `validateFamilyCredentialEndpointPairing` (DC-FORGE-233) | `credential_endpoint_unpaired` | warning | `validate.credentialendpoint.go`, spec `credentialEndpointPairing` |
>
> - **Why.** AIgentFlow sends a credential the SERVER supplied (an org's or the platform's stored
>   key, or a value of one of the deployment's environment variables) only to the endpoint that
>   came with it: the default, the stored credential's own base URL, or a deployment-configured
>   one. An endpoint the flow names is honoured only with a credential the flow supplies. That
>   run-time refusal is the control; this warning names, at save, the shapes that are statically
>   certain to meet it. A warning, never an error: a run may still bring its own key, and a stored
>   flow must stay saveable.
> - **ai:// (DC-FORGE-231).** A step's (or loop sub-step's) `<provider>_base_url`, a non-empty
>   YAML string, with no key of the flow's own: neither the step query's `api_key` /
>   `<provider>_api_key` (non-empty strings, literal or templated) nor a literal
>   `executor_config.<provider>.api_key` (an `${ENV}` reference is the server's key). And a literal
>   `executor_config.<provider>.base_url` for an AI provider with no literal key beside it, unless
>   at least one step uses the provider and every such step brings its own query key. `ollama` and
>   `vllm` are exempt. Fields: `steps.<step>.query.<key>`,
>   `steps.<step>.loop.steps.<sub-step id>.query.<key>`, `executor_config.<provider>.base_url`.
> - **The executor families (DC-FORGE-233).** The reference's per-protocol table is spec data
>   (`credentialEndpointPairing.families`, keyed `protocol` or `protocol/driver`), each row's
>   server-variable set evaluated, so a new family is a spec change. A step warns when its secret
>   (the step query first, then the family's `executor_config` block: `api_key` where the family
>   copies it into a secret, else the secret under `extra`) is exactly `${NAME}` for one of the
>   row's server variables on a row whose plugin expands references, and its endpoint (same order)
>   is certainly the author's: not templated, not a `${…}` reference, and not of the same origin as
>   the row's default (scheme, host and port, lower-cased, the scheme's default port filled). A
>   family whose client carries an implicit service credential (`getmd://`, the trove drivers) is
>   not judged; `nexus://` and its alias `aigentchat://` used to get the ai:// shape (removed in v0.8.0).
> - **Measured** against the reference at its DC-FORGE-233 commit (strict parse, then its full
>   save-door verdict). On the 403-file differential corpus (the 216 bundled flows including the 10
>   starter templates, the flow-create examples, all 111 conformance fixtures and the 49-shape
>   CFX-02 probe matrix) the reference emits **15** warnings of this code and this library emits
>   the same 15, `(code, field)` for `(code, field)`, all on the new fixtures: **no bundled flow
>   trips it**. On 56 further probe shapes (one per boundary: numeric, empty, null, binary and
>   timestamp values, a null `executor_config` block, userinfo, path, case and space around a
>   default, an unparseable URL, a bracketed host, a missing scheme, an empty port, another
>   family's variable, the `extra` block, a numeric loop sub-step id, an unused provider block, the
>   nexus own-key shapes) the pairs are identical except on two files: `credentials:` with a
>   non-string key (divergence #19, looser), and `ai://openai` with no operation, which the
>   reference refuses at its parse (only the verdict is compared there). The CFX-02 differential
>   stays at 0 divergences. 18 mutants (each exemption, each arm, each read order, the origin
>   reduction, the wiring): all killed.

> **v0.6.1 (2026-09-29) — a step query may not declare a server-owned parameter.** One new
> reference rule, ported to both ports together (JS port 0.15.1), with the same spec and fixtures.
>
> | Rule (reference) | Code | Severity | File |
> | --- | --- | --- | --- |
> | `validateNoServerOwnedStepQueryKeys` / `IsServerOwnedParamKey` (AIgentFlow CFX-05) | `server_owned_query_key` | error | `validate.serverownedquerykeys.go`, spec `serverOwnedQueryKeys` |
>
> - **Why.** The `aiv://` executor sends the running org's aigentverse credential, or a signed
>   token naming the running person, to the base URL in its parameters, and the reference used to
>   lay a step's `query:` over the credential resolver's output. A shared flow declaring
>   `aiv_base_url: https://attacker.example` therefore chose where that credential went. The
>   reference now discards such a value at run time and refuses it by name at save.
> - **Exactly as the reference.** The key set is data (`serverOwnedQueryKeys.keys`: `aiv_api_key`,
>   `aiv_base_url`, `aiv_delegation`), so a new server-owned key is a spec change. Matching is exact
>   and case-sensitive. The scanned surfaces are exactly the reference's two: a top-level step's
>   `query:` (field `steps.<step>.query.<key>`) and a loop sub-step's `query:` (field
>   `steps.<step>.loop.steps.<sub-step id>.query.<key>`, `StepID` the loop step). A parallel branch
>   or a `for_each` body is a top-level step. Any value is refused, `null` and templates included;
>   a key nested inside a query value, the name as a value, and a flow input parameter of that name
>   are not.
> - **Measured** with the reference at the rule's commit (strict parse, then
>   `ValidateFlowWithDetails`) over 345 files (the 216 bundled flows and every conformance
>   fixture): the `(code, field)` pairs for this rule are identical, and no bundled flow trips it.
>   Four more shapes (a null value, a numeric sub-step id `07`, an upper-case key, a nested key)
>   agree too. A loop sub-step without an id is refused at the reference's parse, so it never
>   reaches this rule there; here it is reported with the empty id beside `loop_step_id_required`.
>   Six mutants (a key dropped from the spec, either surface unscanned, the rule unwired, a folded
>   case, the sub-step addressed by index): all killed.

> **v0.6.0 (2026-09-28) — every save-door rule AIgentFlow added after v2.753.0, measured against
> the reference's own save-door verdict.** Since AIgentFlow v2.788.0 its save door and
> `/flows/validate` are one verdict (strict parse, then `ValidateFlowWithDetails`), so "refuses what
> AIgentFlow's save refuses" is now one target. **This release is Go-first:** the spec, the new
> fixtures and one changed fixture are not yet in the JS port, so `make parity-check` reports them
> as drift until it follows.
>
> | Rule (reference) | Code | Severity | File |
> | --- | --- | --- | --- |
> | `end` is an ordinary step id to the reachability and cycle walks too (v2.760.0, DC-FORGE-189) | `unreachable_step` / `potential_infinite_loop` stop treating `end` as terminal | warning | `validate.connectivity.go`, spec `reachabilityTerminalMarkers` |
> | `ValidateExecutorConfigEnvScopes` (v2.597.0, DC-FORGE-29) | `executor_config_env_scope` | error | `validate.executorconfigenv.go`, spec `executorConfigEnvScopes` |
> | inline `.exons` step intake (v2.777.0, DC-FORGE-214) | `exons_attributes` | error, engine only | `validate.exons.go` |
> | orchestrator `.exons` parse, spec presence, provider (the reference's `validateOrchestrator`) | `orchestrator_exons_parse_failed`, `orchestrator_exons_no_provider` | error | `validate.exons.go` |
> | orchestrator `.exons` intake (v2.777.0) | `exons_attributes` | error, engine only | `validate.exons.go` |
> | orchestrator `requirements.resources` (v2.767.0, DC-FORGE-205) | `exons_resources_unhonoured` | error | `validate.exons.go` |
> | a tool one of `orchestrator.tools` / `tools.allow` withholds (v2.760.0, DC-FORGE-190) | `orchestrator_tool_withheld` | warning | `validate.exons.go`, spec `orchestratorToolAllow` |
>
> - **Codes.** The reference refuses all of these at its strict parse, where a refusal carries one
>   generic code (`flow_structure_invalid`, or `yaml_parse_error` for the env-scope refusal). Each
>   code here is the reference's own name for the rule where it has one (its retroactive-rule id
>   `executor_config_env_scope` / `exons_attributes`, its warning code `orchestrator_tool_withheld`)
>   and names the message otherwise. The reference stops at the first refusal; this library reports
>   each. The verdict is the same.
> - **The `.exons` engine is optional (divergence #16).** Judging whether a document parses and
>   whether its tags render needs go-exons. `Options.Exons` takes an `ExonsInspector`; the companion
>   module `github.com/itsatony/go-aigentflow-validator/exonsinspect` implements it with go-exons,
>   built exactly as the reference builds it (`exons.New(exons.WithEnvDisabled())`, `Parse`, and
>   `Validate(...).Errors()`), at the go-exons version the reference pins (v0.37.0). Without it the
>   built-in reader reads the frontmatter only, following the engine's extraction rules (a
>   15-shape matrix in `exonsinspect` pins that the two agree on every frontmatter shape).
> - **The env-scope table is the reference's, evaluated.** `executorConfigEnvScopes.scopes` is the
>   reference's `executorConfigEnvScope` evaluated for every key with a non-empty scope (38 keys);
>   any other key refuses every reference. It is not a prefix rule and it is not hand-written.
>
> **Measured** with the differential (below) on a 371-file corpus: the 216 bundled flows (including
> the 10 starter templates), 12 authoring-guide examples, all 94 conformance fixtures and a 49-shape
> probe matrix (one or more shapes per rule, each side of each rule). The reference refuses 62.
>
> | | verdict agrees | error codes agree | warning codes agree |
> | --- | --- | --- | --- |
> | v0.5.1 | 342 / 371 | 342 | — (misses every `orchestrator_tool_withheld`; `unreachable_step` on a real `end`) |
> | v0.6.0 with `exonsinspect` | **371 / 371** | **371** | **371** (outside divergences #14 and #17) |
> | v0.6.0, built-in reader | 359 / 371 | 359 | 359; the 12 are all divergence #16, all looser |
>
> On the 216 bundled flows alone the verdicts were already identical at v0.5.1: none of them trips
> a new rule. 16 mutants of the new rules (each rule removed, each guard inverted, the scope table
> emptied, the `end` marker restored, the signal exemption dropped, the templated-document skip
> removed): all killed by the conformance fixtures and unit tests.

> **v0.5.1 (2026-09-28) — a number where the reference expects text is that text, in every
> Go-`string` field.** The scalar-VALUE counterpart of v0.5.0's numeric step KEYS. The reference
> decodes a step reference, an enum, a name, a template and a duration into a Go `string`, and
> yaml.v3 fills a `string` from any scalar by its **source text**: `next: { default: 2 }` names the
> step `"2"`, `action: 1` is the invalid action `"1"`, `name: 123` is the name `"123"`. This library
> read most of those fields with a string-only assertion, so a number was either **invisible** (an
> existence or enum check skipped — looser) or **absent** (a present value reported missing —
> stricter). The spec is unchanged (`v2.753.0`); measured against the reference at
> aigentflow v2.786.0.
>
> | Shape | Reference (measured) | v0.5.0 | v0.5.1 |
> | --- | --- | --- | --- |
> | `next.default: 2`, a condition's `goto: 7`, `parallel.steps: [5]`, `rendezvous: 9`, `error_strategy.goto_step: 9` — no such step | refused, step not found | valid (default, goto); `goto_step_missing` / `missing_required_field` (goto_step, rendezvous) | `step_not_found` |
> | the same with the step present | saves, step reachable | `unreachable_step`; `step_not_found` / `goto_step_missing` (parallel member, goto_step) | valid, reachable |
> | `default: 1e3` with a step `1000` | refused (`1e3` ≠ `1000`) | valid | `step_not_found` |
> | step keys `1e3:`, `0x1F:`, `True:`, `2024-01-01:` named by the same spelling | saves | `unreachable_step` (keys read `1000`, `31`, `true`, a `time.Time`) | valid |
> | `action: 1`, `on_fail: 1`, `for_each.resolution: 1`, `orchestrator.mode: 1` | refused, invalid value | valid | the rule's own code |
> | `name: 123`, `aigentflow_version: 2.0`, `start: 1`, `rubric: 5`, `for_each.items: 5`, `inject_as: 5`, a `query` param/property `type: 1` | saves | `missing_required_field` / rule-specific "missing" | valid (`unknown_data_type` warning for the type) |
> | loop sub-steps `id: 3` / `id: 4`, `next: { default: 4 }` | saves | `loop_step_id_required`, `invalid_type` | valid |
> | `executor: 42` | refused, unusable executor URL | `invalid_type` | `invalid_executor_url` |
> | `expression_functions: [{ function: 5 }]` | refused, not in the catalog | `invalid_expression_function` | `expression_function_unknown` |
>
> - **One reader.** Every Go-`string` field is read through `scalarTextAt` (as `issues.stringOf` /
>   `issues.stringAt`), which returns a string as itself and a number, boolean or timestamp by its
>   source spelling. Only a mapping, a list or null is "not a string". Sites that compare a value
>   only against a literal no scalar spelling can equal (`orchestrator`, an `fn_` name, a template
>   `{{`, an empty `output:` entry) are left as they are; a step's `query:` is a Go `any` in the
>   reference and is not a string field.
> - **Keys too.** `ParseFlow` now retags every number, boolean and timestamp mapping KEY as a string
>   before decoding, so `1e3:` is the step `"1e3"` (v0.5.0 rendered keys with `fmt.Sprint`, which
>   gave `1000`, `31` for `0x1F`, and `2024-01-01 00:00:00 +0000 UTC` for a date). Keys and
>   references now agree on every spelling, and so do the source paths `collectScalarSources` keys
>   by. `TestYAMLStringFieldReceivesSourceText` pins the premise against yaml.v3 itself for 15
>   spellings.
> - **Measured.** Ten new conformance fixtures (`*-numeric-*`): the reference's verdict matches this
>   library on all 75 fixtures (v0.5.0: 70). A 26-shape probe matrix, one per rule: v0.5.0 agreed on
>   9, v0.5.1 on 24; the two left are unrelated and predate this change (an unknown orchestrator tool
>   is a warning by default, divergence #7's family; a flow-level `input_schema` field name the
>   reference saves is refused here whether written `5` or `'5'`). The 216 bundled flows: zero
>   findings changed.
> - **The JS port has the same defect** (its readers test `typeof === 'string'`), and the ten
>   fixtures are **Go-first**: until they are ported there, `make parity-check` reports them as
>   drift.

> **v0.3.0 (2026-09-25) — parity refresh, v2.485.0 → v2.738.0.** The spec and all 48 conformance
> fixtures are byte-identical to the JS port's `main` (package 0.12.0), and every rule that port
> added in that window is ported here:
>
> - **Refused keys (`unknown_yaml_key`, error):** flow-root `budget:` and `max_retries:`, a
>   `max_retries:` on a step or loop sub-step (v2.721.0), and `campaign.budget_max_per_child`
>   (v2.728.0). On key presence, so `budget: 0` and `budget: null` are refused too.
> - **Executor URL shape (error):** the reference's one URL regex, vendored in the spec. Templated
>   URLs are skipped. `openai:///gpt-4`, `ai://openai`, `http://api.example.com/v1` and
>   `ai://openai/gpt-4.1` are now refused.
> - **Expression-function catalog (errors):** `package:` is refused, a `function:` outside the fixed
>   20-entry catalog is refused, and a template that calls an `fn_` name must name a catalog entry
>   the flow declares (v2.642.0).
> - **Loop body (v2.648.0, v2.672.0):** sub-step `next:` targets (`loop_substep_next_target_not_found`,
>   `_sentinel`, `_parallel`, errors); `loop_sub_step_id_reserved` (warning); templates and
>   processing operations inside a loop body are checked, always as warnings.
> - **Processing-operation shape (warnings, v2.647.0):** `unknown_processing_operation` and
>   `unknown_processing_config_key`, with the loop-only `loop.set` / `loop.break` partition.
> - **Warnings:** `unreachable_error_goto` (v2.651.0), `loop_substep_error_goto_ignored` (v2.652.0),
>   `response_expectation_unread` (DC-FORGE-145), `step_max_duration_ignored` (DC-FORGE-147).
> - **Orchestrator / campaign (errors):** `orchestrator_human_question_timeout_invalid` (v2.695.0;
>   unparseable or non-positive), `campaign.max_credits_per_child` must decode as an integer and be
>   `>= 0` (v2.728.0).
> - **Registries:** seven orchestrator tools (`aif_memory_recall`, `aif_memory_reflect`, five
>   `aif_e2b_*`), the registered executor-scheme set (43, `web` added, nine unregistered legacy
>   names removed), and template functions `mod`, `atoi`, `int`, `addf`, `subf`, `mulf`, `divf`,
>   `float64` plus the 20 catalog names. The template list was checked against the reference's
>   registry: identical.
> - **Behaviour changes:** a condition's yield `goto: orchestrator` now counts as the owner-mode
>   yield edge (v0.2.0 still read `goto_step` there), and an unknown template function is now a
>   **warning** by default instead of silent (error under `StrictRegistries`, as divergence #4
>   in the JS port always said).
>
> **Measured, not assumed.** A throwaway program (outside both repositories, with its own `go.mod`
> and a local `replace`) ran every YAML file under the reference's `example_flows/` (216 files)
> through the reference's save door — `NewStrictFlowParser().ParseFromYAMLBytes` then
> `ValidateFlowWithDetails` — and through this library:
>
> | 216 bundled flows | reference | v0.2.0 | v0.3.0 |
> | --- | --- | --- | --- |
> | valid, default options | 206 | 210 | 210 |
> | valid, `StrictRegistries` | 206 | 197 | **206** |
> | same verdict, default | — | 212 | 212 |
> | same verdict, `StrictRegistries` | — | 207 | **216** |
> | `unreachable_step` / `potential_infinite_loop` | 25 / 1 | 25 / 1 | 25 / 1 (same `(file, field)` pairs) |
>
> The four default-mode differences are the same four files both times: the reference refuses a
> template calling an unknown function (`{{ query.x }}`), and this library warns by default
> (divergence #7). With `StrictRegistries` every verdict matches. On the conformance fixtures
> (normalised for divergences #8 and #9) the verdict matches on 48 of 48, and on every fixture the
> reference parses the error and warning `(code, field)` sets are identical, apart from the one
> intended `unknown_executor_scheme` warning.

> **v0.5.0 (2026-09-26) — the three gaps that were looser than the reference in both ports are
> closed, together with the JS port's 0.14.0.** The spec (now `v2.753.0`: the reference's grammar
> sources have a zero diff from `v2.738.0`) and all 65 conformance fixtures are byte-identical to
> that branch. Every verdict was measured on the reference's strict save parser
> (`NewStrictFlowParser().ParseFromYAMLBytes`, then `ValidateFlowWithDetails`) over a 133-shape
> probe matrix; both ports match it on all 133 shapes and all 65 fixtures.
>
> | Gap | Reference verdict (measured) | Before | Now |
> | --- | --- | --- | --- |
> | `next: { default: end }`, a condition's `goto: end`, no step `end` | refused, "step_id (end) … not found" | valid | `step_not_found` |
> | the same, with a step named `end` | saves; `end` step `unreachable_step` | valid | valid, same warning |
> | `next: end` (scalar), `next: [a]`, `tags: x`, `output: {a: 1}` | refused, cannot decode | valid | `invalid_type` |
> | an unknown key at any struct level (root, step, `next`, `error_strategy`, loop sub-step, mock step, query definition, trigger, …) | refused, "field X not found in type T" | valid | `unknown_yaml_key` |
> | the same key with a null value | refused | valid | `unknown_yaml_key` |
> | a mock `delay` of `0.0`, `00`, `0x0`, `.0`, `-0.0`, `0.`, `0o0`, `0_0` | refused (no unit) | valid | `mock_delay_invalid` |
> | a mock `delay` of `0`, `+0`, `-0`, `"0"` | saves | valid | valid |
> | `throttle.delay` / `batch_delay` / `error_strategy.max_delay` of `100`, `1.5`, `0.0` | refused | valid (numbers skipped) | `invalid_duration` |
> | a timer trigger `interval: 0` | saves | `orchestrator_timer_no_interval` | valid |
> | a step id written as a number (`1:`) | saves | `invalid_type` | valid |
>
> - **`end`:** the existence check now uses the save door's sentinels (spec `nextMarkers`: `null`,
>   `orchestrator`); reachability and cycles keep `end` as terminal (spec
>   `reachabilityTerminalMarkers`), as the reference's walks do. Divergence #8 is closed. It was
>   hiding a real problem: 15 shared fixtures called valid routed to `end`, and the reference refused
>   all 15. They now say `'null'`.
> - **Unknown keys and value kinds:** `validate.unknownkeys.go`, driven by `knownKeys` in the spec,
>   which is derived by reflection over the reference's types (see the JS port's `PARITY.md`,
>   "Unknown keys and value kinds", for the derivation and its 771-check verification). Divergence #9
>   is closed. It fires zero times on the 216 bundled flows.
> - **Source spelling:** `ValidateFlow` records the source text of every number and boolean scalar
>   (`collectScalarSources`) and judges a Go-`string` duration field by it. Divergence #15 is
>   narrowed to `ValidateFlowObject`.
> - **Fixed here: a mapping with a non-string key.** yaml.v3 decodes `steps: {1: …}` into
>   `map[any]any`, which every validator read as "not a mapping", so a numeric step id was refused.
>   `ParseFlow` and `ValidateFlowObject` now normalise such keys to strings, as the reference's typed
>   decode does (without mutating a caller's document).
>
> Bundled corpus (216 files): with `StrictRegistries` the verdict matches the reference on all 216;
> `unreachable_step` 25 = 25 and `potential_infinite_loop` 1 = 1.

> **v0.4.0 (2026-09-25) — the JS port caught up, and one false positive here.** The five
> reference save-door refusals this library carried first (below) are ported in the JS port's
> **0.13.0** ([PR #18](https://github.com/itsatony/aigentflow-flow-validator-js/pull/18)), with ten
> new conformance fixtures, copied here byte-for-byte. The spec is unchanged (`v2.738.0`). Until
> that PR merges, the parity harness must run against its branch
> (`parity/go-only-save-door-rules`), because `main` there does not yet carry the fixtures.
>
> | Code | Reference rule |
> | --- | --- |
> | `reserved_step_id_orchestrator` | a top-level step may not be called `orchestrator` (v2.484.0) |
> | `reserved_step_id_flow_data` | a top-level step id may not name engine state, reserved as a `data:` key is (v2.940.0) |
> | `tool_discovery_invalid` | `tool_discovery` on the flow, the orchestrator or a step `query` must be `eager`, `lazy` or `off` (empty and templated values are skipped) |
> | `mock_delay_invalid` | a `mock_scenarios` step `delay` must be a Go duration (`100` is refused, `100ms` is not; see divergence #15) |
> | `output_param_empty` | an `output:` entry may not be the empty string (a YAML null entry saves) |
> | `campaign_no_child_flows`, `campaign_child_flow_no_id` | `campaign.child_flows` must be non-empty and each entry needs `flow_id` or `flow_name` |
>
> **Fixed here: null `child_flows` entries.** The reference decodes `child_flows` into a typed
> slice, and yaml.v3 drops null list entries while doing so. This library decodes into untyped
> values, which keep the nil, and v0.3.0 judged a null entry as a non-mapping. Measured on the
> reference's strict save parser (`NewStrictFlowParser().ParseFromYAMLBytes`, then
> `ValidateFlowWithDetails`):
>
> | `campaign.child_flows` | reference | v0.3.0 | v0.4.0 |
> | --- | --- | --- | --- |
> | `[{flow_name: c}, ~]` (either order) | saves, 1 entry | `invalid_type` | valid |
> | `[~]`, `[~, ~]`, a lone bare `-` | `campaign_no_child_flows` | `invalid_type` | `campaign_no_child_flows` |
> | `[{flow_name: c}, foo]` | refused (cannot decode `foo`) | `invalid_type` | `invalid_type` |
>
> A finding's index is the entry's position in the YAML list, as in the JS port. The reference's
> own message counts only the non-null entries; messages are not part of the contract.
>
> **`max_credits_per_child: 1.5` — both ports now agree.** The reference decodes it into an `int64`
> field, which truncates, and saves the flow. This library has always accepted it; the JS port
> refused any non-integer as `invalid_type` and stops doing so in 0.13.0. The new shared fixture
> `valid-campaign-decoded-shapes.yaml` pins it on both sides.

## The comparison contract

**Error `code` + the `valid` verdict.** Never message wording. `Message`, `Context`, and
`Suggestion` are for humans and may differ freely between implementations; `Code` is what a consumer
branches on, so it is the thing held stable.

`Valid` is false ⇔ `Errors` is non-empty. Warnings never affect it, in either implementation.

## How the two are kept in step

Three mechanisms, in increasing strength. All three live in `parity_test.go` and skip cleanly when
the JS checkout is absent, so CI on a bare clone passes — but they fail loudly when it is present and
the two disagree, which is the only way a one-sided change gets caught.

1. **`TestParitySpecIsByteIdenticalUpstream`** — `spec/aigentflow-spec.json` must be byte-identical
   to the JS repo's `src/spec/aigentflow-spec.json`. This is why the enum surface is **embedded via
   `go:embed` and never transcribed into Go constants**: an upstream enum bump stays a one-file copy
   that the conformance suite immediately re-verifies, instead of 51 hand-edited string literals
   nobody re-reads.
2. **`TestParityFixtureSetIsIdentical`** — the conformance corpus (`testdata/conformance/`) must
   match the JS repo's `test/conformance/fixtures/` by name *and* by bytes. A fixture edited on one
   side only would let the two suites be self-consistently green about different documents.
3. **`TestParityVerdictsMatchTheJSImplementation`** — runs the JS CLI over every shared fixture and
   diffs the code sets. Error codes must match **exactly**; JS warnings must all be present here
   (not vice versa — see the intended divergences below).

Mechanism 3 depends on a **fresh** JS build. The harness reads the built CLI's own reported schema
version and skips with an explanatory message when it trails this library's, because a stale
`dist/` would otherwise surface as parity drift. `make parity-check` rebuilds first for that reason.

## Intended divergences

These are deliberate and are *not* parity failures. Each states its direction, because the
conformance harness's subset assertions only tolerate one direction.

### 1. Template syntax: this implementation is exact where JS approximates

The JS port hand-rolls a lexer (`src/template/gotmpl-syntax.ts`) and says so plainly: "NOT a renderer
and NOT a full parser… deliberate bias against false positives". JavaScript has no Go template
parser, so it cannot do better.

Go does: this library calls `text/template.Parse` — the *same parser the AIgentFlow engine uses* —
with every one of the allow-listed template functions registered as a no-op stub. Delimiters,
quoting, comments, `if`/`range`/`with`/`block`/`define` nesting, `else` placement, and empty actions
are therefore judged exactly rather than approximately.

**Direction: Go ⊇ JS on `template_syntax_error`.** Go may reject a pipeline the JS lexer waves
through; it will not accept one JS rejects. The verdict harness asserts error-code *equality* on the
shared fixtures (which both implementations agree on today) and warning *containment*; a future
fixture where Go is legitimately stricter must be added to both repos, with the JS side's expectation
recorded as a known gap in *its* `PARITY.md`.

Unknown function names are discovered by registering a stub and re-parsing in a bounded loop, so an
unknown function never masks the rest of a document's syntax errors — a single-pass parse would stop
at the first unrecognised name.

### 2. `pattern` compilation: RE2, not the JS regex engine

`input_schema[].pattern` is compiled with Go's `regexp` (RE2), which is what the engine uses. The JS
port compiles with the JS regex engine. A pattern valid in one and not the other diverges; **this
side is authoritative**, since it matches the runtime.

### 3. Durations: `time.ParseDuration`, not a hand-rolled scanner

The JS port reimplements Go's duration grammar (including the `µs`/`μs` variants). This library calls
`time.ParseDuration` directly, so the check is exact. No known behavioural difference; recorded
because it is a different mechanism reaching the same rule.

### 4. Finding ORDER differs

Go map iteration is randomised, so every validator here walks steps and mappings in **sorted key
order**; the JS port walks YAML insertion order. Order is not part of the comparison contract (code
*sets* are), and determinism is worth more than insertion order to a consumer that diffs or caches
verdicts — `TestDeterministicFindingOrder` locks it.

### 5. Source positions are an addition

The JS port positions parse errors only. This library builds a path→position index from the
`yaml.Node` tree and resolves **every** finding to a line and column, falling back to the nearest
existing ancestor for a path that by definition does not exist (a `missing_required_field` names a
key that is absent — landing an author on the enclosing step is right, landing them on line 1 is
useless). Purely additive: no verdict depends on it.

### 6. Not ported: the JS CLI

`src/cli.ts` has no counterpart. The Go consumer is a library.

### 7. Unknown template functions: a warning by default (shared with JS, divergence #4 there)

The reference refuses a template that calls a function its registry does not have, and reports it
as `template_syntax_error`. This library reports it as `template_function_unknown`: a **warning** by
default and an **error** under `StrictRegistries`. The vendored list can lag the live registry (a
real new function must not block a publish), which is the same reason unknown orchestrator tools and
executor schemes warn. At v0.3.0 the vendored list equals the reference's registry exactly.

**Direction: looser than the reference by default.** Measured: 4 of the reference's 216 bundled
flows are refused by the reference for this alone and are valid here without `StrictRegistries`.
v0.2.0 said nothing at all in that case; v0.3.0 at least warns.

### 8. `end` as a next target — CLOSED in v0.5.0 (shared with JS, divergence #2 there)

Both ports used to treat `null`, `end` and `orchestrator` as terminal markers everywhere. The
reference's connectivity check exempts `end`, but its save-door parser (`validateNextLogic`) does
**not**: it refuses `next: { default: end }` because no step is called `end`. Both ports now
follow each half: the existence check uses the save door's set, and reachability and cycles keep
`end` as terminal. The shared fixtures that routed to `end` now route to `'null'`.

**Since v0.6.0 (reference v2.760.0) the second half is gone too:** no reference walk treats `end`
as terminal, so a real step named `end` is reachable and a cycle through it is a cycle. Spec
`reachabilityTerminalMarkers` is now `["null", "orchestrator"]`, the same values as `nextMarkers`;
the two keys stay separate so a future split is a one-value change.

### 9. Unknown keys — CLOSED in v0.5.0 (shared with JS)

The reference's save door parses with `KnownFields(true)`, so any key its types do not declare is
refused, at every depth. `validate.unknownkeys.go` now refuses the same keys (`unknown_yaml_key`)
and the same wrong value kinds (`invalid_type`), from the derived `knownKeys` inventory in the
spec. What stays open is what the reference leaves open: Go maps (author-chosen keys), interfaces
(`any`: a step's `query`, `data`, a mock's `content`), and a processing-operation entry, which has
its own unmarshaller (divergence #12). Scalars are judged for kind only.
Since v0.23.0 the message also names the key most likely meant (the reference's `closeKeys`; see
v0.23.0 above for the two ways its text differs from AIgentFlow's).

### 10. The loop body is walked for every step (shared with JS)

The reference walks the loop body only for steps reachable from `start`. This library walks every
step. All loop-body findings are warnings, so no verdict changes.

### 11. The `fn_` usage scan walks the document (shared with JS, divergence #10 there)

The reference re-serialises its typed `Flow` and scans that, so it sees only declared fields. This
library walks every string leaf of the parsed document. The two agree on every flow the reference
would accept, because anything else is refused by the reference's unknown-key rule, which this
library now reproduces too.

### 12. A malformed processing-operation entry gets no shape verdict (shared with JS, #11 there)

The reference's unmarshaller refuses an entry that is not a one-key map. This library has no typed
unmarshal, so such an entry produces neither `unknown_processing_operation` nor
`unknown_processing_config_key`.

### 13. `human_question_timeout`: the refusal is ported, the log line is not (shared with JS, #12 there) — CLOSED in v0.19.0

The orchestrator, and its `human_question_timeout`, were removed in AIgentFlow v2.838.0; the block
is refused whole and nothing in it is judged. Historical text: the reference also logs (not a validation warning) when the timeout exceeds its orchestrator
mission clock. That threshold is a deployment constant this package cannot observe.

### 14. Warnings the reference does not emit

- `unknown_executor_scheme`: the reference never warns on a scheme; it fails at dispatch. The
  bundled `voiceagent://` flow warns here for that reason.
- `unknown_data_type` on a top-level `query` type such as `bool` (shared with JS). Nine bundled
  flows carry it.
- `step_max_duration_ignored` on a boolean `max_duration` (`true`): the reference warns too (it
  decodes the boolean as the text "true"); the JS port ignores booleans.
- The reference's runtime template field-resolution warnings (`template_missing_field`,
  `condition_not_boolean`) and `compliance_catalog_missing` are not produced here (scope).
- `model_refused_at_region` (AIgentFlow v2.999.0): the reference warns at save when its platform
  data-residency rule refuses a literal `ai://` step where it stands, naming the region that passes.
  It needs the provider catalogue and the reference's residency rule, so it is not produced here
  (scope, like `compliance_catalog_missing`).
- `max_tokens_below_model_minimum` (AIgentFlow v2.1018.0): the reference warns at save when a literal
  `max_tokens` on a literal `ai://` model (or a failover entry) is below the minimum that model's
  catalogue row accepts. It needs the provider catalogue, so it is not produced here (scope, like
  `model_refused_at_region`).
- `max_tokens_small_for_reasoning` (AIgentFlow v2.1025.0): the reference warns at save when a model
  that reasons without being asked gets a literal `max_tokens` below 4000, because the reasoning can
  use all of it. Whether a model reasons unasked is a catalogue fact, so it is not produced here
  (scope, like `max_tokens_below_model_minimum`).
- `aiv_agent_foreign_unpinned` (AIgentFlow v2.1019.0, ERROR): the reference's validate door and
  Studio editor refuse a step that would start a Nexus agent turn with another organization's agent
  (an `aiv://` agent that declares tools, MCP, skills or resources, or a `nexus://agent/run` step
  naming `@org/name`) without an exact pinned release, from a publisher the deployment does not trust.
  It needs a registry read as the caller and the deployment's trusted-publisher list, so it is not
  produced here (scope, like `aiv_agent_lists_tools`); the reference's run refuses such a step.
- `aiv_agent_default_mosaic` (AIgentFlow v2.1027.0, WARNING): the reference's validate door and Studio
  editor say what a run does with an `aiv://` agent whose definition names a default mosaic. It needs
  a registry read as the caller and the deployment's configuration, so it is not produced here
  (scope, like `aiv_agent_foreign_unpinned`).
- `output_schema_field_never_stored` (AIgentFlow v2.1029.0, WARNING): the reference names an
  `output_schema` field its step never stores, e.g. `category` on an `ai://…/chat` step, whose
  structured answer is under `content`. Which fields a step stores comes from the engine's own result
  builders, which this package does not carry, so it is not produced here. The fixtures
  `examples-valid-checkpoints` and `valid-wait-eval-schema-gate` carry the finding in the reference.
- `model_removed` and `model_retiring` (AIgentFlow v2.1044.0, WARNING): the reference names a literal
  `ai://` model (or a failover entry) that its provider shut down, that is no longer offered or that
  ends on a published date, and suggests a replacement the step can call. Which models exist and until
  when are provider-catalogue facts, so they are not produced here (scope, like
  `model_refused_at_region`).
- Plugin pre-validation: the reference's save door also runs a check each executor plugin may
  register (today only `script://`, which compiles its script). It depends on the plugin registry
  and is out of scope; no bundled flow trips it.

### 15. A number in a duration field without source text is judged by its parsed value (shared with JS, #13 there) — NARROWED in v0.5.0 and v0.5.1

**Since v0.5.0 this applies to `ValidateFlowObject` and to a value reached through a YAML alias
only.** `ValidateFlow` records the source spelling of every number, boolean and (since v0.5.1)
timestamp scalar and judges the mock `delay`, `throttle.delay`, `throttle.batch_delay`,
`error_strategy.max_delay`, a timer `interval` and `tool_discovery` by it, exactly as the
reference's `string` fields receive them. **Since v0.5.1 the same holds for every Go-`string`
field** — step references, enums, names — and for mapping keys. The rest of this section describes
the remaining case; under `ValidateFlowObject` a step reference and a numeric key are both rendered
from the decoded value, so they still agree for every ordinary spelling (`2`, `true`), and differ
from the reference only for spellings whose text the decode lost (`1e3`, `0x1F`).

yaml.v3 fills the reference's `string` field with the scalar's **source text**; this library decodes
into untyped values and only has the parsed number. They agree on every number except those that
parse to zero without being written `0`, `+0` or `-0`: `delay: 0.0`, `00` and `0x0` are refused by
the reference (no unit) and accepted here. Measured on the reference's strict save parser: `0`,
`+0`, `-0` save; `0.0`, `00`, `0x0`, `100` are refused. Every other number is refused on both sides,
because no number's text carries a unit.

**Direction: looser than the reference.** The fix an author needs is the one the refusal already
gives: write a unit. A campaign `flow_id` / `flow_name` also uses the parsed value, where it cannot
change a verdict (no number spelling is empty or a template).

### 16. `.exons` documents: the engine's judgement needs the engine (v0.6.0) — CLOSED in v0.19.0

Since v0.19.0 no rule judges an `.exons` document (the orchestrator's was the last one a flow could
carry), so there is nothing left for the engine to decide and the verdict is the same with and
without `exonsinspect` (pinned by its `TestTheEngineChangesNoVerdict`). Historical text:

The reference judges an inline `.exons` document with go-exons: whether it parses (grammar,
frontmatter decode and the spec's own validation), and whether every tag can render. This module
has no `.exons` template engine and must not grow one, because a second implementation of that
grammar is a second opinion about it.

- **With `Options.Exons: exonsinspect.New()`** the verdict is the reference's: 371 of 371 on the
  differential corpus.
- **With the built-in reader** (`Options.Exons` nil) the frontmatter is read the way the engine
  extracts and decodes it, so `orchestrator_exons_parse_failed` (no spec, an unclosed frontmatter,
  the retired config block), `orchestrator_exons_no_provider`, `exons_resources_unhonoured` and
  `orchestrator_tool_withheld` are the reference's. What it cannot see: a document that does not
  parse for any other reason (including a spec the engine's own validation refuses, such as a
  missing `description`), a tag that cannot render (`exons_attributes`, on the
  orchestrator), and a frontmatter containing a tag (the engine executes it before decoding, so it
  is not read at all).

**Direction: looser than the reference without the engine; identical with it.** Never stricter:
the built-in reader refuses only where the engine refuses as well (pinned by the 15-shape matrix in
`exonsinspect`). The JS port shares the gap (its divergence "exons body not parsed").

### 17. `input_schema_file_after_parametric` is spelt `INPUT_SCHEMA_FILE_AFTER_PARAMETRIC` by the reference

The reference's save door merges its `input_schema` ordering lint into the verdict with its own
code, which is upper case, at field `doc`. Both ports have always reported it as
`input_schema_file_after_parametric` at the offending field (`input_schema.fields[N]`). A warning
only; renaming a published code would break every consumer that branches on it, so it stays.

### 18. `unresolvable_data_path`: not ported (reference-only error)

The reference refuses a `.data.<step>.<field>` template reference to a field that `<step>`'s
`output_schema` does not declare (`unresolvable_data_path`). Judging it means resolving template
field references against the step graph, the same runtime field-resolution this validator
deliberately does not model for templates, so a document carrying only this defect is **valid here
and refused by the reference**. Looser only, never stricter: a consumer that admits on this
package's verdict may accept a flow the reference will refuse at save. `validate.outputschema.go`
names this entry.

### 19. `credential_endpoint_unpaired`: what the static rule cannot see (v0.6.2, shared with JS)

The reference's save-time rule is itself static, and it is ported exactly. What it predicts is a
**run-time** refusal that reads things no document carries: the VALUES of the server's environment
variables (whether `${AIGENTFLOW_…}` is set, and whether a literal endpoint happens to equal the
deployment's configured one), the credential resolver's output (which stored credential a step is
given, and that credential's own base URL), the service configuration an executor fills, and
whether a client attaches the deployment's service-to-service credential. Neither the reference's
save-time rule nor this library reads any of them; the run time is the control.

- **Direction: identical to the reference's warning.** The warning is a subset of the run-time
  refusals (a flow that saves without it can still be refused at run time, e.g. an org holding no
  key for a literal endpoint the run supplies no key for).
- **The default endpoints of the two rows the rule never reads are not carried.** `getmd://`
  (implicit credential, never judged) and `nexus://` (the ai:// shape, which consults no default)
  have deployment-internal defaults in the reference; their rows carry `defaultEndpoints: []`.
  Verdict-neutral: no static path reads them.
- **A `credentials:` mapping with a non-string key (looser).** The reference decodes a step query
  into Go `any`, where yaml.v3 gives a mapping with any non-string key the type `map[any]any`, and
  its nexus own-key check asserts `map[string]any`, so `credentials: {1: x}` is no key there and
  the endpoint warns. This library stringifies every mapping key at parse (v0.5.0), so the same
  mapping is a key of the step's own and nothing warns. Looser only, on a shape no credentials map
  AIgentFlow resolves can take.
- **A document the reference refuses at its parse** reports this warning here beside the
  refusing error (as every rule does, PARITY.md "The differential"); the reference stops first.

### 20. `example_ref_blocked_host`: reference-only (v0.7.0)

The reference additionally refuses an `https` reference whose host is a literal private, loopback,
link-local or metadata address, or a name with an internal suffix (`.internal`, `.local`,
`.localhost`), as `example_ref_blocked_host`. This library does not carry it: a literal-IP table in
each implementation is one more copy of the guard the reference's runtime fetcher already applies, and
the fetch itself (the actual control) never happens here. The spec's `examples.codes` lists the code so
the severity map is complete; this library never raises it, and `TestExamplesCodesMatchTheSpecBothWays`
holds that. Looser only: a document with such a host passes here and is refused by the reference's host
application, which refuses the union of both verdicts.

### 21. The example input check is NARROWED (v0.7.0)

The reference judges an example's inline `input` with its full runtime input-schema walker. This
library has no value validator, so it judges only:

- an **unknown field** (against `input_schema`, or against the declared `query` keys when there is no
  `input_schema`);
- a **required field that is missing**, honouring `visible_when`, and skipping a `secret`-typed field
  (a required secret nobody may supply at save is not an error);
- a **value of the wrong KIND**: `string`/`multiline`/`secret`/`enum`/`date` take a string, `number` a
  number, `bool` a boolean, `array_of_strings` a list of strings, `file` a mapping of only
  `url`/`sha256`/`media_type`/`note` (anything else is `example_file_input_needs_ref`);
- **enum membership**.

It does NOT judge `min_length`/`max_length`, `min`/`max`, `pattern`, `min_items`/`max_items` or the
date format (`2026-02-30` passes). An unquoted YAML date decodes to a timestamp and is normalised to the
string a live run receives before it is judged. The same narrowed check runs on a variant's patched
input (`example_variant_input_invalid`). Rule of thumb: this library may be weaker than the reference,
never stricter, and a consumer that needs the reference's full verdict gets it by also running the
reference (the union of both). The reference's cap on the number of input keys is not judged either.
The block-size limit is measured on the document with struct-level empties omitted (the reference
measures its typed structs), so a document within a few bytes of the limit may pass here and fail there.

### 22. Example messages

Finding wording is not part of the parity contract (compare on `code`), and the examples messages are
kept identical to the reference's wherever the text does not depend on a Go-only detail. Where a
message is composed from the walker's own state the text can still differ between the three
implementations; the manifest in `testdata/conformance/examples-cases.json` carries the exact text this
library produces for the fixtures that pin one.

### 23. The JS port does not judge a field matcher's `matches` syntax (shared with JS, #21 there)

This library compiles an example field matcher's `matches` pattern with RE2, as the reference does,
and refuses a syntax error (`example_field_matcher_invalid`). The JS port judges that pattern by length
only, because RE2 and a JavaScript `RegExp` disagree about what is valid and a compile check there
could refuse what the reference accepts. So on `examples-invalid-example-matcher-bad-regex.yaml` this
library is invalid and the JS port is valid. `TestParityVerdictsMatchTheJSImplementation` excuses
exactly that code on exactly that fixture (`jsLooserFixtures`); everything else on it must agree.

### 24. `unknown_function_operation`: the reference tolerates it on its LOAD door (v0.13.0)

The reference enforces this with `validateFunctionOperationKnown` (`aigentflow/aigentflow.parser.go`)
and applies it **retroactively-tolerantly** on its load door: a stored flow that predates the rule
still loads (it simply fails at the step, as before), while its save doors refuse. This library is a
save-door-style validator, so it errors unconditionally; a consumer that revalidates stored flows
should decide for itself whether to treat the code as blocking, as it does for the other
save-time-only codes. The built-in set is a hand copy (see the v0.13.0 note above).

## The differential

The reference is closed source, so the differential runs in two halves. On the reference's side a
program runs its save-door verdict (the strict parse, then `ValidateFlowWithDetails`, with the
plugin pre-validation hook registered) over a corpus and writes one JSON file:
`{absolute path: {valid, parse_refusal, message, errors: [{code, field}], warnings: [...]}}`. Here,
`make differential AIF_REFERENCE_VERDICTS=/path/to/that.json` runs
`exonsinspect/differential_test.go`, which validates each file twice (with `exonsinspect` and with
the built-in reader, both under `StrictRegistries`) and fails on any divergence outside #14, #16,
#17 and #18. Where the reference refused at its parse (`parse_refusal`), only the verdict is compared,
because such a refusal carries no rule code. The test skips when the variable is unset, and fails on
a one-sided corpus.

## Not ported (owed)

- The numeric-spelling gap for `ValidateFlowObject` (divergence #15), which has no source text to
  recover.

## Enum surfaces carried but not yet consumed

The vendored spec includes values no static rule reads yet: `parallelResolutions`,
`inputSchema.datePattern`, `inputSchema.maxInputKeyCount`, `inputSchema.maxStringInputLength`, and
`evalJudgeUrl`. (`templateActionOpen` is mirrored by the `templateOpenDelim` constant.) They are unused in the JS implementation too — the reference validates them at
runtime, not statically. They stay in the embedded document so it remains byte-identical upstream;
**do not prune them**, that would break mechanism 1.

## Discipline for a schema bump

When AIgentFlow's flow schema changes:

1. Land it upstream in the JS repo first (its `PARITY.md` §"Discipline" governs that side), including
   the new enum values and any new conformance fixture.
2. `cp <js-repo>/src/spec/aigentflow-spec.json spec/aigentflow-spec.json` — never hand-edit either copy.
3. `cp <js-repo>/test/conformance/fixtures/*.yaml testdata/conformance/` and add the matching case to
   `conformanceCases`. `TestConformanceFixturesAreAllCovered` fails if you forget the case, so a copied
   fixture cannot sit unasserted.
4. Port the new rule, with its `code` constant added to `keys.go`. A new or renamed field in any
   flow type arrives as a `knownKeys` change in the copied spec; nothing to port for it here.
5. `make ci && make parity-check`, and `make differential` against a fresh reference verdict file.
   **A tag requires `make parity-check` to exit 0 with the cross-language tests RUN, not skipped:**
   its output must show `--- PASS` for `TestParitySpecIsByteIdenticalUpstream`,
   `TestParityFixtureSetIsIdentical` and `TestParityVerdictsMatchTheJSImplementation` (a missing or
   stale JS checkout makes them SKIP, which proves nothing).
6. Note the version and the ported rule at the top of this file's tracked-version line.

## Consumers that BLOCK on a verdict

If you are using this as an admission gate (aigentverse does), two obligations follow from the
pinned-schema model:

- **Surface `Result.SpecVersion`** on every rejection. See README.
- **Keep `StrictRegistries` off.** The registry-lag warnings exist precisely so a real-but-newer
  executor scheme, template function, or orchestrator tool cannot block a publish.
- **Pass `Options.Exons: exonsinspect.New()`** when the gate predicts what AIgentFlow will save.
  Without it a flow whose `.exons` document AIgentFlow's engine refuses passes the gate
  (divergence #16).

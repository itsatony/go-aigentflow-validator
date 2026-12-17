package aifvalidate

import (
	"os"
	"path/filepath"
	"testing"
)

// v0.39.0 (AIgentFlow v2.1016.0): atlas_agent_no_capabilities is retired. A
// nexus://agent/run step without `capabilities` runs with the agent's own tools
// (as in chat), `capabilities: []` means no tools, and a non-empty list adds to
// the agent's own; none of the three is warned. A templated list is still
// refused (atlas_capabilities_not_literal), unchanged.
func TestV0390AtlasAgentCapabilitiesAreNeverWarned(t *testing.T) {
	noWarning := func(t *testing.T, name, src string) {
		t.Helper()
		res := ValidateFlow(src, Options{})
		if !res.Valid {
			t.Fatalf("%s: want valid, got errors %+v", name, res.Errors)
		}
		for _, w := range res.Warnings {
			if w.Code == codeAtlasAgentNoCapabilities {
				t.Errorf("%s: the retired %s came back: %+v", name, codeAtlasAgentNoCapabilities, w)
			}
		}
	}

	for _, file := range []string{
		"valid-atlas-agent-no-capabilities.yaml",
		"valid-atlas-agent-no-capabilities-loop-substep.yaml",
		"valid-atlas-agent-capabilities-empty.yaml",
		"valid-atlas-agent-capabilities-listed.yaml",
	} {
		b, err := os.ReadFile(filepath.Join(fixtureDir, file))
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		noWarning(t, file, string(b))
	}

	flowOn := func(executor, line string) string {
		return "aigentflow_version: '2.0.0'\nname: x\nversion: '1.0.0'\nstart: s\nsteps:\n  s:\n    executor: " + executor + "\n    query:\n      agent: '@acme/reporter'\n      prompt: Go.\n" + line + "    next:\n      default: 'null'\noutput:\n  - done\n"
	}
	flow := func(line string) string { return flowOn("nexus://agent/run", line) }
	for name, line := range map[string]string{
		"absent":           "",
		"null":             "      capabilities:\n",
		"empty":            "      capabilities: []\n",
		"non-empty":        "      capabilities: [\"conduit_call_tool\", \"retrievr_search\"]\n",
		"non-empty-nested": "      capabilities:\n        - conduit_call_tool\n",
	} {
		noWarning(t, name, flow(line))
	}
	noWarning(t, "atlas-spelling-absent", flowOn("atlas://agent/run", ""))

	// The literal-capabilities rule is untouched: a templated entry is refused.
	res := ValidateFlow(flow("      capabilities: [\"{{ .query.tool }}\"]\n"), Options{})
	if res.Valid {
		t.Fatalf("a templated capabilities entry must still be refused")
	}
	found := false
	for _, e := range res.Errors {
		if e.Code == "atlas_capabilities_not_literal" {
			found = true
		}
	}
	if !found {
		t.Errorf("want atlas_capabilities_not_literal, got %+v", res.Errors)
	}
}

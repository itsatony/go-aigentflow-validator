package aifvalidate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v0.38.0 (AIgentFlow v2.1015.0): an agent run with no `capabilities` (absent or
// null) is warned atlas_agent_no_capabilities with the reference's field,
// message and advice; `capabilities: []`, a listed set and a capability step are
// silent, and the verdict never changes.
func TestV0380AtlasAgentNoCapabilities(t *testing.T) {
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(fixtureDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		return string(b)
	}
	cases := []struct{ file, field, stepID, quoted string }{
		{"warn-atlas-agent-no-capabilities.yaml", "steps.s", "s", `"s"`},
		{"warn-atlas-agent-no-capabilities-loop-substep.yaml", "steps.spin.loop.steps[0]", "spin.run", `"spin.run"`},
	}
	for _, c := range cases {
		res := ValidateFlow(read(c.file), Options{})
		if !res.Valid {
			t.Fatalf("%s: a warning must not change the verdict: %+v", c.file, res.Errors)
		}
		var got []Issue
		for _, w := range res.Warnings {
			if w.Code == codeAtlasAgentNoCapabilities {
				got = append(got, w)
			}
		}
		if len(got) != 1 {
			t.Fatalf("%s: want one %s, got %+v", c.file, codeAtlasAgentNoCapabilities, res.Warnings)
		}
		w := got[0]
		wantMsg := "step " + c.quoted + " runs a Nexus agent and lists no `capabilities`, so the agent gets NO tools in this run"
		if w.Field != c.field || w.StepID != c.stepID || !strings.HasPrefix(w.Message, wantMsg) || w.Severity != SeverityWarning {
			t.Errorf("%s: got %+v", c.file, w)
		}
		if !strings.Contains(w.Suggestion, `capabilities: ["conduit_call_tool", "conduit_list_tools"]`) ||
			!strings.Contains(w.Suggestion, "capabilities: []") {
			t.Errorf("%s: the suggestion must name the literal fix, got %q", c.file, w.Suggestion)
		}
	}

	silent := map[string]string{
		"listed":   "capabilities: [\"conduit_call_tool\"]",
		"empty":    "capabilities: []",
		"template": "capabilities: [\"{{ .query.tool }}\"]",
	}
	for name, line := range silent {
		src := "aigentflow_version: '2.0.0'\nname: x\nversion: '1.0.0'\nstart: s\nsteps:\n  s:\n    executor: nexus://agent/run\n    query:\n      agent: '@acme/reporter'\n      prompt: Go.\n      " + line + "\n    next:\n      default: 'null'\noutput:\n  - done\n"
		for _, w := range ValidateFlow(src, Options{}).Warnings {
			if w.Code == codeAtlasAgentNoCapabilities {
				t.Errorf("%s: must be silent, got %+v", name, w)
			}
		}
	}
	for _, exec := range []string{"nexus://capability/calc_evaluate", "nexus://agent/foo", "{{ .query.exec }}"} {
		src := "aigentflow_version: '2.0.0'\nname: x\nversion: '1.0.0'\nstart: s\nsteps:\n  s:\n    executor: '" + exec + "'\n    query:\n      agent: '@acme/reporter'\n      prompt: Go.\n    next:\n      default: 'null'\noutput:\n  - done\n"
		for _, w := range ValidateFlow(src, Options{}).Warnings {
			if w.Code == codeAtlasAgentNoCapabilities {
				t.Errorf("%s: must be silent, got %+v", exec, w)
			}
		}
	}
}

package aifvalidate

import (
	"strings"
	"testing"
)

// v0.37.0 (AIgentFlow v2.982.0): a step on e2b:// is refused as
// executor_excluded with the reference's message, field and advice, and a stored
// flow keeps loading (the finding becomes a warning on stored bytes).
func TestV0370E2BIsExcluded(t *testing.T) {
	cases := []struct{ file, field, message string }{
		{"invalid-executor-excluded-e2b.yaml", "steps.run", `step "run" uses e2b://, which this platform may no longer call`},
		{"invalid-executor-excluded-e2b-loop-substep-case.yaml", "steps.l.loop.steps[0]", `step "l.exec" uses e2b://, which this platform may no longer call`},
	}
	for _, c := range cases {
		res := ValidateFlow(v0330Read(t, c.file), Options{})
		var got []Issue
		for _, e := range res.Errors {
			if e.Code == codeExecutorExcluded {
				got = append(got, e)
			}
		}
		if len(got) != 1 {
			t.Fatalf("%s: want one %s, got %+v", c.file, codeExecutorExcluded, res.Errors)
		}
		if got[0].Field != c.field || got[0].Message != c.message {
			t.Errorf("%s: got field %q message %q", c.file, got[0].Field, got[0].Message)
		}
		if !strings.Contains(got[0].Suggestion, "nexus://agent/run") || !strings.Contains(got[0].Suggestion, "script://run/starlark") {
			t.Errorf("%s: the suggestion must name the replacements, got %q", c.file, got[0].Suggestion)
		}
	}

	stored := ValidateFlow(v0330Read(t, "invalid-executor-excluded-e2b.yaml"), Options{StoredBytes: true})
	for _, e := range stored.Errors {
		if e.Code == codeExecutorExcluded {
			t.Fatalf("a stored flow on e2b:// must load: %+v", e)
		}
	}
}

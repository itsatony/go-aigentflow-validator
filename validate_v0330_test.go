package aifvalidate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v0.33.0 (AIgentFlow v2.967.0): a step on here:// is refused as
// executor_excluded with the reference's message, field and TomTom advice, and a
// stored flow keeps loading (the finding becomes a warning on stored bytes).

func v0330Read(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestV0330ExcludedExecutorFinding(t *testing.T) {
	cases := []struct{ file, field, message string }{
		{"invalid-executor-excluded-here.yaml", "steps.locate", `step "locate" uses here://, which this platform may no longer call`},
		{"invalid-executor-excluded-loop-substep-case.yaml", "steps.l.loop.steps[0]", `step "l.route" uses here://, which this platform may no longer call`},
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
		if !strings.Contains(got[0].Suggestion, "TomTom") || !strings.Contains(got[0].Suggestion, "nexus://capability") {
			t.Errorf("%s: the suggestion must name the replacement, got %q", c.file, got[0].Suggestion)
		}
	}
}

func TestV0330ExcludedExecutorIsToleratedOnStoredBytes(t *testing.T) {
	res := ValidateFlow(v0330Read(t, "invalid-executor-excluded-here.yaml"), Options{StoredBytes: true})
	for _, e := range res.Errors {
		if e.Code == codeExecutorExcluded {
			t.Fatalf("a stored flow on here:// must load: %+v", e)
		}
	}
	found := false
	for _, w := range res.Warnings {
		found = found || w.Code == codeExecutorExcluded
	}
	if !found {
		t.Fatal("on stored bytes the finding is kept as a warning")
	}
}

// A templated executor is not judged: what it renders to is refused at run start.
func TestV0330ATemplatedExecutorIsNotJudged(t *testing.T) {
	src := "aigentflow_version: '2.0.0'\nname: t\nversion: '1.0.0'\nstart: s\nsteps:\n  s:\n    executor: '{{ .query.scheme }}://maps/geocode'\n    query:\n      q: Berlin\n    next:\n      default: 'null'\n"
	for _, e := range ValidateFlow(src, Options{}).Errors {
		if e.Code == codeExecutorExcluded {
			t.Fatalf("templated executor judged: %+v", e)
		}
	}
}

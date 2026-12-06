package aifvalidate

import "testing"

// v0.34.0 (AIgentFlow v2.971.0): every parallel branch that parks by
// construction draws one parallel_branch_parks, in list order, addressed to the
// parent's member slot; the reference's message and advice.
func TestV0340ParallelBranchParks(t *testing.T) {
	res := ValidateFlow(v0330Read(t, "invalid-parallel-branch-parks.yaml"), Options{})
	var got []Issue
	for _, e := range res.Errors {
		if e.Code == codeParallelBranchParks {
			got = append(got, e)
		}
	}
	want := []struct{ field, member string }{
		{"steps.fan.next.parallel.steps[1]", "approve"},
		{"steps.fan.next.parallel.steps[2]", "confirm"},
		{"steps.fan.next.parallel.steps[3]", "pause"},
		{"steps.fan.next.parallel.steps[4]", "callback"},
	}
	if len(got) != len(want) {
		t.Fatalf("want %d findings, got %+v", len(want), got)
	}
	for i, w := range want {
		if got[i].Field != w.field || got[i].StepID != "fan" {
			t.Errorf("finding %d: got field %q step %q", i, got[i].Field, got[i].StepID)
		}
		msg := `step "` + w.member + `" waits for a person or an external answer, but it runs as a parallel branch of "fan"; a parallel fan-out cannot wait for it`
		if got[i].Message != msg {
			t.Errorf("finding %d: message %q", i, got[i].Message)
		}
		if got[i].Suggestion != spec.ParallelBranchParks.Suggestion {
			t.Errorf("finding %d: suggestion %q", i, got[i].Suggestion)
		}
	}
	stored := ValidateFlow(v0330Read(t, "invalid-parallel-branch-parks.yaml"), Options{StoredBytes: true})
	for _, e := range stored.Errors {
		if e.Code == codeParallelBranchParks {
			t.Fatalf("a stored flow must load: %+v", e)
		}
	}
}

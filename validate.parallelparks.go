package aifvalidate

import (
	"fmt"
	"slices"
	"strings"
)

// checkParallelBranchParks refuses a parallel branch whose executor parks by
// construction (parallel_branch_parks, ERROR; reference:
// validateParallelBranchParks, AIgentFlow v2.971.0). A fan-out cannot wait for
// a person or an external answer; the reference refuses such a branch when the
// fan-out is reached, and at save. A templated executor is not judged.
func checkParallelBranchParks(steps doc, member, field, parentID string, iss *issues) {
	step, ok := asRecord(steps[member])
	if !ok {
		return
	}
	executor, _ := getString(step, keyExecutor)
	if executor == "" || strings.Contains(executor, templateOpenDelim) || !executorParksByConstruction(executor) {
		return
	}
	cfg := spec.ParallelBranchParks
	iss.error(Issue{
		Field: field, Code: cfg.Code, StepID: parentID,
		Message:    fmt.Sprintf(cfg.MessageFormat, member, parentID),
		Suggestion: cfg.Suggestion,
	})
}

// executorParksByConstruction mirrors the reference's predicate of the same
// name: the executors that always wait for a person or an external answer.
func executorParksByConstruction(executor string) bool {
	cfg := spec.ParallelBranchParks
	if rest, human := strings.CutPrefix(executor, cfg.HumanPrefix); human {
		if rest == "" {
			return false
		}
		mode, _, _ := strings.Cut(rest, "/")
		return !slices.Contains(cfg.HumanNonParkingModes, mode)
	}
	m := executorURLRe.FindStringSubmatch(executor)
	if len(m) < 4 {
		return false
	}
	scheme, provider, resource := m[1], m[2], m[3]
	switch {
	case slices.Contains(cfg.ParkingSchemes, scheme):
		return true
	case scheme == cfg.AsyncScheme:
		return slices.Contains(cfg.AsyncParkingProviders, provider)
	case scheme == cfg.MessengerScheme:
		op, _, _ := strings.Cut(resource, "/")
		return slices.Contains(cfg.MessengerParkingOperations, op)
	}
	return false
}

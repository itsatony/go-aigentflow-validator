package aifvalidate

import "fmt"

// checkExcludedExecutor refuses a step on a scheme a legal ruling excludes
// (executor_excluded, ERROR; reference: validateExcludedExecutors, AIgentFlow
// v2.967.0: HERE Maps, TomTom is the only maps service). It
// reports whether the step is on such a scheme: the caller then skips the
// scheme-specific rules, so the step is not also an unknown scheme. A templated
// executor is not judged (removedExecutorScheme returns "").
func checkExcludedExecutor(executor, field, stepID, label string, iss *issues) bool {
	cfg := spec.ExcludedExecutors
	advice, excluded := cfg.Schemes[removedExecutorScheme(executor)]
	if !excluded {
		return false
	}
	iss.error(Issue{
		Field: field, Code: cfg.Code, StepID: stepID,
		Message:    fmt.Sprintf(cfg.MessageFormat, label, removedExecutorScheme(executor)),
		Suggestion: advice,
	})
	return true
}

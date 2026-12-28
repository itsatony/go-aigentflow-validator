package aifvalidate

import (
	"fmt"
	"strings"
)

// validateAIStepParams warns on an ai:// step query key that no operation reads
// (ai_step_param_unread; reference: validateAIStepParams, AIgentFlow v2.964.0,
// aigentflow#572). `user_message:`, a top-level `content_parts` and `system:`
// sent nothing to the model for a year while every validator answered "valid".
//
// The known key set is the spec's aiStepParams.knownParams, which the reference
// derives from its executor schema (a reference gate holds this port's spec to
// it). A key is read when it is known, ends in one of readSuffixes
// (`<provider>_api_key`, `<provider>_base_url`), starts with enginePrefix, is a
// server-owned key (refused by its own rule) or a removed agentic parameter
// (refused by its own rule). A messageLevelParams key is read only inside a
// `messages[]` entry, so at the top of the query it is warned with its hint.
// The openOperations (`audio`: its transcription path passes unknown keys to
// the provider) are not judged.
//
// The operation is the executor URL's LAST path segment, as the reference reads
// it, so `ai://{{ .query.provider }}/chat` is judged as chat. A WARNING always:
// a flow that runs today must not start to be refused. Both surfaces the
// reference scans are scanned: a step's `query:` and a loop sub-step's `query:`.
func validateAIStepParams(flow doc, iss *issues) {
	eachStepQuery(flow, iss, aiStepParamIssues)
}

// stepQueryJudge judges one step's query; field renders a key's path.
type stepQueryJudge func(stepID, executor string, query doc, field func(string) string, iss *issues)

// eachStepQuery runs judge over every step's and loop sub-step's `query:`.
func eachStepQuery(flow doc, iss *issues, judge stepQueryJudge) {
	steps := stepsOf(flow)
	for _, stepID := range sortedKeys(steps) {
		step, ok := asRecord(steps[stepID])
		if !ok {
			continue
		}
		executor, _ := getString(step, keyExecutor)
		if query, ok := getRecord(step, keyQuery); ok {
			judge(stepID, executor, query, func(key string) string {
				return fmt.Sprintf(spec.ServerOwnedQueryKeys.StepFieldFormat, stepID, key)
			}, iss)
		}
		for _, sub := range loopSubStepsOf(stepID, step) {
			query, ok := getRecord(sub.raw, keyQuery)
			if !ok {
				continue
			}
			subExecutor, _ := getString(sub.raw, keyExecutor)
			subID, _ := iss.stringOf(sub.raw, keyID, sub.basePath)
			judge(stepID, subExecutor, query, func(key string) string {
				return fmt.Sprintf(spec.ServerOwnedQueryKeys.LoopStepFieldFormat, stepID, subID, key)
			}, iss)
		}
	}
}

func aiStepParamIssues(stepID, executor string, query doc, field func(string) string, iss *issues) {
	scheme, operation, ok := aiStepSchemeOperation(executor)
	if !ok || scheme != spec.AIStepParams.Scheme || operation == "" || aiStepOpenOperations.has(operation) {
		return
	}
	for _, key := range sortedKeys(query) {
		var suggestion string
		if hint, messageLevel := spec.AIStepParams.MessageLevelParams[key]; messageLevel {
			suggestion = hint
		} else if aiStepKeyIsRead(key) {
			continue
		} else if meant, alias := spec.AIStepParams.OperationAliases[operation][key]; alias {
			suggestion = fmt.Sprintf(spec.AIStepParams.AliasSuggestionFormat, meant)
		} else if meant, alias := spec.AIStepParams.Aliases[key]; alias {
			suggestion = fmt.Sprintf(spec.AIStepParams.AliasSuggestionFormat, meant)
		} else {
			suggestion = spec.AIStepParams.GenericSuggestion
		}
		iss.warn(Issue{
			Field: field(key), Code: spec.AIStepParams.Code, StepID: stepID,
			Message:    fmt.Sprintf(spec.AIStepParams.MessageFormat, key, operation),
			Suggestion: suggestion,
		})
	}
}

func aiStepKeyIsRead(key string) bool {
	if aiStepKnownParams.has(key) || serverOwnedQueryKeys.has(key) || removedAIParams.has(key) {
		return true
	}
	if spec.AIStepParams.EnginePrefix != "" && strings.HasPrefix(key, spec.AIStepParams.EnginePrefix) {
		return true
	}
	for _, suffix := range spec.AIStepParams.ReadSuffixes {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	return false
}

// aiStepSchemeOperation splits an executor URL the way the reference does
// (splitExecutorProtocolOperation): the scheme before "://", the operation the
// last "/"-segment of what follows; one segment means no operation.
func aiStepSchemeOperation(executor string) (scheme, operation string, ok bool) {
	head, rest, found := strings.Cut(executor, "://")
	if !found || head == "" || rest == "" {
		return "", "", false
	}
	segments := strings.Split(rest, "/")
	if len(segments) < 2 {
		return head, "", true
	}
	return head, segments[len(segments)-1], true
}

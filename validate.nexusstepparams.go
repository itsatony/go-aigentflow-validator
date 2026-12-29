package aifvalidate

import (
	"fmt"
	"strings"
)

// validateNexusStepParams warns on a nexus://agent/run step query key nothing
// reads (nexus_step_param_unread; reference: validateNexusStepParams, AIgentFlow
// v2.1055.0). The known set is the spec's nexusStepParams.knownParams, which the
// reference derives from its executor schema. A nexus://capability/<ref> step is
// not judged: its query IS the tool's own arguments. A WARNING always; the same
// surfaces as mcp_step_param_unread.
func validateNexusStepParams(flow doc, iss *issues) {
	eachStepQuery(flow, iss, nexusStepParamIssues)
}

func nexusStepParamIssues(stepID, executor string, query doc, field func(string) string, iss *issues) {
	scheme, path, ok := strings.Cut(executor, "://")
	if !ok || !atlasSchemes.has(scheme) || path != spec.AtlasExecutor.ProviderAgent+"/"+spec.AtlasExecutor.AgentResource {
		return
	}
	for _, key := range sortedKeys(query) {
		if nexusStepKnownParams.has(key) || nexusRefusedAgentKeys.has(key) || serverOwnedQueryKeys.has(key) || strings.HasPrefix(key, spec.NexusStepParams.EnginePrefix) || nexusGateReads(key) {
			continue
		}
		suggestion := spec.NexusStepParams.Suggestion
		if hint, hinted := spec.NexusStepParams.Hints[key]; hinted {
			suggestion = hint
		}
		iss.warn(Issue{
			Field: field(key), Code: spec.NexusStepParams.Code, StepID: stepID,
			Message:    fmt.Sprintf(spec.NexusStepParams.MessageFormat, key),
			Suggestion: suggestion,
		})
	}
}

// nexusGateReads reports a key a quality_gate on the step reads from this query
// for its judge: a provider's own key or address (<provider>_api_key).
func nexusGateReads(key string) bool {
	for _, suffix := range spec.NexusStepParams.ReadSuffixes {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	return false
}

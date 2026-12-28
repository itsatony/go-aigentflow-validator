package aifvalidate

import (
	"fmt"
	"strings"
)

// validateMCPStepParams warns on an mcp:// step query key nothing reads
// (mcp_step_param_unread; reference: validateMCPStepParams, AIgentFlow
// v2.1054.0). A tool's own inputs belong under `arguments`; directly under
// `query` they never reach the tool. The known set is the spec's
// mcpStepParams.knownParams, which the reference derives from its executor
// schema. A WARNING always; the same surfaces as ai_step_param_unread.
func validateMCPStepParams(flow doc, iss *issues) {
	eachStepQuery(flow, iss, mcpStepParamIssues)
}

func mcpStepParamIssues(stepID, executor string, query doc, field func(string) string, iss *issues) {
	scheme, _, ok := aiStepSchemeOperation(executor)
	if !ok || scheme != spec.MCPStepParams.Scheme {
		return
	}
	for _, key := range sortedKeys(query) {
		if mcpStepKnownParams.has(key) || serverOwnedQueryKeys.has(key) || strings.HasPrefix(key, spec.MCPStepParams.EnginePrefix) {
			continue
		}
		suggestion := fmt.Sprintf(spec.MCPStepParams.ArgumentsSuggestionFormat, key)
		if meant, alias := spec.MCPStepParams.Aliases[key]; alias {
			suggestion = fmt.Sprintf(spec.MCPStepParams.AliasSuggestionFormat, meant)
		}
		iss.warn(Issue{
			Field: field(key), Code: spec.MCPStepParams.Code, StepID: stepID,
			Message:    fmt.Sprintf(spec.MCPStepParams.MessageFormat, key),
			Suggestion: suggestion,
		})
	}
}

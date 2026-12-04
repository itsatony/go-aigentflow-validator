package aifvalidate

import (
	"fmt"
	"sort"
	"strings"
	"text/template"
	"text/template/parse"
)

// human_answer_field (WARNING, AIgentFlow v2.878.0): a human step's answer read
// under a key no answer door commits.
//
// Every door a person answers a human step through commits the same envelope:
// `response`, plus `comments` when they wrote one and `timed_out` when a
// default_response was applied, and nothing else. A flow reading any other key
// gets "<no value>" with no error at all: a demo flow read
// `.step.response.content` on a human step, the answer rendered `<no value>`, a
// guard ran atoi over it and the run could not continue. Two sites are judged:
//
//   - `.data.<h>.<x>` in any step's template, where h is a human step, and
//   - `.step.response.<x>` in h's OWN `next:` conditions and `post_processing`,
//     which are the two places `.step.response` is the answer.
//
// Mirrors humanAnswerFieldWarnings (validation.humananswer.go) on the same
// parse tree: top-level human steps only, root field chains only. A
// `range`/`with` body rebinds the dot and is not walked, `index .data "h" "x"`
// is not judged, and an `async://human/announce` step never parks.

// humanAnswerSteps is the set of top-level steps whose committed data is a
// person's answer: an executor starting with the human prefix whose remainder
// is non-empty and whose mode (the remainder's first `/` segment) parks.
func humanAnswerSteps(flow doc) map[string]answerKind {
	steps := stepsOf(flow)
	if steps == nil {
		return nil
	}
	human := answerKind{keys: spec.HumanAnswerField.AnswerKeys, suggestionFormat: spec.HumanAnswerField.SuggestionFormat}
	messenger := answerKind{keys: spec.HumanAnswerField.MessengerAnswer.AnswerKeys, suggestionFormat: spec.HumanAnswerField.MessengerAnswer.SuggestionFormat}
	out := map[string]answerKind{}
	for id, raw := range steps {
		step, ok := asRecord(raw)
		if !ok {
			continue
		}
		executor, ok := getString(step, keyExecutor)
		if !ok {
			continue
		}
		if isMessengerAnswerStep(executor) {
			out[id] = messenger
			continue
		}
		if !strings.HasPrefix(executor, spec.HumanAnswerField.ExecutorPrefix) {
			continue
		}
		rest := strings.TrimPrefix(executor, spec.HumanAnswerField.ExecutorPrefix)
		if rest == "" {
			continue
		}
		if !hasString(spec.HumanAnswerField.NonParkingModes, strings.Split(rest, "/")[0]) {
			out[id] = human
		}
	}
	return out
}

// answerKind is what one answer step commits and how the finding advises.
type answerKind struct {
	keys             []string
	suggestionFormat string
}

// isMessengerAnswerStep reports a messenger step that parks for a person's
// answer (spec humanAnswerField.messengerAnswer; AIgentFlow v2.966.0): the
// scheme, and an operation (the URL's last path segment, as the reference reads
// it) in operations. Its answer REPLACES the parked output, so only answerKeys
// exist afterwards.
func isMessengerAnswerStep(executor string) bool {
	scheme, operation, ok := aiStepSchemeOperation(executor)
	return ok && scheme == spec.HumanAnswerField.MessengerAnswer.Scheme &&
		hasString(spec.HumanAnswerField.MessengerAnswer.Operations, operation)
}

// hasString reports whether list holds want.
func hasString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

// humanAnswerFieldIssues judges one parsed template at field, a template of
// step stepID, against the flow's human steps. One finding per distinct
// reference, ordered by message, as the reference orders them.
func humanAnswerFieldIssues(field, stepID string, tmpl *template.Template, humanSteps map[string]answerKind) []Issue {
	if tmpl == nil || len(humanSteps) == 0 {
		return nil
	}
	const (
		dataRoot    = "data"
		stepRoot    = "step"
		responseKey = "response"
		minChain    = 3
	)
	ownKind, ownIsAnswerStep := humanSteps[stepID]
	ownAnswerSite := ownIsAnswerStep && isOwnStepResponseSite(field, stepID)
	meant := map[string]string{}
	advice := map[string]string{}
	for _, t := range tmpl.Templates() {
		if t.Tree == nil || t.Root == nil {
			continue
		}
		walkRootFieldChains(t.Root, func(ident []string) {
			if len(ident) < minChain {
				return
			}
			if ident[0] == dataRoot {
				if kind, answerStep := humanSteps[ident[1]]; answerStep && !hasString(kind.keys, ident[2]) {
					h, x := ident[1], ident[2]
					m := fmt.Sprintf(spec.HumanAnswerField.DataMessageFormat, stepID, h, x, h, h, x)
					meant[m] = "." + dataRoot + "." + h + "." + responseKey
					advice[m] = kind.suggestionFormat
				}
				return
			}
			if ownAnswerSite && ident[0] == stepRoot && ident[1] == responseKey && !hasString(ownKind.keys, ident[2]) {
				x := ident[2]
				m := fmt.Sprintf(spec.HumanAnswerField.StepMessageFormat, stepID, x, x)
				meant[m] = "." + stepRoot + "." + responseKey + "." + responseKey
				advice[m] = ownKind.suggestionFormat
			}
		})
	}
	messages := make([]string, 0, len(meant))
	for m := range meant {
		messages = append(messages, m)
	}
	sort.Strings(messages)
	out := make([]Issue, 0, len(messages))
	for _, m := range messages {
		out = append(out, Issue{
			Field: field, Code: spec.HumanAnswerField.Code, StepID: stepID, Message: m,
			Suggestion: fmt.Sprintf(advice[m], meant[m]),
		})
	}
	return out
}

// isOwnStepResponseSite reports whether a template at field of top-level step
// stepID runs after that step's answer: its `next:` conditions and its
// `post_processing` operations. Its query and pre_processing run before the
// park, and a loop sub-step's paths carry the parent's id and a `.loop.`
// segment, so they never match.
func isOwnStepResponseSite(field, stepID string) bool {
	prefix := stepField(stepID) + "."
	return strings.HasPrefix(field, prefix+keyNext+"."+keyConditions+"[") ||
		strings.HasPrefix(field, prefix+keyPostProcessing+"[")
}

// walkRootFieldChains calls visit with the identifier chain of every field
// reference rooted at the template's dot (`.data.step.field` →
// [data step field]), wherever Go templates can nest one. `range` and `with`
// rebind the dot inside their bodies, so only their controlling pipeline is a
// root reference; a parenthesised chain (`(expr).data`) hangs off a non-root
// base and is never one; a variable (`$.data`) is not a field.
func walkRootFieldChains(node parse.Node, visit func(ident []string)) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *parse.ListNode:
		if n == nil {
			return
		}
		for _, child := range n.Nodes {
			walkRootFieldChains(child, visit)
		}
	case *parse.ActionNode:
		walkRootFieldChains(n.Pipe, visit)
	case *parse.PipeNode:
		if n == nil {
			return
		}
		for _, cmd := range n.Cmds {
			walkRootFieldChains(cmd, visit)
		}
	case *parse.CommandNode:
		for _, arg := range n.Args {
			walkRootFieldChains(arg, visit)
		}
	case *parse.FieldNode:
		visit(n.Ident)
	case *parse.ChainNode:
		walkRootFieldChains(n.Node, visit)
	case *parse.IfNode:
		walkRootFieldChains(n.Pipe, visit)
		walkRootFieldChains(n.List, visit)
		walkRootFieldChains(n.ElseList, visit)
	case *parse.RangeNode:
		walkRootFieldChains(n.Pipe, visit)
	case *parse.WithNode:
		walkRootFieldChains(n.Pipe, visit)
	case *parse.TemplateNode:
		walkRootFieldChains(n.Pipe, visit)
	}
}

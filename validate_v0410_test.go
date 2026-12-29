package aifvalidate

import (
	"strings"
	"testing"
)

// v0.41.0: nexus_step_param_unread names every surface and gives the right advice.
func TestNexusStepParamUnreadFieldsAndAdvice(t *testing.T) {
	raw := `aigentflow_version: '2.0.0'
name: t
version: '1.0.0'
start: a
steps:
  a:
    executor: nexus://agent/run
    query: {agent: '@a/b', prompt: x, tools: [y], api_token: z, mistral_api_key: k, replay_scenario: r}
    next: {default: b}
  b:
    executor: atlas://agent/run
    query: {agent: '@a/b', prompt: x, provider: p}
    next: {default: l}
  l:
    loop:
      while: 'false'
      max_iterations: 2
      steps:
        - {id: in, executor: 'nexus://agent/run', query: {agent: '@a/b', prompt: x, message: m}}
    next: {default: null}
`
	want := []struct{ field, advice string }{
		{"steps.a.query.api_token", "A credential never does"},
		{"steps.a.query.tools", "`capabilities`"},
		{"steps.b.query.provider", "inside `model`"},
		{"in.query.message", "write it as `prompt`"},
	}
	var got []Issue
	for _, w := range ValidateFlow(raw, Options{}).Warnings {
		if w.Code == codeNexusStepParamUnread {
			got = append(got, w)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("got %d warnings, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		if !strings.HasSuffix(got[i].Field, w.field) || !strings.Contains(got[i].Suggestion, w.advice) {
			t.Errorf("%d: got %s / %s, want %s / %s", i, got[i].Field, got[i].Suggestion, w.field, w.advice)
		}
	}
}

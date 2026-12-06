package aifvalidate

import (
	"fmt"
	"sort"
	"text/template"
	"text/template/parse"
)

// templateDefaultPipedMessage renders the finding's message for one pipeline,
// from the spec block templateDefaultPiped (which also names the function the
// rule judges, its code and its suggestion).
func templateDefaultPipedMessage(pipeline string) string {
	return fmt.Sprintf(spec.TemplateDefaultPiped.MessageFormat, pipeline)
}

// pipedDefaultPipelines returns the source text of every pipeline in tmpl (and in
// its defined / associated templates) in which `default` is not the FIRST
// command, i.e. a value is piped into it.
//
// `default` is value first in the engine, so `{{ .x | default "w" }}` is the
// call `default "w" .x`: the "value" is the literal, never empty, and the
// result is always the fallback. Nothing fails at run time; the flow just never
// uses the data it was given, which only a static rule can see.
//
// The rule walks the PARSE TREE, not the text. A regex over `| default` would
// fire inside a string literal, on a field or variable named `default`
// (`.query.default`, `$default`) and inside a comment; the parse tree tells
// them apart, because only a bare identifier in command position is a call.
// A `default` anywhere after the first command counts, not only the last.
func pipedDefaultPipelines(tmpl *template.Template) []string {
	if tmpl == nil {
		return nil
	}
	found := map[string]struct{}{}
	for _, t := range tmpl.Templates() {
		if t.Tree == nil || t.Root == nil {
			continue
		}
		walkPipedDefault(t.Root, found)
	}
	out := make([]string, 0, len(found))
	for pipe := range found {
		out = append(out, pipe)
	}
	sort.Strings(out)
	return out
}

func walkPipedDefault(node parse.Node, found map[string]struct{}) {
	switch n := node.(type) {
	case *parse.ListNode:
		if n == nil {
			return
		}
		for _, child := range n.Nodes {
			walkPipedDefault(child, found)
		}
	case *parse.ActionNode:
		walkPipedDefault(n.Pipe, found)
	case *parse.IfNode:
		walkPipedDefaultBranch(&n.BranchNode, found)
	case *parse.RangeNode:
		walkPipedDefaultBranch(&n.BranchNode, found)
	case *parse.WithNode:
		walkPipedDefaultBranch(&n.BranchNode, found)
	case *parse.TemplateNode:
		walkPipedDefault(n.Pipe, found)
	case *parse.PipeNode:
		if n == nil {
			return
		}
		for i, cmd := range n.Cmds {
			if i > 0 && commandCallsFunction(cmd, spec.TemplateDefaultPiped.Function) {
				found[n.String()] = struct{}{}
			}
			for _, arg := range cmd.Args {
				walkPipedDefault(arg, found)
			}
		}
	case *parse.ChainNode:
		walkPipedDefault(n.Node, found)
	}
}

func walkPipedDefaultBranch(b *parse.BranchNode, found map[string]struct{}) {
	walkPipedDefault(b.Pipe, found)
	walkPipedDefault(b.List, found)
	if b.ElseList != nil {
		walkPipedDefault(b.ElseList, found)
	}
}

// commandCallsFunction reports whether the command CALLS name: its first word is
// the bare identifier. A field (`.default`), a variable (`$default`) and a string
// literal are other node types and never match.
func commandCallsFunction(cmd *parse.CommandNode, name string) bool {
	if cmd == nil || len(cmd.Args) == 0 {
		return false
	}
	ident, ok := cmd.Args[0].(*parse.IdentifierNode)
	return ok && ident.Ident == name
}

// reversedDefaultCalls returns the source text of every `default` call whose
// first argument is a non-empty literal and whose second is not a literal
// (template_default_reversed; reference: reversedDefaultCalls, AIgentFlow
// v2.964.0, aigentflow#585). `default "fallback" .x` passes the literal as the
// VALUE; a non-empty literal is never empty, so it is always the result. The
// emptiness of the literal mirrors the reference's defaultFunc: "" , 0 and false
// fall back, so `default "" .x` (which renders .x) is not this mistake.
func reversedDefaultCalls(tmpl *template.Template) []string {
	if tmpl == nil {
		return nil
	}
	found := map[string]struct{}{}
	for _, t := range tmpl.Templates() {
		// t.Tree is checked first: t.Root is promoted through it and would
		// dereference a nil *parse.Tree.
		if t.Tree == nil || t.Root == nil {
			continue
		}
		walkTemplateCommands(t.Root, func(cmd *parse.CommandNode) {
			if !commandCallsFunction(cmd, spec.TemplateDefaultReversed.Function) || len(cmd.Args) != templateDefaultCallArity {
				return
			}
			if literalIsNonEmpty(cmd.Args[1]) && !isTemplateLiteral(cmd.Args[2]) {
				found[cmd.String()] = struct{}{}
			}
		})
	}
	out := make([]string, 0, len(found))
	for call := range found {
		out = append(out, call)
	}
	sort.Strings(out)
	return out
}

// templateDefaultCallArity is `default`, the value and the fallback.
const templateDefaultCallArity = 3

func walkTemplateCommands(node parse.Node, visit func(*parse.CommandNode)) {
	switch n := node.(type) {
	case *parse.ListNode:
		if n == nil {
			return
		}
		for _, child := range n.Nodes {
			walkTemplateCommands(child, visit)
		}
	case *parse.ActionNode:
		walkTemplateCommands(n.Pipe, visit)
	case *parse.IfNode:
		walkTemplateCommandsBranch(&n.BranchNode, visit)
	case *parse.RangeNode:
		walkTemplateCommandsBranch(&n.BranchNode, visit)
	case *parse.WithNode:
		walkTemplateCommandsBranch(&n.BranchNode, visit)
	case *parse.TemplateNode:
		walkTemplateCommands(n.Pipe, visit)
	case *parse.PipeNode:
		if n == nil {
			return
		}
		for _, cmd := range n.Cmds {
			visit(cmd)
			for _, arg := range cmd.Args {
				walkTemplateCommands(arg, visit)
			}
		}
	case *parse.ChainNode:
		walkTemplateCommands(n.Node, visit)
	}
}

func walkTemplateCommandsBranch(b *parse.BranchNode, visit func(*parse.CommandNode)) {
	walkTemplateCommands(b.Pipe, visit)
	walkTemplateCommands(b.List, visit)
	if b.ElseList != nil {
		walkTemplateCommands(b.ElseList, visit)
	}
}

func literalIsNonEmpty(node parse.Node) bool {
	switch n := node.(type) {
	case *parse.StringNode:
		return n.Text != ""
	case *parse.NumberNode:
		switch {
		case n.IsInt:
			return n.Int64 != 0
		case n.IsUint:
			return n.Uint64 != 0
		case n.IsFloat:
			return n.Float64 != 0
		}
		return true
	case *parse.BoolNode:
		return n.True
	}
	return false
}

func isTemplateLiteral(node parse.Node) bool {
	switch node.(type) {
	case *parse.StringNode, *parse.NumberNode, *parse.BoolNode, *parse.NilNode:
		return true
	}
	return false
}

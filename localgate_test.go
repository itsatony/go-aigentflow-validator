package aifvalidate

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestLocalGateCoversTheDisabledWorkflow: GitHub Actions is off for this
// repository and `make ci-local` is the only gate. It must stay at least as
// strict as the hosted workflow it replaced (.github/workflows-disabled/ci.yml):
// the same pinned linter, and every gate the workflow ran.
func TestLocalGateCoversTheDisabledWorkflow(t *testing.T) {
	workflow := readRepoFile(t, ".github/workflows-disabled/ci.yml")
	makefile := readRepoFile(t, "Makefile")

	pin := regexp.MustCompile(`(?m)^\s*version:\s*(v[0-9.]+)\s*$`).FindStringSubmatch(workflow)
	if pin == nil {
		t.Fatal("the disabled workflow names no golangci-lint version")
	}
	local := regexp.MustCompile(`(?m)^GOLANGCI_VERSION \?= (v[0-9.]+)$`).FindStringSubmatch(makefile)
	if local == nil || local[1] != pin[1] {
		t.Fatalf("the Makefile pins golangci-lint %v, the workflow %s: one gate, one linter", local, pin[1])
	}

	recipe := regexp.MustCompile(`(?m)^ci-local:([^\n#]*)`).FindStringSubmatch(makefile)
	if recipe == nil {
		t.Fatal("the Makefile has no ci-local target")
	}
	for _, gate := range []string{"fmt-check", "vet", "lint", "test", "wasm-check", "tidy-check"} {
		if !regexp.MustCompile(`(^|\s)` + regexp.QuoteMeta(gate) + `(\s|$)`).MatchString(recipe[1]) {
			t.Errorf("ci-local does not run %q, which the hosted workflow ran", gate)
		}
	}
	for _, want := range []string{
		"gofmt -l .",
		"go mod tidy -diff",
		"GOOS=js GOARCH=wasm go build ./...",
		"go test -race -count=1 ./...",
		"cd exonsinspect && go test -race -count=1 ./...",
		"cd exonsinspect && go vet ./...",
		"cd exonsinspect && $(GOLANGCI) run --config ../.golangci.yml ./...",
		"$(MAKE) parity-check",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("the Makefile lost the command %q", want)
		}
	}
	if _, err := os.Stat(".github/workflows"); err == nil {
		t.Error(".github/workflows exists again: Actions is off here, the gate is make ci-local")
	}
}

func readRepoFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(raw)
}

// Package arch enforces the dependency rules of ADR-0001.
package arch

import (
	"bufio"
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

const module = "github.com/luiscazzullo/chat-server"

// Packages under internal/ that are not features: shared vocabulary,
// infrastructure and the composition root. Everything else is a feature.
var nonFeatures = map[string]bool{"shared": true, "platform": true, "bootstrap": true}

// Infrastructure import prefixes a feature's domain must never see (ADR-0001, ADR-0012).
var infrastructure = []string{
	"github.com/jackc/",
	"github.com/gin-gonic/",
	"github.com/pressly/goose",
	"database/sql",
	"net/http",
}

func TestDependencyRules(t *testing.T) {
	for pkg, imports := range listImports(t) {
		for _, imp := range imports {
			if msg := violation(pkg, imp); msg != "" {
				t.Errorf("%s imports %s: %s", pkg, imp, msg)
			}
		}
	}
}

// violation returns why pkg may not import imp, or "" if allowed.
func violation(pkg, imp string) string {
	from, to := locate(pkg), locate(imp)
	if from.isFeature() && from.layer == "domain" && isInfrastructure(imp) {
		return "domain must not depend on infrastructure libraries (ADR-0012)"
	}
	switch {
	case !from.internal || !to.internal:
		return ""
	case from.top == "shared" && to.top != "shared":
		return "shared must not depend on any other internal package"
	case from.isFeature() && to.isFeature() && from.top != to.top:
		return "features must not import each other; declare a port in the consumer (ADR-0001)"
	case from.isFeature() && to.top == "bootstrap":
		return "features must not import the composition root"
	case from.isFeature() && from.layer == "domain" && to.top == from.top && (to.layer == "app" || to.layer == "adapters"):
		return "domain must not depend on app or adapters"
	case from.isFeature() && from.layer == "domain" && to.top == "platform":
		return "domain must not depend on infrastructure"
	}
	return ""
}

func isInfrastructure(importPath string) bool {
	for _, prefix := range infrastructure {
		if strings.HasPrefix(importPath, prefix) {
			return true
		}
	}
	return false
}

type location struct {
	internal bool
	top      string // first segment under internal/
	layer    string // second segment (domain, app, adapters) for features
}

func (l location) isFeature() bool { return l.internal && !nonFeatures[l.top] }

func locate(importPath string) location {
	rest, ok := strings.CutPrefix(importPath, module+"/internal/")
	if !ok {
		return location{}
	}
	parts := strings.Split(rest, "/")
	loc := location{internal: true, top: parts[0]}
	if len(parts) > 1 {
		loc.layer = parts[1]
	}
	return loc
}

func listImports(t *testing.T) map[string][]string {
	t.Helper()
	cmd := exec.Command("go", "list", "-f", `{{.ImportPath}}{{range .Imports}} {{.}}{{end}}`, module+"/...")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v: %s", err, stderr.String())
	}
	result := map[string][]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) > 0 {
			result[fields[0]] = fields[1:]
		}
	}
	return result
}

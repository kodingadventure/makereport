package tests

import (
	"os/exec"
	"strings"
	"testing"
)

// TestRootPackageHasNoFiberDependency guards the net/http-only promise: the
// makereport root package must not pull in Fiber or fasthttp. Fiber support
// lives in the fiberadapter package.
func TestRootPackageHasNoFiberDependency(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "github.com/kodingadventure/makereport").CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %v\n%s", err, out)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "gofiber") || strings.Contains(line, "fasthttp") {
			t.Errorf("root package depends on %s", line)
		}
	}
}

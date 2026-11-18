package pdf

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake engines are shell scripts")
	}
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700))
	return path
}

func useCommonPatterns(t *testing.T, patterns ...string) {
	t.Helper()
	old := commonEnginePatterns
	commonEnginePatterns = func() []string { return patterns }
	t.Cleanup(func() { commonEnginePatterns = old })
}

func TestFindEngines(t *testing.T) {
	pathDir := t.TempDir()
	otherDir := t.TempDir()

	// On PATH: weasyprint 70.0 (ready) and a python3 without WeasyPrint.
	wp := writeScript(t, pathDir, "weasyprint", `echo "WeasyPrint version 70.0"`)
	noWP := `echo "No module named weasyprint" >&2; exit 1`
	py := writeScript(t, pathDir, "python3", pythonScript("Python 3.12.1", noWP))
	// A symlink to the PATH weasyprint must be dropped as a duplicate.
	require.NoError(t, os.Symlink(wp, filepath.Join(otherDir, "weasyprint-link")))
	// A newer ready engine in a common location outranks the PATH one.
	newer := writeScript(t, otherDir, "weasyprint-new", `echo "WeasyPrint version 71.2"`)
	// Something that does not run is excluded.
	writeScript(t, otherDir, "broken", `exit 0`)
	require.NoError(t, os.WriteFile(filepath.Join(otherDir, "notexec"), []byte("x"), 0o600))

	t.Setenv("PATH", pathDir)
	useCommonPatterns(t,
		filepath.Join(otherDir, "weasyprint-link"),
		filepath.Join(otherDir, "weasyprint-new"),
		filepath.Join(otherDir, "notexec"),
		filepath.Join(otherDir, "missing-*"),
	)

	got := FindEngines(t.Context())

	var paths []string
	for _, info := range got {
		paths = append(paths, info.Path)
	}
	// Ready first (newest version first), then the not-ready python3.
	assert.Equal(t, []string{newer, wp, py}, paths)
	assert.True(t, got[0].Ready())
	assert.True(t, got[1].Ready())
	require.NotNil(t, got[2].Problem)
	assert.Equal(t, CodeWeasyPrintMissing, got[2].Problem.Code)
}

func TestFindEnginesKeepsCandidateOrderOnEqualVersion(t *testing.T) {
	pathDir := t.TempDir()
	otherDir := t.TempDir()
	first := writeScript(t, pathDir, "weasyprint", `echo "WeasyPrint version 70.0"`)
	second := writeScript(t, otherDir, "wp2", `echo "WeasyPrint version 70.0"`)

	t.Setenv("PATH", pathDir)
	useCommonPatterns(t, second)

	got := FindEngines(t.Context())
	require.Len(t, got, 2)
	assert.Equal(t, first, got[0].Path)
	assert.Equal(t, second, got[1].Path)
}

func TestFindEnginesNothingFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	useCommonPatterns(t)
	assert.Empty(t, FindEngines(t.Context()))
}

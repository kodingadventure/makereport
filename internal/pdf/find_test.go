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

	onPath := writeScript(t, pathDir, "fagus", `echo "fagus 1.5.1"`)
	// A symlink to the PATH engine must be dropped as a duplicate.
	require.NoError(t, os.Symlink(onPath, filepath.Join(otherDir, "fagus-link")))
	// A newer ready engine in a common location outranks the PATH one.
	newer := writeScript(t, otherDir, "fagus-new", `echo "fagus 1.7.0"`)
	old := writeScript(t, otherDir, "fagus-old", `echo "fagus 1.4.1"`)
	require.NoError(t, os.WriteFile(filepath.Join(otherDir, "notexec"), []byte("x"), 0o600))

	t.Setenv("PATH", pathDir)
	useCommonPatterns(t,
		filepath.Join(otherDir, "fagus-old"),
		filepath.Join(otherDir, "fagus-link"),
		filepath.Join(otherDir, "fagus-new"),
		filepath.Join(otherDir, "notexec"),
		filepath.Join(otherDir, "missing-*"),
	)

	got := FindEngines(t.Context())

	var paths []string
	for _, info := range got {
		paths = append(paths, info.Path)
	}
	// Ready first (newest version first), then the engine that is too old.
	assert.Equal(t, []string{newer, onPath, old}, paths)
	assert.True(t, got[0].Ready())
	assert.True(t, got[1].Ready())
	require.NotNil(t, got[2].Problem)
	assert.Equal(t, CodeTooOld, got[2].Problem.Code)
}

func TestFindEnginesKeepsCandidateOrderOnEqualVersion(t *testing.T) {
	pathDir := t.TempDir()
	otherDir := t.TempDir()
	first := writeScript(t, pathDir, "fagus", `echo "fagus 1.5.1"`)
	second := writeScript(t, otherDir, "fagus2", `echo "fagus 1.5.1"`)

	t.Setenv("PATH", pathDir)
	useCommonPatterns(t, second)

	got := FindEngines(t.Context())
	require.Len(t, got, 2)
	assert.Equal(t, first, got[0].Path)
	assert.Equal(t, second, got[1].Path)
}

func TestFindEnginesLeavesOutNotExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits")
	}
	path := filepath.Join(t.TempDir(), "fagus")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"), 0o600))

	t.Setenv("PATH", t.TempDir())
	useCommonPatterns(t, path)

	assert.Empty(t, FindEngines(t.Context()))
}

func TestFindEnginesNothingFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	useCommonPatterns(t)
	assert.Empty(t, FindEngines(t.Context()))
}

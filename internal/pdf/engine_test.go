package pdf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeEngine writes an executable shell script and returns its path.
func fakeEngine(t *testing.T, body string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake engines are shell scripts")
	}
	path := filepath.Join(t.TempDir(), "engine")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700))
	return path
}

type probeCase struct {
	name        string
	script      string
	kind        EngineKind
	code        EngineCode // empty = ready
	version     string
	errContains string
}

func probeCases() []probeCase {
	return []probeCase{
		{
			name:    "fagus",
			script:  `echo "fagus 1.5.1"`,
			kind:    KindFagus,
			version: "1.5.1",
		},
		{
			name:    "fagus prints to stderr",
			script:  `echo "fagus 2.0.0" >&2`,
			kind:    KindFagus,
			version: "2.0.0",
		},
		{
			name:    "fagus too old",
			script:  `echo "fagus 1.4.1"`,
			kind:    KindFagus,
			code:    CodeTooOld,
			version: "1.4.1",
		},
		{
			name:        "python is unrecognized",
			script:      `echo "Python 3.12.0"`,
			code:        CodeUnrecognized,
			errContains: "Python 3.12.0",
		},
		{
			name:        "weasyprint is unrecognized",
			script:      `echo "WeasyPrint version 70.0"`,
			code:        CodeUnrecognized,
			errContains: "WeasyPrint version 70.0",
		},
		{
			name:        "unrecognized output",
			script:      `echo "something else entirely"`,
			code:        CodeUnrecognized,
			errContains: "something else entirely",
		},
		{
			name:   "unrecognized failing command",
			script: `echo boom >&2; exit 3`,
			code:   CodeUnrecognized,
		},
	}
}

func TestProbe(t *testing.T) {
	for _, tc := range probeCases() {
		t.Run(tc.name, func(t *testing.T) {
			path := fakeEngine(t, tc.script)
			info := Probe(context.Background(), path)

			assert.Equal(t, path, info.Path)
			assert.Equal(t, tc.kind, info.Kind)
			assert.Equal(t, tc.version, info.Version)
			if tc.code == "" {
				assert.True(t, info.Ready())
				assert.Nil(t, info.Problem)
				return
			}
			assert.False(t, info.Ready())
			require.NotNil(t, info.Problem)
			assert.Equal(t, tc.code, info.Problem.Code)
			assert.Equal(t, path, info.Problem.Path)
			found := ""
			if tc.code == CodeTooOld {
				found = tc.version
			}
			assert.Equal(t, found, info.Problem.Version)
			if tc.errContains != "" {
				assert.Contains(t, info.Problem.Error(), tc.errContains)
			}
		})
	}
}

func TestProbe_NotFound(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "nope")
	info := Probe(context.Background(), missing)

	require.NotNil(t, info.Problem)
	assert.Equal(t, CodeNotFound, info.Problem.Code)
	assert.Error(t, info.Problem.Unwrap())
	assert.Contains(t, info.Problem.Error(), "pdf engine "+missing+": not-found")
}

func TestProbe_NotExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits")
	}
	path := filepath.Join(t.TempDir(), "engine")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"), 0o600))

	info := Probe(context.Background(), path)

	require.NotNil(t, info.Problem)
	assert.Equal(t, CodeNotExecutable, info.Problem.Code)
}

func TestProbe_CancelledContext(t *testing.T) {
	path := fakeEngine(t, `echo "fagus 1.5.1"`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	info := Probe(ctx, path)

	require.NotNil(t, info.Problem)
	assert.Equal(t, CodeNotFound, info.Problem.Code)
	assert.True(t, errors.Is(info.Problem, context.Canceled))
}

func TestProbe_EmptyPathUsesEnv(t *testing.T) {
	path := fakeEngine(t, `echo "fagus 1.5.1"`)
	t.Setenv("MAKEREPORT_PDF_ENGINE", path)

	assert.Equal(t, path, DefaultEnginePath())
	info := Probe(context.Background(), "")

	assert.True(t, info.Ready())
	assert.Equal(t, path, info.Path)
	assert.Equal(t, KindFagus, info.Kind)
}

func TestDefaultEnginePath_FallsBackToFagus(t *testing.T) {
	t.Setenv("MAKEREPORT_PDF_ENGINE", "")

	assert.Equal(t, "fagus", DefaultEnginePath())
}

func TestEngineError_Error(t *testing.T) {
	e := &EngineError{Code: CodeTooOld, Path: "/usr/bin/fagus", Version: "1.4.1", Err: errors.New("boom")}
	assert.Equal(t, "pdf engine /usr/bin/fagus: too-old (found 1.4.1): boom", e.Error())

	e = &EngineError{Code: CodeNotFound, Path: "x"}
	assert.Equal(t, "pdf engine x: not-found", e.Error())
}

func TestVersionLess(t *testing.T) {
	assert.True(t, versionLess("1.4.9", "1.5"))
	assert.False(t, versionLess("1.5.0", "1.5"))
	assert.False(t, versionLess("1.12", "1.5"))
	assert.True(t, versionLess("0.9", "1.5"))
	assert.False(t, versionLess("2.0.dev1", "1.5"))
	assert.True(t, versionLess("garbage", "1.5"))
}

func TestGenerate_UnreadyEngineRunsNothing(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	path := fakeEngine(t, `if [ "$1" = "--version" ]; then echo "fagus 1.4.1"; exit 0; fi
touch "`+marker+`"`)
	g := NewGenerator()
	g.SetEnginePath(path)

	out, err := g.Generate(context.Background(), []byte("<p>x</p>"))

	assert.Nil(t, out)
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeTooOld, ee.Code)
	assert.NoFileExists(t, marker)
}

func TestGenerate_DefaultPathReadFromEnvEachRender(t *testing.T) {
	g := NewGenerator()
	t.Setenv("MAKEREPORT_PDF_ENGINE", filepath.Join(t.TempDir(), "missing"))
	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeNotFound, ee.Code)

	path := fakeEngine(t, fakeFagusScript("1.5.1", "echo", filepath.Join(t.TempDir(), "pid")))
	t.Setenv("MAKEREPORT_PDF_ENGINE", path)
	out, err := g.Generate(context.Background(), []byte("<p>x</p>"))

	require.NoError(t, err)
	assert.Equal(t, "%PDF-<p>x</p>", string(out))
	assert.Empty(t, g.EnginePath())
}

func TestSetEnginePath_ClearsCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "engine")
	write := func(version string) {
		writeScript(t, dir, "engine", fakeFagusScript(version, "echo", filepath.Join(dir, "pid")))
	}
	write("1.5.1")
	g := NewGenerator()
	g.SetEnginePath(path)
	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	require.NoError(t, err)

	// The probe result is cached, so the downgrade goes unnoticed...
	write("1.4.1")
	_, err = g.Generate(context.Background(), []byte("<p>x</p>"))
	require.NoError(t, err)

	// ...until SetEnginePath drops the cache.
	g.SetEnginePath(path)
	assert.Equal(t, path, g.EnginePath())
	_, err = g.Generate(context.Background(), []byte("<p>x</p>"))
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeTooOld, ee.Code)
}

func TestGenerate_NotReadyEngineIsReprobed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake engines are shell scripts")
	}
	dir := t.TempDir()
	g := NewGenerator()
	g.SetEnginePath(filepath.Join(dir, "engine"))

	// Not installed yet...
	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeNotFound, ee.Code)

	// ...installed afterwards: the next render sees it without SetEnginePath.
	writeScript(t, dir, "engine", fakeFagusScript("1.5.1", "echo", filepath.Join(dir, "pid")))
	out, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	require.NoError(t, err)
	assert.Equal(t, "%PDF-<p>x</p>", string(out))
}

func TestGenerate_RenderFailureIsFailedAndReprobes(t *testing.T) {
	probes := filepath.Join(t.TempDir(), "probes")
	path := fakeEngine(t, `if [ "$1" = "--version" ]; then
echo p >> "`+probes+`"; echo "fagus 1.5.1"; exit 0; fi
echo "render exploded" >&2
exit 1`)
	g := NewGenerator()
	g.SetEnginePath(path)

	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))

	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeFailed, ee.Code)
	assert.Equal(t, path, ee.Path)
	assert.Contains(t, ee.Error(), "render exploded")

	_, _ = g.Generate(context.Background(), []byte("<p>x</p>"))
	data, err := os.ReadFile(probes)
	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(string(data), "p\n"), "a failed render drops the cached probe")
}

func TestGenerate_CancelledContext(t *testing.T) {
	g, _ := fakeFagus(t, "echo")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := g.Generate(ctx, []byte("<p>x</p>"))

	assert.ErrorIs(t, err, context.Canceled)
	var ee *EngineError
	assert.False(t, errors.As(err, &ee) && ee.Code == CodeFailed)
}

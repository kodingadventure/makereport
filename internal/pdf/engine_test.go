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

// pythonScript fakes an interpreter: `--version` prints pyOut and
// `-m weasyprint --version` runs wpBody.
func pythonScript(pyOut, wpBody string) string {
	return `if [ "$1" = "-m" ]; then ` + wpBody + `; exit $?; fi
echo "` + pyOut + `"`
}

type probeCase struct {
	name        string
	script      string
	kind        EngineKind
	code        EngineCode // empty = ready
	found       string
	pythonVer   string
	weasyPrint  string
	fagus       string
	errContains string
}

func probeCases() []probeCase {
	return append(pythonProbeCases(), otherProbeCases()...)
}

func pythonProbeCases() []probeCase {
	return []probeCase{
		{
			name:       "python with weasyprint",
			script:     pythonScript("Python 3.12.0", `echo "WeasyPrint version 70.1"`),
			kind:       KindPython,
			pythonVer:  "3.12.0",
			weasyPrint: "70.1",
		},
		{
			name:      "python too old",
			script:    pythonScript("Python 3.9.1", `echo "WeasyPrint version 70.1"`),
			kind:      KindPython,
			code:      CodePythonTooOld,
			found:     "3.9.1",
			pythonVer: "3.9.1",
		},
		{
			name:        "python 2 prints to stderr",
			script:      `echo "Python 2.7.18" >&2`,
			kind:        KindPython,
			code:        CodePythonTooOld,
			found:       "2.7.18",
			pythonVer:   "2.7.18",
			errContains: "",
		},
		{
			name:        "weasyprint module missing",
			script:      pythonScript("Python 3.12.0", `echo "No module named weasyprint" >&2; exit 1`),
			kind:        KindPython,
			code:        CodeWeasyPrintMissing,
			pythonVer:   "3.12.0",
			errContains: "No module named weasyprint",
		},
		{
			name:       "python with old weasyprint",
			script:     pythonScript("Python 3.12.0", `echo "WeasyPrint version 69.0"`),
			kind:       KindPython,
			code:       CodeWeasyPrintTooOld,
			found:      "69.0",
			pythonVer:  "3.12.0",
			weasyPrint: "69.0",
		},
	}
}

func otherProbeCases() []probeCase {
	return []probeCase{
		{
			name:       "weasyprint command",
			script:     `echo "WeasyPrint version 71.0"`,
			kind:       KindWeasyPrint,
			weasyPrint: "71.0",
		},
		{
			name:       "weasyprint command too old",
			script:     `echo "WeasyPrint version 69.0"`,
			kind:       KindWeasyPrint,
			code:       CodeWeasyPrintTooOld,
			found:      "69.0",
			weasyPrint: "69.0",
		},
		{
			name:   "fagus",
			script: `echo "fagus 1.5.1"`,
			kind:   KindFagus,
			fagus:  "1.5.1",
		},
		{
			name:   "fagus too old",
			script: `echo "fagus 1.4.1"`,
			kind:   KindFagus,
			code:   CodeFagusTooOld,
			found:  "1.4.1",
			fagus:  "1.4.1",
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
			assert.Equal(t, tc.pythonVer, info.PythonVersion)
			assert.Equal(t, tc.weasyPrint, info.WeasyPrintVersion)
			assert.Equal(t, tc.fagus, info.FagusVersion)
			if tc.code == "" {
				assert.True(t, info.Ready())
				assert.Nil(t, info.Problem)
				return
			}
			assert.False(t, info.Ready())
			require.NotNil(t, info.Problem)
			assert.Equal(t, tc.code, info.Problem.Code)
			assert.Equal(t, path, info.Problem.Path)
			assert.Equal(t, tc.found, info.Problem.Version)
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
	assert.Equal(t, CodeNotFound, info.Problem.Code)
}

func TestProbe_CancelledContext(t *testing.T) {
	path := fakeEngine(t, `echo "WeasyPrint version 70.0"`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	info := Probe(ctx, path)

	require.NotNil(t, info.Problem)
	assert.Equal(t, CodeNotFound, info.Problem.Code)
	assert.True(t, errors.Is(info.Problem, context.Canceled))
}

func TestProbe_EmptyPathUsesEnv(t *testing.T) {
	path := fakeEngine(t, `echo "WeasyPrint version 70.0"`)
	t.Setenv("GOWEASY_PDF_ENGINE", path)

	assert.Equal(t, path, DefaultEnginePath())
	info := Probe(context.Background(), "")

	assert.True(t, info.Ready())
	assert.Equal(t, path, info.Path)
	assert.Equal(t, KindWeasyPrint, info.Kind)
}

func TestDefaultEnginePath_FallsBackToPython3(t *testing.T) {
	t.Setenv("GOWEASY_PDF_ENGINE", "")

	assert.Equal(t, "python3", DefaultEnginePath())
}

func TestEngineError_Error(t *testing.T) {
	e := &EngineError{Code: CodePythonTooOld, Path: "/usr/bin/python3", Version: "3.9.1", Err: errors.New("boom")}
	assert.Equal(t, "pdf engine /usr/bin/python3: python-too-old (found 3.9.1): boom", e.Error())

	e = &EngineError{Code: CodeNotFound, Path: "x"}
	assert.Equal(t, "pdf engine x: not-found", e.Error())
}

func TestVersionLess(t *testing.T) {
	assert.True(t, versionLess("3.9.1", "3.10"))
	assert.False(t, versionLess("3.10.0", "3.10"))
	assert.False(t, versionLess("3.12", "3.10"))
	assert.True(t, versionLess("69.9", "70.0"))
	assert.False(t, versionLess("70.0", "70.0"))
	assert.False(t, versionLess("71.0.dev1", "70.0"))
	assert.True(t, versionLess("garbage", "70.0"))
}

// renderingEngine fakes a weasyprint command that records its arguments and
// stdin next to itself and writes a stub PDF to its last argument.
func renderingEngine(t *testing.T) (path, argsFile, stdinFile string) {
	t.Helper()
	dir := t.TempDir()
	argsFile = filepath.Join(dir, "args")
	stdinFile = filepath.Join(dir, "stdin")
	path = fakeEngine(t, `if [ "$1" = "--version" ]; then echo "WeasyPrint version 70.0"; exit 0; fi
echo "$@" > "`+argsFile+`"
cat > "`+stdinFile+`"
for last; do :; done
printf '%%PDF-stub' > "$last"`)
	return path, argsFile, stdinFile
}

func TestGenerate_WeasyPrintCommand(t *testing.T) {
	path, argsFile, stdinFile := renderingEngine(t)
	g := NewWeasyPrintGenerator()
	g.SetEnginePath(path)

	out, err := g.Generate(context.Background(), []byte("<p>héllo</p>"))

	require.NoError(t, err)
	assert.Equal(t, "%PDF-stub", string(out))
	args, err := os.ReadFile(argsFile)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(args), "--allowed-protocols data -p -e utf-8 -q - "), string(args))
	stdin, err := os.ReadFile(stdinFile)
	require.NoError(t, err)
	assert.Equal(t, "<p>héllo</p>", string(stdin))
}

func TestGenerate_PythonEngineUsesModule(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")
	path := fakeEngine(t, `if [ "$1" = "--version" ]; then echo "Python 3.12.0"; exit 0; fi
if [ "$3" = "--version" ]; then echo "WeasyPrint version 70.0"; exit 0; fi
echo "$@" > "`+argsFile+`"
for last; do :; done
printf '%%PDF-stub' > "$last"`)
	g := NewWeasyPrintGenerator()
	g.SetEnginePath(path)

	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))

	require.NoError(t, err)
	args, err := os.ReadFile(argsFile)
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(string(args), "-m weasyprint --allowed-protocols data "), string(args))
}

func TestGenerate_UnreadyEngineRunsNothing(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	path := fakeEngine(t, `if [ "$1" = "--version" ]; then echo "WeasyPrint version 69.0"; exit 0; fi
touch "`+marker+`"`)
	g := NewWeasyPrintGenerator()
	g.SetEnginePath(path)

	out, err := g.Generate(context.Background(), []byte("<p>x</p>"))

	assert.Nil(t, out)
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeWeasyPrintTooOld, ee.Code)
	assert.NoFileExists(t, marker)
}

func TestGenerate_DefaultPathReadFromEnvEachRender(t *testing.T) {
	g := NewWeasyPrintGenerator()
	t.Setenv("GOWEASY_PDF_ENGINE", filepath.Join(t.TempDir(), "missing"))
	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeNotFound, ee.Code)

	path, _, _ := renderingEngine(t)
	t.Setenv("GOWEASY_PDF_ENGINE", path)
	out, err := g.Generate(context.Background(), []byte("<p>x</p>"))

	require.NoError(t, err)
	assert.Equal(t, "%PDF-stub", string(out))
	assert.Empty(t, g.EnginePath())
}

func TestSetEnginePath_ClearsCache(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "engine")
	write := func(version string) {
		require.NoError(t, os.WriteFile(path, []byte(`#!/bin/sh
if [ "$1" = "--version" ]; then echo "WeasyPrint version `+version+`"; exit 0; fi
for last; do :; done
printf '%%PDF-stub' > "$last"
`), 0o700))
	}
	if runtime.GOOS == "windows" {
		t.Skip("fake engines are shell scripts")
	}
	write("70.0")
	g := NewWeasyPrintGenerator()
	g.SetEnginePath(path)
	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	require.NoError(t, err)

	// The probe result is cached, so the downgrade goes unnoticed...
	write("69.0")
	_, err = g.Generate(context.Background(), []byte("<p>x</p>"))
	require.NoError(t, err)

	// ...until SetEnginePath drops the cache.
	g.SetEnginePath(path)
	assert.Equal(t, path, g.EnginePath())
	_, err = g.Generate(context.Background(), []byte("<p>x</p>"))
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeWeasyPrintTooOld, ee.Code)
}

func TestGenerate_NotReadyEngineIsReprobed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake engines are shell scripts")
	}
	path := filepath.Join(t.TempDir(), "engine")
	g := NewWeasyPrintGenerator()
	g.SetEnginePath(path)

	// Not installed yet...
	_, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	var ee *EngineError
	require.ErrorAs(t, err, &ee)
	assert.Equal(t, CodeNotFound, ee.Code)

	// ...installed afterwards: the next render sees it without SetEnginePath.
	require.NoError(t, os.WriteFile(path, []byte(`#!/bin/sh
if [ "$1" = "--version" ]; then echo "WeasyPrint version 70.0"; exit 0; fi
for last; do :; done
printf '%%PDF-stub' > "$last"
`), 0o700))
	out, err := g.Generate(context.Background(), []byte("<p>x</p>"))
	require.NoError(t, err)
	assert.Equal(t, "%PDF-stub", string(out))
}

func TestGenerate_RenderFailureIsFailedAndReprobes(t *testing.T) {
	dir := t.TempDir()
	probes := filepath.Join(dir, "probes")
	path := fakeEngine(t, `if [ "$1" = "--version" ]; then
echo p >> "`+probes+`"; echo "WeasyPrint version 70.0"; exit 0; fi
echo "render exploded" >&2
exit 1`)
	g := NewWeasyPrintGenerator()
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
	path, _, _ := renderingEngine(t)
	g := NewWeasyPrintGenerator()
	g.SetEnginePath(path)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := g.Generate(ctx, []byte("<p>x</p>"))

	assert.ErrorIs(t, err, context.Canceled)
	var ee *EngineError
	assert.False(t, errors.As(err, &ee) && ee.Code == CodeFailed)
}

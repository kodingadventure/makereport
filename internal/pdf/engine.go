package pdf

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// EngineKind tells how an engine path is run.
type EngineKind string

// KindFagus is the fagus program, run as `<path> worker ...`.
const KindFagus EngineKind = "fagus"

// EngineCode names why an engine cannot render.
type EngineCode string

const (
	// CodeNotFound means there is nothing to run at the path, or running it
	// failed for a reason other than a permission.
	CodeNotFound EngineCode = "not-found"
	// CodeNotExecutable means the path exists but the system refuses to run it.
	CodeNotExecutable EngineCode = "not-executable"
	// CodeUnrecognized means the path ran but is not Fagus.
	CodeUnrecognized EngineCode = "unrecognized"
	// CodeTooOld means the engine is older than MinFagusVersion.
	CodeTooOld EngineCode = "too-old"
	// CodeFailed means the engine was ready but failed while rendering.
	CodeFailed EngineCode = "failed"
)

const (
	// MinFagusVersion is the oldest supported Fagus (major.minor).
	MinFagusVersion = "1.5"

	defaultEngine = "fagus"
	probeTimeout  = 10 * time.Second
)

var (
	fagusVersionRe = regexp.MustCompile(`(?m)^fagus (\d+\.\d+\S*)`)
	majorMinorRe   = regexp.MustCompile(`^(\d+)\.(\d+)`)
)

// EngineError describes why an engine is not usable or failed to render.
type EngineError struct {
	Code    EngineCode
	Path    string // the path that was run
	Version string // the version found, when relevant
	Err     error  // the cause: exec error, engine stderr
}

// Error implements error.
func (e *EngineError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "pdf engine %s: %s", e.Path, e.Code)
	if e.Version != "" {
		fmt.Fprintf(&b, " (found %s)", e.Version)
	}
	if e.Err != nil {
		fmt.Fprintf(&b, ": %v", e.Err)
	}
	return b.String()
}

// Unwrap returns the cause.
func (e *EngineError) Unwrap() error { return e.Err }

// EngineInfo is the outcome of probing an engine path.
type EngineInfo struct {
	Path    string
	Kind    EngineKind   // "" when not recognized
	Version string       // "" when not recognized
	Problem *EngineError // nil = ready
}

// Ready reports whether the engine can render.
func (i EngineInfo) Ready() bool { return i.Problem == nil }

// DefaultEnginePath returns the MAKEREPORT_PDF_ENGINE environment variable, or
// "fagus" when it is empty. It reads the environment on every call.
func DefaultEnginePath() string {
	if p := os.Getenv("MAKEREPORT_PDF_ENGINE"); p != "" {
		return p
	}
	return defaultEngine
}

// Probe identifies the engine at path by running it with --version. An empty
// path means DefaultEnginePath. A ctx without a deadline gets a 10 second one.
func Probe(ctx context.Context, path string) EngineInfo {
	if path == "" {
		path = DefaultEnginePath()
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, probeTimeout)
		defer cancel()
	}
	info := EngineInfo{Path: path}
	fail := func(code EngineCode, version string, err error) EngineInfo {
		info.Problem = &EngineError{Code: code, Path: path, Version: version, Err: err}
		return info
	}

	out, err := runVersion(ctx, path)
	if errors.Is(err, fs.ErrPermission) {
		return fail(CodeNotExecutable, "", err)
	}
	if err != nil {
		return fail(CodeNotFound, "", err)
	}

	m := fagusVersionRe.FindStringSubmatch(out.text)
	if m == nil {
		return fail(CodeUnrecognized, "", describeOutput(out))
	}
	info.Kind = KindFagus
	info.Version = m[1]
	if versionLess(m[1], MinFagusVersion) {
		return fail(CodeTooOld, m[1], nil)
	}
	return info
}

type versionOutput struct {
	text    string
	exitErr error // non-nil when the process exited non-zero
}

// runVersion runs path with --version and merges stdout and stderr. It returns
// an error only when the process could not be run at all or ctx ended; a
// non-zero exit is reported in the output.
func runVersion(ctx context.Context, path string) (versionOutput, error) {
	cmd := exec.CommandContext(ctx, path, "--version")
	hideConsole(cmd)
	out, err := cmd.CombinedOutput()
	res := versionOutput{text: strings.TrimSpace(string(out))}
	if err == nil {
		return res, nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return res, ctxErr
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.exitErr = err
		return res, nil
	}
	return res, err
}

func describeOutput(o versionOutput) error {
	switch {
	case o.exitErr != nil && o.text != "":
		return fmt.Errorf("%w: %s", o.exitErr, o.text)
	case o.exitErr != nil:
		return o.exitErr
	case o.text != "":
		return errors.New(o.text)
	}
	return nil
}

// versionLess compares the major.minor of version against min. A version that
// does not start with major.minor counts as older.
func versionLess(version, minimum string) bool {
	v, vok := parseMajorMinor(version)
	m, _ := parseMajorMinor(minimum)
	if !vok {
		return true
	}
	if v[0] != m[0] {
		return v[0] < m[0]
	}
	return v[1] < m[1]
}

func parseMajorMinor(s string) ([2]int, bool) {
	m := majorMinorRe.FindStringSubmatch(s)
	if m == nil {
		return [2]int{}, false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	return [2]int{major, minor}, true
}

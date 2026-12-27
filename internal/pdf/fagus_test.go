package pdf

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fakeFagusEnv = "MAKEREPORT_FAKE_FAGUS"

// TestMain lets the test binary stand in for the fagus worker, whose binary
// frames a shell script cannot speak.
func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeFagusEnv); mode != "" {
		fakeFagusWorker(mode)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func fakeFagusWorker(mode string) {
	send := func(kind byte, header map[string]any, data []byte) {
		if err := writeFagusFrame(os.Stdout, kind, header, data); err != nil {
			os.Exit(3)
		}
	}
	if mode == "protocol" {
		send('H', map[string]any{"protocol": 2}, nil)
		_, _ = os.Stdin.Read(make([]byte, 1))
		return
	}
	send('H', map[string]any{"protocol": 1, "version": "1.5.1"}, nil)
	kind, _, html, err := readFagusFrame(os.Stdin)
	if err != nil || kind != 'R' {
		os.Exit(4)
	}
	switch mode {
	case "echo":
		out := append([]byte("%PDF-"), html...)
		send('P', map[string]any{"id": 1, "blobs": []int{len(out)}}, out)
	case "error":
		send('E', map[string]any{"id": 1, "message": "the document needs more memory"}, nil)
	case "crash":
		fmt.Fprint(os.Stderr, "worker panicked")
		os.Exit(101)
	case "ask":
		send('?', map[string]any{"id": 1, "url": "file:///etc/passwd"}, nil)
	case "garbage":
		_, _ = os.Stdout.WriteString("\xff\xff\xff\xffnot a frame")
	case "hang":
		time.Sleep(time.Minute)
	}
}

// fakeFagusScript is a fagus program of the given version whose worker is the
// fake one in the given mode. The worker writes its process id to pidFile.
func fakeFagusScript(version, mode, pidFile string) string {
	return `if [ "$1" = "--version" ]; then echo "fagus ` + version + `"; exit 0; fi
[ "$*" = "worker --system-fonts" ] || exit 9
echo $$ > "` + pidFile + `"
` + fakeFagusEnv + `=` + mode + ` exec "` + os.Args[0] + `"`
}

// fakeFagus returns a generator that runs the fake worker in the given mode,
// and the file the worker writes its process id to.
func fakeFagus(t *testing.T, mode string) (g *Generator, pidFile string) {
	t.Helper()
	pidFile = filepath.Join(t.TempDir(), "pid")
	g = NewGenerator()
	g.SetEnginePath(fakeEngine(t, fakeFagusScript("1.5.1", mode, pidFile)))
	return g, pidFile
}

func TestFagus_Render(t *testing.T) {
	g, _ := fakeFagus(t, "echo")
	doc := strings.Repeat("<p>héllo</p>", 100_000) // more than a pipe holds

	out, err := g.Generate(context.Background(), []byte(doc))

	require.NoError(t, err)
	assert.Equal(t, "%PDF-"+doc, string(out))
}

func TestFagus_Failures(t *testing.T) {
	for mode, want := range map[string]string{
		"error":    "the document needs more memory",
		"protocol": "worker protocol 2, makereport needs 1",
		"crash":    "worker panicked",
		"ask":      `unexpected fagus frame '?'`,
		"garbage":  "invalid frame",
	} {
		t.Run(mode, func(t *testing.T) {
			g, _ := fakeFagus(t, mode)

			out, err := g.Generate(context.Background(), []byte("<p>x</p>"))

			assert.Nil(t, out)
			var ee *EngineError
			require.ErrorAs(t, err, &ee)
			assert.Equal(t, CodeFailed, ee.Code)
			assert.Contains(t, ee.Error(), want)
		})
	}
}

func TestFagus_CancelKillsTheWorker(t *testing.T) {
	g, pidFile := fakeFagus(t, "hang")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var pid int
	go func() {
		defer cancel()
		for range 500 {
			data, _ := os.ReadFile(pidFile)
			if n, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
				pid = n
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	}()

	_, err := g.Generate(ctx, []byte("<p>x</p>"))

	require.ErrorIs(t, err, context.Canceled)
	<-ctx.Done()
	require.NotZero(t, pid)
	proc, err := os.FindProcess(pid)
	if err == nil {
		err = proc.Signal(syscall.Signal(0))
	}
	assert.Error(t, err, "the worker must be gone and reaped")
}

func TestReadFagusFrame_Invalid(t *testing.T) {
	for name, frame := range map[string]string{
		"empty":            "",
		"too short":        "\x01\x00\x00\x00P",
		"truncated":        "\x20\x00\x00\x00P\x02\x00\x00\x00{}",
		"header too long":  "\x07\x00\x00\x00P\x09\x00\x00\x00{}",
		"header not JSON":  "\x07\x00\x00\x00P\x02\x00\x00\x00no",
		"over the maximum": "\x01\x00\x00\x40P",
	} {
		t.Run(name, func(t *testing.T) {
			_, _, _, err := readFagusFrame(bytes.NewReader([]byte(frame)))
			assert.Error(t, err)
		})
	}
}

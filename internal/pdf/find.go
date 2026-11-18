package pdf

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
)

const (
	findParallelism = 4
	findTimeout     = probeTimeout
)

// commonEnginePatterns lists glob patterns for places an engine is usually
// installed outside PATH. It is a variable so tests can replace it.
var commonEnginePatterns = defaultEnginePatterns

func defaultEnginePatterns() []string {
	home, _ := os.UserHomeDir()
	var patterns []string
	switch runtime.GOOS {
	case "windows":
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" {
			patterns = append(patterns, filepath.Join(dir, "Programs", "Python", "Python3*", "python.exe"))
		}
	case "darwin":
		patterns = append(patterns,
			"/opt/homebrew/bin/weasyprint", "/opt/homebrew/bin/python3",
			"/usr/local/bin/weasyprint", "/usr/local/bin/python3",
		)
		fallthrough
	default:
		if home != "" {
			patterns = append(patterns,
				filepath.Join(home, ".pyenv", "versions", "*", "bin", "python3"),
				filepath.Join(home, ".local", "bin", "weasyprint"),
			)
		}
		patterns = append(patterns, "/usr/bin/python3")
	}
	return patterns
}

// FindEngines looks for PDF engines on PATH and in common install locations
// and probes each one. It returns every candidate that exists, ready ones
// first, then by highest WeasyPrint version, then in candidate order.
// Candidates that cannot be run are left out.
func FindEngines(ctx context.Context) []EngineInfo {
	candidates := engineCandidates()

	infos := make([]EngineInfo, len(candidates))
	sem := make(chan struct{}, findParallelism)
	var wg sync.WaitGroup
	for i, path := range candidates {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			pctx, cancel := context.WithTimeout(ctx, findTimeout)
			defer cancel()
			infos[i] = Probe(pctx, path)
		}()
	}
	wg.Wait()

	type ranked struct {
		info  EngineInfo
		order int
	}
	var found []ranked
	for i, info := range infos {
		if info.Problem != nil && info.Problem.Code == CodeNotFound {
			continue
		}
		found = append(found, ranked{info, i})
	}
	sort.SliceStable(found, func(a, b int) bool {
		x, y := found[a].info, found[b].info
		if x.Ready() != y.Ready() {
			return x.Ready()
		}
		xv, xok := parseMajorMinor(x.WeasyPrintVersion)
		yv, yok := parseMajorMinor(y.WeasyPrintVersion)
		if xok != yok {
			return xok
		}
		if xv != yv {
			return xv[0] > yv[0] || (xv[0] == yv[0] && xv[1] > yv[1])
		}
		return found[a].order < found[b].order
	})

	result := make([]EngineInfo, len(found))
	for i, f := range found {
		result[i] = f.info
	}
	return result
}

// engineCandidates returns the paths to probe in priority order, without
// duplicates (by resolved symlink target).
func engineCandidates() []string {
	names := []string{"weasyprint", "python3", "python"}
	if runtime.GOOS == "windows" {
		names = append(names, "py")
	}

	var paths []string
	for _, name := range names {
		if p, err := exec.LookPath(name); err == nil {
			paths = append(paths, p)
		}
	}
	for _, pattern := range commonEnginePatterns() {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		sort.Strings(matches)
		paths = append(paths, matches...)
	}

	seen := map[string]bool{}
	var unique []string
	for _, p := range paths {
		key := p
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			key = resolved
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, p)
	}
	return unique
}

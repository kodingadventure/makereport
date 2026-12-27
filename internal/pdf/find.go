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
	if runtime.GOOS == "windows" {
		return nil // PATH only
	}
	var patterns []string
	if home, _ := os.UserHomeDir(); home != "" {
		patterns = append(patterns,
			filepath.Join(home, ".local", "bin", "fagus"),
			filepath.Join(home, ".cargo", "bin", "fagus"),
		)
	}
	return append(patterns, "/opt/homebrew/bin/fagus", "/usr/local/bin/fagus")
}

// FindEngines looks for PDF engines on PATH and in common install locations
// and probes each one. It returns every candidate that exists, ready ones
// first, then by highest version, then in candidate order.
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
		if p := info.Problem; p != nil && (p.Code == CodeNotFound || p.Code == CodeNotExecutable) {
			continue
		}
		found = append(found, ranked{info, i})
	}
	sort.SliceStable(found, func(a, b int) bool {
		x, y := found[a].info, found[b].info
		if x.Ready() != y.Ready() {
			return x.Ready()
		}
		xv, xok := parseMajorMinor(x.Version)
		yv, yok := parseMajorMinor(y.Version)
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
	var paths []string
	if p, err := exec.LookPath(defaultEngine); err == nil {
		paths = append(paths, p)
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

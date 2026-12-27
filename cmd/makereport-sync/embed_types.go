package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	designerembed "github.com/kodingadventure/makereport/frontend/embed"
)

// contractFiles maps each embed-contract filename to its embedded content.
var contractFiles = map[string][]byte{
	"makereport-designer.tsx":           designerembed.DesignerComponent,
	"makereport-designer-elements.d.ts": designerembed.DesignerTypes,
	"makereport-designer-labels.ts":     designerembed.DesignerLabels,
}

func runEmbedTypes(args []string) error {
	fs := flag.NewFlagSet("embed-types", flag.ContinueOnError)
	out := fs.String("out", "", "destination directory")
	check := fs.Bool("check", false, "verify without writing; exit non-zero on drift")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("embed-types: --out is required")
	}

	if *check {
		drifted, err := checkContractFiles(*out)
		if err != nil {
			return err
		}
		if len(drifted) > 0 {
			for _, name := range drifted {
				fmt.Printf("drift: %s\n", filepath.Join(*out, name))
			}
			return fmt.Errorf("embed-types: %d file(s) out of date; run without --check to sync", len(drifted))
		}
		fmt.Println("embed-types: up to date")
		return nil
	}

	written, err := writeContractFiles(*out)
	if err != nil {
		return err
	}
	newFiles := 0
	for _, file := range written {
		if file.New {
			newFiles++
			fmt.Printf("wrote %s (new)\n", file.Path)
			continue
		}
		fmt.Printf("wrote %s\n", file.Path)
	}
	if newFiles > 0 {
		fmt.Printf("embed-types: %d new file(s); add them to version control\n", newFiles)
	}
	return nil
}

// writtenFile describes one embed-contract file written by writeContractFiles.
// New is true when the file did not exist before this write.
type writtenFile struct {
	Path string
	New  bool
}

// writeContractFiles writes every embed-contract file into outDir,
// overwriting whatever is already there. Each result reports whether the
// file was absent before the write.
func writeContractFiles(outDir string) ([]writtenFile, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("embed-types: %w", err)
	}
	names := contractFileNames()
	written := make([]writtenFile, 0, len(names))
	for _, name := range names {
		path := filepath.Join(outDir, name)
		_, statErr := os.Stat(path)
		if statErr != nil && !os.IsNotExist(statErr) {
			return nil, fmt.Errorf("embed-types: checking %s: %w", path, statErr)
		}
		isNew := os.IsNotExist(statErr)
		if err := os.WriteFile(path, contractFiles[name], 0o644); err != nil {
			return nil, fmt.Errorf("embed-types: writing %s: %w", path, err)
		}
		written = append(written, writtenFile{Path: path, New: isNew})
	}
	return written, nil
}

// checkContractFiles reports which embed-contract filenames are missing
// from outDir or differ from the embedded source, without writing.
func checkContractFiles(outDir string) ([]string, error) {
	var drifted []string
	for _, name := range contractFileNames() {
		current, err := os.ReadFile(filepath.Join(outDir, name))
		if err != nil {
			if os.IsNotExist(err) {
				drifted = append(drifted, name)
				continue
			}
			return nil, fmt.Errorf("embed-types: reading %s: %w", filepath.Join(outDir, name), err)
		}
		if !bytes.Equal(current, contractFiles[name]) {
			drifted = append(drifted, name)
		}
	}
	return drifted, nil
}

func contractFileNames() []string {
	names := make([]string, 0, len(contractFiles))
	for name := range contractFiles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

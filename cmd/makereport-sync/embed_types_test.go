package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteContractFiles(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "embed")

	written, err := writeContractFiles(outDir)
	require.NoError(t, err)
	assert.Len(t, written, len(contractFiles))

	for name, want := range contractFiles {
		got, err := os.ReadFile(filepath.Join(outDir, name))
		require.NoError(t, err)
		assert.Equal(t, want, got)
	}
}

func TestWriteContractFilesMarksNewFiles(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "embed")

	t.Run("empty directory marks every file new", func(t *testing.T) {
		written, err := writeContractFiles(outDir)
		require.NoError(t, err)
		require.Len(t, written, len(contractFiles))
		for _, file := range written {
			assert.True(t, file.New, file.Path)
		}
	})

	t.Run("rewriting the same directory marks no file new", func(t *testing.T) {
		written, err := writeContractFiles(outDir)
		require.NoError(t, err)
		require.Len(t, written, len(contractFiles))
		for _, file := range written {
			assert.False(t, file.New, file.Path)
		}
	})

	t.Run("only a deleted file is marked new on rewrite", func(t *testing.T) {
		removed := "makereport-designer-labels.ts"
		require.NoError(t, os.Remove(filepath.Join(outDir, removed)))

		written, err := writeContractFiles(outDir)
		require.NoError(t, err)
		require.Len(t, written, len(contractFiles))
		for _, file := range written {
			if filepath.Base(file.Path) == removed {
				assert.True(t, file.New, file.Path)
				continue
			}
			assert.False(t, file.New, file.Path)
		}
	})
}

func TestCheckContractFiles(t *testing.T) {
	t.Run("missing directory reports every file as drifted", func(t *testing.T) {
		drifted, err := checkContractFiles(filepath.Join(t.TempDir(), "missing"))
		require.NoError(t, err)
		assert.Len(t, drifted, len(contractFiles))
	})

	t.Run("freshly written files report no drift", func(t *testing.T) {
		outDir := t.TempDir()
		_, err := writeContractFiles(outDir)
		require.NoError(t, err)

		drifted, err := checkContractFiles(outDir)
		require.NoError(t, err)
		assert.Empty(t, drifted)
	})

	t.Run("edited file is reported as drifted", func(t *testing.T) {
		outDir := t.TempDir()
		_, err := writeContractFiles(outDir)
		require.NoError(t, err)

		edited := filepath.Join(outDir, "makereport-designer.tsx")
		require.NoError(t, os.WriteFile(edited, []byte("// edited\n"), 0o644))

		drifted, err := checkContractFiles(outDir)
		require.NoError(t, err)
		assert.Equal(t, []string{"makereport-designer.tsx"}, drifted)
	})
}

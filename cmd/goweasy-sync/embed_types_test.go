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

		edited := filepath.Join(outDir, "goweasy-designer.tsx")
		require.NoError(t, os.WriteFile(edited, []byte("// edited\n"), 0o644))

		drifted, err := checkContractFiles(outDir)
		require.NoError(t, err)
		assert.Equal(t, []string{"goweasy-designer.tsx"}, drifted)
	})
}

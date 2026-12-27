package pdf

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHideConsole(t *testing.T) {
	cmd := exec.Command("fagus", "--version")

	hideConsole(cmd)

	require.NotNil(t, cmd.SysProcAttr)
	assert.True(t, cmd.SysProcAttr.HideWindow)
	assert.Equal(t, uint32(createNoWindow), cmd.SysProcAttr.CreationFlags)
}

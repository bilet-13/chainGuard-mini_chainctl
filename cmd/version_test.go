package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionCommand(t *testing.T) {
	var out bytes.Buffer

	versionCmd.SetOut(&out)

	defer func() {
		versionCmd.SetOut(nil)
	}()

	err := ExecuteWithArgs([]string{"version"})
	require.NoError(t, err)

	output := out.String()

	assert.Contains(t, output, "version:")
}

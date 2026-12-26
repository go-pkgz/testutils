package containers

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
)

func TestStartMappedMissingPort(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	req := testcontainers.ContainerRequest{Image: "mongo:7", ExposedPorts: []string{"27017/tcp"}}
	_, err := startMapped(context.Background(), &req, "mongo", "27018")
	require.ErrorContains(t, err, "failed to get mapped port: ")

	states, err := containerStates(req.Image)
	require.NoError(t, err)
	assert.Empty(t, states, "removed after the failure")
}

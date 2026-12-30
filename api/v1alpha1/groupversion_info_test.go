package v1alpha1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestAddToScheme(t *testing.T) {
	t.Parallel()

	s := runtime.NewScheme()
	require.NoError(t, AddToScheme(s))

	kinds := []string{
		"Nexus",
		"NexusBlobStore",
		"NexusCleanupPolicy",
		"NexusRepository",
		"NexusRole",
		"NexusScript",
		"NexusUser",
	}

	for _, kind := range kinds {
		assert.True(t, s.Recognizes(GroupVersion.WithKind(kind)), kind)
		assert.True(t, s.Recognizes(GroupVersion.WithKind(kind+"List")), kind+"List")
	}

	// The API client needs the meta types of the group to list and watch.
	assert.True(t, s.Recognizes(GroupVersion.WithKind("ListOptions")))
}

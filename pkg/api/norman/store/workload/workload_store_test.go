package workload

import (
	"testing"

	"github.com/rancher/norman/types"
	"github.com/rancher/norman/types/convert"
	"github.com/rancher/norman/types/values"
	projectclient "github.com/rancher/rancher/pkg/client/generated/project/v3"
	projectschema "github.com/rancher/rancher/pkg/schemas/project.cattle.io/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	types.Store
	list    []map[string]interface{}
	updated map[string]interface{}
}

func (f *fakeStore) List(*types.APIContext, *types.Schema, *types.QueryOptions) ([]map[string]interface{}, error) {
	return f.list, nil
}

func (f *fakeStore) Update(_ *types.APIContext, _ *types.Schema, data map[string]interface{}, _ string) (map[string]interface{}, error) {
	f.updated = data
	return data, nil
}

// Both editing and redeploying a workload go through CustomizeStore.Update; neither changes
// the container images, so credentials added after the workload was created must still be applied.
func TestUpdateAddsImagePullSecretsForExistingImages(t *testing.T) {
	schemas := types.NewSchemas().AddSchemas(projectschema.Schemas)
	schemas.Schema(&projectschema.Version, projectclient.NamespacedDockerCredentialType).Store = &fakeStore{}
	schemas.Schema(&projectschema.Version, projectclient.DockerCredentialType).Store = &fakeStore{
		list: []map[string]interface{}{{
			"id":         "p-1:regcred",
			"name":       "regcred",
			"registries": map[string]interface{}{"my.registry:5000": map[string]interface{}{"username": "u"}},
		}},
	}
	apiContext := &types.APIContext{Schemas: schemas, Version: &projectschema.Version}

	existing := projectclient.Workload{
		Containers: []projectclient.Container{
			{Name: "app", Image: "my.registry:5000/app:1"},
			{Name: "sidecar", Image: "my.registry:5000/sidecar:1"},
		},
		ImagePullSecrets: []projectclient.LocalObjectReference{{Name: "other"}},
	}

	tests := map[string]func(map[string]interface{}){
		"edit": func(map[string]interface{}) {},
		"redeploy": func(data map[string]interface{}) {
			values.PutValue(data, "2026-01-01T00:00:00Z", "annotations", "cattle.io/timestamp")
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			data, err := convert.EncodeToMap(existing)
			require.NoError(t, err)
			mutate(data)

			next := &fakeStore{}
			s := &CustomizeStore{Store: next}
			_, err = s.Update(apiContext, schemas.Schema(&projectschema.Version, projectclient.DeploymentType), data, "ns:app")
			require.NoError(t, err)

			var secrets []projectclient.LocalObjectReference
			require.NoError(t, convert.ToObj(next.updated["imagePullSecrets"], &secrets))
			assert.Equal(t, []projectclient.LocalObjectReference{{Name: "other"}, {Name: "regcred"}}, secrets)
		})
	}
}

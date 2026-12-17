package schema

import "testing"

func TestRegistryCredentialMapperToInternal(t *testing.T) {
	tests := []struct {
		registry string
		wantErr  bool
	}{
		{registry: "registry.example.com"},
		{registry: "registry.example.com:5000"},
		{registry: "https://index.docker.io/v1/"},
		{registry: "registry.example.com ", wantErr: true},
		{registry: " registry.example.com", wantErr: true},
		{registry: "registry example.com", wantErr: true},
		{registry: "", wantErr: true},
		{registry: "https://", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.registry, func(t *testing.T) {
			data := map[string]interface{}{
				"kind": "dockerCredential",
				"registries": map[string]interface{}{
					tt.registry: map[string]interface{}{"username": "user", "password": "pass"},
				},
			}
			err := RegistryCredentialMapper{}.ToInternal(data)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ToInternal() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

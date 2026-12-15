package setting

import (
	"testing"

	"github.com/rancher/rancher/pkg/settings"
)

func TestValidateK8sVersionsCurrent(t *testing.T) {
	if err := settings.KubernetesVersion.Set("v1.30.1-rancher1-1"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		value   string
		wantErr bool
	}{
		{"v1.30.1-rancher1-1", false},
		{"v1.29.5-rancher1-1,v1.30.1-rancher1-1", false},
		{"v1.29.5-rancher1-1", true},
		{"v1.30.1-rancher1-1,anything", true},
		{"v1.30.1-rancher1-1,", true},
		{"v1.30.1-rancher1-1,1.29.5", true},
	}
	for _, tt := range tests {
		if err := validate(settings.KubernetesVersionsCurrent.Name, tt.value); (err != nil) != tt.wantErr {
			t.Errorf("validate(%q) error = %v, wantErr %v", tt.value, err, tt.wantErr)
		}
	}
}

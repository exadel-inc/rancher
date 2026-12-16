//go:build !windows
// +build !windows

package clean

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestIsRancherClusterScoped(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		meta metav1.ObjectMeta
		want bool
	}{
		{"norman label", metav1.ObjectMeta{Name: "x", Labels: map[string]string{"cattle.io/creator": "norman"}}, true},
		{"impersonator label", metav1.ObjectMeta{Name: "x", Labels: map[string]string{"authz.cluster.cattle.io/impersonator": "true"}}, true},
		{"impersonation role", metav1.ObjectMeta{Name: "cattle-impersonation-u-g5fxmurv3i"}, true},
		{"unlabelled impersonation user role", metav1.ObjectMeta{Name: "cattle-impersonation-user-sq82r"}, true},
		{"fleet agent role", metav1.ObjectMeta{Name: "cattle-fleet-system-fleet-agent-role"}, true},
		{"fleet agent role binding", metav1.ObjectMeta{Name: "cattle-fleet-system-fleet-agent-role-binding"}, true},
		{"unauthenticated", metav1.ObjectMeta{Name: "cattle-unauthenticated"}, true},
		{"helm-op impersonation binding", metav1.ObjectMeta{Name: "helm-op-pod-impersonation-helm-op-9vql5-xt4x2"}, true},
		{"cleanup job role", metav1.ObjectMeta{Name: "cattle-cleanup-t8nsg"}, false},
		{"unrelated", metav1.ObjectMeta{Name: "cluster-admin"}, false},
	}
	for _, tt := range tests {
		if got := isRancherClusterScoped(tt.meta); got != tt.want {
			t.Errorf("%s: isRancherClusterScoped(%q) = %v, want %v", tt.name, tt.meta.Name, got, tt.want)
		}
	}
}

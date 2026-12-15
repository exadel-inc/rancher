package service

import (
	"testing"

	"github.com/rancher/norman/types"
	"github.com/stretchr/testify/assert"
)

func TestFormatData(t *testing.T) {
	tests := []struct {
		name      string
		schemaID  string
		data      map[string]interface{}
		wantPorts bool
	}{
		{
			name:     "external name service drops ports",
			schemaID: "service",
			data: map[string]interface{}{
				"kind":  "ExternalName",
				"ports": []interface{}{map[string]interface{}{"port": int64(8080)}},
			},
		},
		{
			name:     "external name dns record gets no default port",
			schemaID: "dnsRecord",
			data:     map[string]interface{}{"kind": "ExternalName"},
		},
		{
			name:      "cluster ip dns record gets default port",
			schemaID:  "dnsRecord",
			data:      map[string]interface{}{"kind": "ClusterIP"},
			wantPorts: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			formatData(&types.Schema{ID: tt.schemaID}, tt.data)
			_, ok := tt.data["ports"]
			assert.Equal(t, tt.wantPorts, ok)
		})
	}
}

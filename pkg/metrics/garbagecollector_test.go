package metrics

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/rancher/rancher/pkg/api/steve/proxy"
)

func TestRemoveMetricsForDeletedResourceKeepsSteveClusterSessions(t *testing.T) {
	counter := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "test_total"}, []string{"clientkey"})
	live := map[string]string{"clientkey": proxy.Prefix + "c-m-live"}
	gone := map[string]string{"clientkey": proxy.Prefix + "c-m-gone"}
	counter.With(live).Inc()
	counter.With(gone).Inc()

	observed := map[string]map[interface{}][]map[string]string{}
	buildObservedLabelMaps([]interface{}{counter}, "clientkey", observed)

	removed := removeMetricsForDeletedResource(observed, map[string]bool{"c-m-live": true})
	if removed != 1 {
		t.Fatalf("expected 1 removed metric, got %d", removed)
	}
	if counter.Delete(live) != true {
		t.Fatal("metric for existing cluster was removed")
	}
}

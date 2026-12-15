package channelserver

import (
	"testing"
	"time"

	"github.com/rancher/rancher/pkg/settings"
	"github.com/stretchr/testify/assert"
)

func TestGetURLAndInterval(t *testing.T) {
	orig := settings.RkeMetadataConfig.Get()
	t.Cleanup(func() { _ = settings.RkeMetadataConfig.Set(orig) })

	tests := []struct {
		name     string
		value    string
		interval time.Duration
	}{
		{"configured", `{"refresh-interval-minutes":"30","url":"u"}`, 30 * time.Minute},
		{"zero disables refresh", `{"refresh-interval-minutes":"0","url":"u"}`, 0},
		{"negative uses default", `{"refresh-interval-minutes":"-5","url":"u"}`, 1440 * time.Minute},
		{"missing uses default", `{"url":"u"}`, 1440 * time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NoError(t, settings.RkeMetadataConfig.Set(tt.value))
			url, interval := GetURLAndInterval()
			assert.Equal(t, "u", url)
			assert.Equal(t, tt.interval, interval)
		})
	}
}

package channelserver

import (
	"context"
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

func TestDynamicSourceURL(t *testing.T) {
	orig := settings.RkeMetadataConfig.Get()
	t.Cleanup(func() { _ = settings.RkeMetadataConfig.Set(orig) })
	source := &DynamicSource{}

	assert.NoError(t, settings.RkeMetadataConfig.Set(`{"refresh-interval-minutes":"30","url":"u"}`))
	assert.Equal(t, "u", source.URL())

	assert.NoError(t, settings.RkeMetadataConfig.Set(`{"refresh-interval-minutes":"0","url":"u"}`))
	assert.Empty(t, source.URL(), "refresh disabled must not fetch the remote KDM without a request")

	RequestRemoteRefresh()
	assert.Equal(t, "u", source.URL())
	_ = Refresh(context.Background())
	assert.Empty(t, source.URL(), "a requested refresh must only apply once")
}

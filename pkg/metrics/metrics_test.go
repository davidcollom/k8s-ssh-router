package metrics

import (
	"net/http"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartMetricsServer(t *testing.T) {
	go StartMetricsServer(2113)

	req, err := http.NewRequest("GET", "http://127.0.0.1:2113/metrics", nil)
	require.NoError(t, err, "Failed to create request")

	client := &http.Client{Timeout: time.Second}
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		resp, err := client.Do(req)
		if !assert.NoError(c, err, "Failed to get response") {
			return
		}
		assert.Equal(c, http.StatusOK, resp.StatusCode, "Expected status 200")
		assert.NoError(c, resp.Body.Close())
	}, 5*time.Second, 10*time.Millisecond, "Metrics server did not become ready")
}

func TestActiveSessions(t *testing.T) {
	IncActiveSessions()
	IncActiveSessions()
	gatherers := prometheus.Gatherers{prometheus.DefaultGatherer}
	metrics, err := gatherers.Gather()
	assert.NoError(t, err, "Expected no error gathering metrics")

	var found bool
	for _, m := range metrics {
		if m.GetName() == "active_ssh_sessions" {
			assert.Equal(t, 2.0, *m.Metric[0].Gauge.Value, "Expected 2 active sessions")
			found = true
			break
		}
	}
	assert.True(t, found, "Expected active_ssh_sessions metric to be found")

	DecActiveSessions()
	metrics, err = gatherers.Gather()
	assert.NoError(t, err, "Expected no error gathering metrics")

	found = false
	for _, m := range metrics {
		if m.GetName() == "active_ssh_sessions" {
			assert.Equal(t, 1.0, *m.Metric[0].Gauge.Value, "Expected 1 active session")
			found = true
			break
		}
	}
	assert.True(t, found, "Expected active_ssh_sessions metric to be found")
}

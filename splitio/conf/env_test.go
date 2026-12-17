package conf

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyEnvironment(t *testing.T) {
	for name, value := range map[string]string{
		"SPLITD_APIKEY":                             "some",
		"SPLITD_AUTH_URL":                           "someAuthURL",
		"SPLITD_SDK_URL":                            "someSdkURL",
		"SPLITD_EVENTS_URL":                         "someEventsURL",
		"SPLITD_TELEMETRY_URL":                      "someTelemetryURL",
		"SPLITD_STREAMING_URL":                      "someStreamingURL",
		"SPLITD_STREAMING_ENABLED":                  "false",
		"SPLITD_LABELS_ENABLED":                     "false",
		"SPLITD_FEATURE_FLAGS_SPLIT_REFRESH_SECS":   "1",
		"SPLITD_FEATURE_FLAGS_SPLIT_QUEUE_SIZE":     "2",
		"SPLITD_FEATURE_FLAGS_SEGMENT_REFRESH_SECS": "3",
		"SPLITD_FEATURE_FLAGS_SEGMENT_QUEUE_SIZE":   "4",
		"SPLITD_FEATURE_FLAGS_SEGMENT_WORKER_COUNT": "5",
		"SPLITD_FEATURE_FLAGS_SEGMENT_SYNC_BUFFER":  "6",
		"SPLITD_IMPRESSIONS_MODE":                   "anotherMode",
		"SPLITD_IMPRESSIONS_REFRESH_SECS":           "7",
		"SPLITD_IMPRESSIONS_QUEUE_SIZE":             "8",
		"SPLITD_IMPRESSIONS_COUNT_REFRESH_SECS":     "9",
		"SPLITD_IMPRESSIONS_OBSERVER_SIZE":          "10",
		"SPLITD_EVENTS_REFRESH_SECS":                "11",
		"SPLITD_EVENTS_QUEUE_SIZE":                  "12",
		"SPLITD_FLAG_SETS_FILTER":                   "set1,set2",
		"SPLITD_LINK_TYPE":                          "unix-stream",
		"SPLITD_LINK_ADDRESS":                       "someLinkAddress",
		"SPLITD_LINK_SERIALIZATION":                 "msgpack",
		"SPLITD_LINK_MAX_CONNS":                     "13",
		"SPLITD_LINK_READ_TIMEOUT_MS":               "14",
		"SPLITD_LINK_WRITE_TIMEOUT_MS":              "15",
		"SPLITD_LINK_ACCEPT_TIMEOUT_MS":             "16",
		"SPLITD_LINK_BUFFER_SIZE":                   "17",
		"SPLITD_LOG_LEVEL":                          "WARNING",
		"SPLITD_LOG_OUTPUT":                         "/dev/stderr",
		"SPLITD_API_HOST":                           "someHost",
		"SPLITD_API_PORT":                           "1111",
		"SPLITD_PROFILING_ENABLE":                   "true",
		"SPLITD_PROFILING_HOST":                     "somehost",
		"SPLITD_PROFILING_PORT":                     "1234",
	} {
		t.Setenv(name, value)
	}

	var cfg Config
	cfg.PopulateWithDefaults()
	require.NoError(t, cfg.applyEnvironment())

	assert.Equal(t, "some", cfg.SDK.Apikey)
	assert.Equal(t, "someAuthURL", *cfg.SDK.URLs.Auth)
	assert.Equal(t, "someSdkURL", *cfg.SDK.URLs.SDK)
	assert.Equal(t, "someEventsURL", *cfg.SDK.URLs.Events)
	assert.Equal(t, "someTelemetryURL", *cfg.SDK.URLs.Telemetry)
	assert.Equal(t, "someStreamingURL", *cfg.SDK.URLs.Streaming)
	assert.False(t, *cfg.SDK.StreamingEnabled)
	assert.False(t, *cfg.SDK.LabelsEnabled)
	assert.Equal(t, 1, *cfg.SDK.FeatureFlags.SplitRefreshRateSeconds)
	assert.Equal(t, 2, *cfg.SDK.FeatureFlags.SplitNotificationQueueSize)
	assert.Equal(t, 3, *cfg.SDK.FeatureFlags.SegmentRefreshRateSeconds)
	assert.Equal(t, 4, *cfg.SDK.FeatureFlags.SegmentNotificationQueueSize)
	assert.Equal(t, 5, *cfg.SDK.FeatureFlags.SegmentWorkerCount)
	assert.Equal(t, 6, *cfg.SDK.FeatureFlags.SegmentWorkerBufferSize)
	assert.Equal(t, "anotherMode", *cfg.SDK.Impressions.Mode)
	assert.Equal(t, 7, *cfg.SDK.Impressions.RefreshRateSeconds)
	assert.Equal(t, 8, *cfg.SDK.Impressions.QueueSize)
	assert.Equal(t, 9, *cfg.SDK.Impressions.CountRefreshRateSeconds)
	assert.Equal(t, 10, *cfg.SDK.Impressions.ObserverSize)
	assert.Equal(t, 11, *cfg.SDK.Events.RefreshRateSeconds)
	assert.Equal(t, 12, *cfg.SDK.Events.QueueSize)
	assert.Equal(t, []string{"set1", "set2"}, cfg.SDK.FlagSetsFilter)
	assert.Equal(t, "unix-stream", *cfg.Link.Type)
	assert.Equal(t, "someLinkAddress", *cfg.Link.Address)
	assert.Equal(t, "msgpack", *cfg.Link.Serialization)
	assert.Equal(t, 13, *cfg.Link.MaxSimultaneousConns)
	assert.Equal(t, 14, *cfg.Link.ReadTimeoutMS)
	assert.Equal(t, 15, *cfg.Link.WriteTimeoutMS)
	assert.Equal(t, 16, *cfg.Link.AcceptTimeoutMS)
	assert.Equal(t, 17, *cfg.Link.BufferSize)
	assert.Equal(t, "WARNING", *cfg.Logger.Level)
	assert.Equal(t, "/dev/stderr", *cfg.Logger.Output)
	assert.Equal(t, "someHost", cfg.API.Host)
	assert.Equal(t, 1111, cfg.API.Port)
	assert.True(t, cfg.Debug.Profiling.Enable)
	assert.Equal(t, "somehost", cfg.Debug.Profiling.Host)
	assert.Equal(t, 1234, cfg.Debug.Profiling.Port)
}

func TestApplyEnvironmentRejectsInvalidValues(t *testing.T) {
	for _, name := range []string{
		"SPLITD_STREAMING_ENABLED",
		"SPLITD_LABELS_ENABLED",
		"SPLITD_FEATURE_FLAGS_SPLIT_REFRESH_SECS",
		"SPLITD_FEATURE_FLAGS_SPLIT_QUEUE_SIZE",
		"SPLITD_FEATURE_FLAGS_SEGMENT_REFRESH_SECS",
		"SPLITD_FEATURE_FLAGS_SEGMENT_QUEUE_SIZE",
		"SPLITD_FEATURE_FLAGS_SEGMENT_WORKER_COUNT",
		"SPLITD_FEATURE_FLAGS_SEGMENT_SYNC_BUFFER",
		"SPLITD_IMPRESSIONS_REFRESH_SECS",
		"SPLITD_IMPRESSIONS_QUEUE_SIZE",
		"SPLITD_IMPRESSIONS_COUNT_REFRESH_SECS",
		"SPLITD_IMPRESSIONS_OBSERVER_SIZE",
		"SPLITD_EVENTS_REFRESH_SECS",
		"SPLITD_EVENTS_QUEUE_SIZE",
		"SPLITD_LINK_MAX_CONNS",
		"SPLITD_LINK_READ_TIMEOUT_MS",
		"SPLITD_LINK_WRITE_TIMEOUT_MS",
		"SPLITD_LINK_ACCEPT_TIMEOUT_MS",
		"SPLITD_LINK_BUFFER_SIZE",
		"SPLITD_API_PORT",
		"SPLITD_PROFILING_ENABLE",
		"SPLITD_PROFILING_PORT",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(name, "not-a-number")
			var cfg Config
			cfg.PopulateWithDefaults()
			assert.ErrorContains(t, cfg.applyEnvironment(), name)
		})
	}
}

func TestReadConfigWithoutFile(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", "")
	t.Setenv("SPLITD_APIKEY", "some")
	t.Setenv("SPLITD_LINK_ADDRESS", "someLinkAddress")

	cfg, err := readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	require.NoError(t, err)
	assert.Equal(t, "some", cfg.SDK.Apikey)
	assert.Equal(t, "someLinkAddress", *cfg.Link.Address)
	assert.False(t, cfg.Link.SharedSocketPermissions)
}

func TestReadConfigContainerEnvironment(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", "")
	t.Setenv("SPLITD_APIKEY", "some")
	t.Setenv("SPLITD_LINK_ADDRESS", "someLinkAddress")
	t.Setenv("SPLITD_CONTAINER", "true")

	cfg, err := readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	require.NoError(t, err)
	assert.True(t, cfg.Link.SharedSocketPermissions)
	assert.Equal(t, "someLinkAddress", *cfg.Link.Address)
}

func TestReadConfigContainerDefaultAddress(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", "")
	t.Setenv("SPLITD_APIKEY", "some")
	unsetEnvironmentVariable(t, "SPLITD_LINK_ADDRESS")
	t.Setenv("SPLITD_CONTAINER", "true")

	cfg, err := readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	require.NoError(t, err)
	assert.Equal(t, containerLinkAddress, *cfg.Link.Address)
}

func TestReadConfigContainerEnvironmentWithYAML(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "splitd.yaml")
	require.NoError(t, os.WriteFile(filename, []byte(`sdk:
  apikey: test-key
link:
  address: /tmp/splitd.sock
`), 0600))
	t.Setenv("SPLITD_CONF_FILE", filename)
	t.Setenv("SPLITD_CONTAINER", "TRUE")

	cfg, err := ReadConfig()
	require.NoError(t, err)
	assert.True(t, cfg.Link.SharedSocketPermissions)
	assert.Equal(t, "/tmp/splitd.sock", *cfg.Link.Address)
}

func TestReadConfigRejectsMalformedContainerFlag(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", "")
	t.Setenv("SPLITD_APIKEY", "some")
	unsetEnvironmentVariable(t, "SPLITD_LINK_ADDRESS")
	t.Setenv("SPLITD_CONTAINER", "not-a-boolean")

	_, err := readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	assert.ErrorContains(t, err, "SPLITD_CONTAINER")
	assert.NotContains(t, err.Error(), "SPLITD_LINK_ADDRESS env var is mandatory")
}

func TestReadConfigWithoutFileRequiresContainerVariables(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", "")
	unsetEnvironmentVariable(t, "SPLITD_APIKEY")
	t.Setenv("SPLITD_LINK_ADDRESS", "someLinkAddress")
	_, err := readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	assert.ErrorContains(t, err, "SPLITD_APIKEY")

	t.Setenv("SPLITD_APIKEY", "some")
	unsetEnvironmentVariable(t, "SPLITD_LINK_ADDRESS")
	_, err = readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	assert.ErrorContains(t, err, "SPLITD_LINK_ADDRESS")
}

func TestReadConfigEnvironmentOverridesYAML(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "splitd.yaml")
	require.NoError(t, os.WriteFile(filename, []byte("sdk:\n  apikey: from-yaml\nlink:\n  address: /yaml/splitd.sock\n"), 0600))
	t.Setenv("SPLITD_CONF_FILE", filename)
	t.Setenv("SPLITD_APIKEY", "from-env")
	t.Setenv("SPLITD_LINK_ADDRESS", "/env/splitd.sock")

	cfg, err := ReadConfig()
	require.NoError(t, err)
	assert.Equal(t, "from-env", cfg.SDK.Apikey)
	assert.Equal(t, "/env/splitd.sock", *cfg.Link.Address)
	assert.False(t, cfg.Link.SharedSocketPermissions)
}

func TestReadConfigNullEnvironmentPreservesYAMLAddress(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "splitd.yaml")
	require.NoError(t, os.WriteFile(filename, []byte(`sdk:
  apikey: test-key
link:
  address: /yaml/splitd.sock
`), 0600))
	t.Setenv("SPLITD_CONF_FILE", filename)
	t.Setenv("SPLITD_CONTAINER", "true")
	t.Setenv("SPLITD_LINK_ADDRESS", "null")

	cfg, err := ReadConfig()
	require.NoError(t, err)
	assert.Equal(t, "/yaml/splitd.sock", *cfg.Link.Address)
}

func TestReadConfigExplicitLegacyEnvironmentAddress(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", "")
	t.Setenv("SPLITD_APIKEY", "some")
	t.Setenv("SPLITD_LINK_ADDRESS", defaultLinkAddress)
	t.Setenv("SPLITD_CONTAINER", "true")

	cfg, err := readConfig(filepath.Join(t.TempDir(), "missing.yaml"))
	require.NoError(t, err)
	assert.Equal(t, defaultLinkAddress, *cfg.Link.Address)
}

func TestReadConfigYAMLNullAddressUsesContainerDefault(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "splitd.yaml")
	require.NoError(t, os.WriteFile(filename, []byte(`sdk:
  apikey: test-key
link:
  address: null
`), 0600))
	t.Setenv("SPLITD_CONF_FILE", filename)
	t.Setenv("SPLITD_CONTAINER", "true")

	cfg, err := ReadConfig()
	require.NoError(t, err)
	assert.Equal(t, containerLinkAddress, *cfg.Link.Address)
}

func TestReadConfigRequiresExplicitFile(t *testing.T) {
	t.Setenv("SPLITD_CONF_FILE", filepath.Join(t.TempDir(), "missing.yaml"))
	t.Setenv("SPLITD_APIKEY", "some")
	t.Setenv("SPLITD_LINK_ADDRESS", "someLinkAddress")
	_, err := ReadConfig()
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestApplyEnvironmentEmptyFlagSets(t *testing.T) {
	t.Setenv("SPLITD_FLAG_SETS_FILTER", "")
	var cfg Config
	cfg.PopulateWithDefaults()
	cfg.SDK.FlagSetsFilter = []string{"old"}
	require.NoError(t, cfg.applyEnvironment())
	assert.Empty(t, cfg.SDK.FlagSetsFilter)
}

func TestParseStringLegacyYAMLForms(t *testing.T) {
	actual, err := parseYAMLString(`"127.0.0.1"`)
	assert.NoError(t, err)
	require.NotNil(t, actual)
	assert.Equal(t, "127.0.0.1", *actual)

	pointer, err := parseStringPtr(`"https://example.com/a\tb"`)
	assert.NoError(t, err)
	require.NotNil(t, pointer)
	assert.Equal(t, "https://example.com/a\tb", *pointer)

	for _, value := range []string{"null", "~", "!!null null", "# comment"} {
		t.Run(value, func(t *testing.T) {
			pointer, err := parseStringPtr(value)
			assert.NoError(t, err)
			assert.Nil(t, pointer)
		})
	}
}

func TestParseStringRejectsOnlyRawEmptyInput(t *testing.T) {
	_, err := parseStringPtr("")
	assert.Error(t, err)

	destination := "localhost"
	t.Setenv("SPLITD_PROFILING_HOST", "")
	assert.Error(t, setStringEnv("SPLITD_PROFILING_HOST", &destination))
	assert.Equal(t, "localhost", destination)

	quotedEmpty, err := parseYAMLString(`""`)
	assert.NoError(t, err)
	require.NotNil(t, quotedEmpty)
	assert.Empty(t, *quotedEmpty)
}

func TestSetStringEnvPreservesRequiredNullValues(t *testing.T) {
	for _, value := range []string{"null", "~", "!!null null", "# comment"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("SPLITD_PROFILING_HOST", value)
			destination := "localhost"
			assert.NoError(t, setStringEnv("SPLITD_PROFILING_HOST", &destination))
			assert.Equal(t, "localhost", destination)
		})
	}
}

func TestParseBoolLegacyYAMLForms(t *testing.T) {
	for value, expected := range map[string]bool{
		"y": true, "yes": true, "on": true, "true": true,
		"n": false, "no": false, "off": false, "false": false,
	} {
		t.Run(value, func(t *testing.T) {
			actual, err := parseBool(value)
			assert.NoError(t, err)
			assert.Equal(t, expected, actual)
		})
	}
}

func TestParseBoolRejectsNullScalars(t *testing.T) {
	for _, value := range []string{"", "null", "~", "!!null null", "# comment"} {
		t.Run(value, func(t *testing.T) {
			_, err := parseBool(value)
			assert.Error(t, err)
		})
	}
}

func TestParseIntLegacyYAMLForms(t *testing.T) {
	for value, expected := range map[string]int{" 8887 ": 8887, "0x20": 32, "020": 16} {
		t.Run(value, func(t *testing.T) {
			actual, err := parseInt(value)
			assert.NoError(t, err)
			assert.Equal(t, expected, actual)
		})
	}
	for _, value := range []string{"", "null", "~", "!!null null", "# comment"} {
		t.Run(value, func(t *testing.T) {
			_, err := parseInt(value)
			assert.Error(t, err)
		})
	}
}

func unsetEnvironmentVariable(t *testing.T, name string) {
	t.Helper()
	value, ok := os.LookupEnv(name)
	require.NoError(t, os.Unsetenv(name))
	t.Cleanup(func() {
		if ok {
			require.NoError(t, os.Setenv(name, value))
		} else {
			require.NoError(t, os.Unsetenv(name))
		}
	})
}

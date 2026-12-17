package conf

import (
	"fmt"
	"os"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

func (c *Config) applyEnvironment() error {
	for _, setter := range []func() error{
		func() error { return setStringEnv("SPLITD_APIKEY", &c.SDK.Apikey) },
		func() error { return setEnv("SPLITD_AUTH_URL", &c.SDK.URLs.Auth, parseStringPtr) },
		func() error { return setEnv("SPLITD_SDK_URL", &c.SDK.URLs.SDK, parseStringPtr) },
		func() error { return setEnv("SPLITD_EVENTS_URL", &c.SDK.URLs.Events, parseStringPtr) },
		func() error { return setEnv("SPLITD_TELEMETRY_URL", &c.SDK.URLs.Telemetry, parseStringPtr) },
		func() error { return setEnv("SPLITD_STREAMING_URL", &c.SDK.URLs.Streaming, parseStringPtr) },
		func() error { return setEnv("SPLITD_STREAMING_ENABLED", &c.SDK.StreamingEnabled, parseBoolPtr) },
		func() error { return setEnv("SPLITD_LABELS_ENABLED", &c.SDK.LabelsEnabled, parseBoolPtr) },
		func() error {
			return setEnv("SPLITD_FEATURE_FLAGS_SPLIT_REFRESH_SECS", &c.SDK.FeatureFlags.SplitRefreshRateSeconds, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_FEATURE_FLAGS_SPLIT_QUEUE_SIZE", &c.SDK.FeatureFlags.SplitNotificationQueueSize, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_FEATURE_FLAGS_SEGMENT_REFRESH_SECS", &c.SDK.FeatureFlags.SegmentRefreshRateSeconds, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_FEATURE_FLAGS_SEGMENT_QUEUE_SIZE", &c.SDK.FeatureFlags.SegmentNotificationQueueSize, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_FEATURE_FLAGS_SEGMENT_WORKER_COUNT", &c.SDK.FeatureFlags.SegmentWorkerCount, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_FEATURE_FLAGS_SEGMENT_SYNC_BUFFER", &c.SDK.FeatureFlags.SegmentWorkerBufferSize, parseIntPtr)
		},
		func() error { return setEnv("SPLITD_IMPRESSIONS_MODE", &c.SDK.Impressions.Mode, parseStringPtr) },
		func() error {
			return setEnv("SPLITD_IMPRESSIONS_REFRESH_SECS", &c.SDK.Impressions.RefreshRateSeconds, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_IMPRESSIONS_QUEUE_SIZE", &c.SDK.Impressions.QueueSize, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_IMPRESSIONS_COUNT_REFRESH_SECS", &c.SDK.Impressions.CountRefreshRateSeconds, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_IMPRESSIONS_OBSERVER_SIZE", &c.SDK.Impressions.ObserverSize, parseIntPtr)
		},
		func() error {
			return setEnv("SPLITD_EVENTS_REFRESH_SECS", &c.SDK.Events.RefreshRateSeconds, parseIntPtr)
		},
		func() error { return setEnv("SPLITD_EVENTS_QUEUE_SIZE", &c.SDK.Events.QueueSize, parseIntPtr) },
		func() error { return setEnv("SPLITD_FLAG_SETS_FILTER", &c.SDK.FlagSetsFilter, parseStringSlice) },
		func() error { return setEnv("SPLITD_LINK_TYPE", &c.Link.Type, parseStringPtr) },
		func() error { return setEnv("SPLITD_LINK_ADDRESS", &c.Link.Address, parseStringPtr) },
		func() error { return setEnv("SPLITD_LINK_SERIALIZATION", &c.Link.Serialization, parseStringPtr) },
		func() error { return setEnv("SPLITD_LINK_MAX_CONNS", &c.Link.MaxSimultaneousConns, parseIntPtr) },
		func() error { return setEnv("SPLITD_LINK_READ_TIMEOUT_MS", &c.Link.ReadTimeoutMS, parseIntPtr) },
		func() error { return setEnv("SPLITD_LINK_WRITE_TIMEOUT_MS", &c.Link.WriteTimeoutMS, parseIntPtr) },
		func() error { return setEnv("SPLITD_LINK_ACCEPT_TIMEOUT_MS", &c.Link.AcceptTimeoutMS, parseIntPtr) },
		func() error { return setEnv("SPLITD_LINK_BUFFER_SIZE", &c.Link.BufferSize, parseIntPtr) },
		func() error { return setEnv("SPLITD_LOG_LEVEL", &c.Logger.Level, parseStringPtr) },
		func() error { return setEnv("SPLITD_LOG_OUTPUT", &c.Logger.Output, parseStringPtr) },
		func() error { return setStringEnv("SPLITD_API_HOST", &c.API.Host) },
		func() error { return setEnv("SPLITD_API_PORT", &c.API.Port, parseInt) },
		func() error { return setEnv("SPLITD_PROFILING_ENABLE", &c.Debug.Profiling.Enable, parseBool) },
		func() error { return setStringEnv("SPLITD_PROFILING_HOST", &c.Debug.Profiling.Host) },
		func() error { return setEnv("SPLITD_PROFILING_PORT", &c.Debug.Profiling.Port, parseInt) },
	} {
		if err := setter(); err != nil {
			return err
		}
	}
	if raw, ok := os.LookupEnv("SPLITD_LINK_ADDRESS"); ok {
		address, err := parseYAMLString(raw)
		if err != nil {
			return fmt.Errorf("invalid SPLITD_LINK_ADDRESS: %w", err)
		}
		if address != nil {
			c.linkAddressConfigured = true
		}
	}
	if raw, ok := os.LookupEnv("SPLITD_CONTAINER"); ok {
		container, err := parseBool(raw)
		if err != nil {
			return fmt.Errorf("invalid SPLITD_CONTAINER: %w", err)
		}
		c.Link.SharedSocketPermissions = container
	}
	return nil
}

func setEnv[T any](name string, destination *T, parse func(string) (T, error)) error {
	value, ok := os.LookupEnv(name)
	if !ok {
		return nil
	}
	parsed, err := parse(value)
	if err != nil {
		return fmt.Errorf("invalid %s: %w", name, err)
	}
	parsedValue := reflect.ValueOf(parsed)
	if parsedValue.Kind() == reflect.Ptr && parsedValue.IsNil() {
		return nil
	}
	*destination = parsed
	return nil
}

func setStringEnv(name string, destination *string) error {
	raw, ok := os.LookupEnv(name)
	if !ok {
		return nil
	}
	parsed, err := parseYAMLString(raw)
	if err != nil {
		return fmt.Errorf("invalid %s: %w", name, err)
	}
	if parsed != nil {
		*destination = *parsed
	}
	return nil
}

func parseStringPtr(value string) (*string, error) {
	return parseYAMLString(value)
}

func parseYAMLString(value string) (*string, error) {
	if value == "" {
		return nil, fmt.Errorf("YAML string value is empty")
	}
	node, err := parseYAMLScalar(value)
	if err != nil || node == nil || node.Tag == "!!null" {
		return nil, err
	}
	var parsed string
	if err := node.Decode(&parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseBool(value string) (bool, error) {
	node, err := parseYAMLScalar(value)
	if err != nil {
		return false, err
	}
	if err := requireYAMLValue(node); err != nil {
		return false, err
	}
	var parsed bool
	err = node.Decode(&parsed)
	return parsed, err
}

func parseBoolPtr(value string) (*bool, error) {
	parsed, err := parseBool(value)
	return &parsed, err
}

func parseInt(value string) (int, error) {
	node, err := parseYAMLScalar(value)
	if err != nil {
		return 0, err
	}
	if err := requireYAMLValue(node); err != nil {
		return 0, err
	}
	var parsed int
	err = node.Decode(&parsed)
	return parsed, err
}

func parseYAMLScalar(value string) (*yaml.Node, error) {
	var document yaml.Node
	if err := yaml.Unmarshal([]byte(value), &document); err != nil {
		return nil, err
	}
	if len(document.Content) == 0 {
		return nil, nil
	}
	node := document.Content[0]
	if node.Kind != yaml.ScalarNode {
		return nil, fmt.Errorf("YAML value must be a scalar")
	}
	return node, nil
}

func requireYAMLValue(node *yaml.Node) error {
	if node == nil || node.Tag == "!!null" {
		return fmt.Errorf("YAML value is null or empty")
	}
	return nil
}

func parseIntPtr(value string) (*int, error) {
	parsed, err := parseInt(value)
	return &parsed, err
}

func parseStringSlice(value string) ([]string, error) {
	if value == "" {
		return []string{}, nil
	}
	return strings.Split(value, ","), nil
}

package slog

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestLogConfigDecodesJSONAndYAML(t *testing.T) {
	jsonConfig := `{"log":{"name":"connector","level":-1,"dir":"./logs","console":true,"file":false,"rotate":{"max_size":200,"max_age":7,"max_backups":20}}}`
	yamlConfig := "log:\n  name: connector\n  level: -1\n  dir: ./logs\n  console: true\n  file: false\n  rotate:\n    max_size: 200\n    max_age: 7\n    max_backups: 20\n"
	for _, tc := range []struct {
		name, raw string
		decode    func([]byte, any) error
	}{{"json", jsonConfig, json.Unmarshal}, {"yaml", yamlConfig, yaml.Unmarshal}} {
		t.Run(tc.name, func(t *testing.T) {
			var config struct {
				Log LogConfig `json:"log" yaml:"log"`
			}
			if err := tc.decode([]byte(tc.raw), &config); err != nil {
				t.Fatal(err)
			}
			got := config.Log
			if got.Name != "connector" || got.Level != -1 || got.Dir != "./logs" || !got.Console || got.File || got.RotateConfig == nil || *got.RotateConfig != (RotateConfig{MaxSize: 200, MaxAge: 7, MaxBackups: 20}) {
				t.Fatalf("configuration was not decoded: %+v", got)
			}
		})
	}
}

func TestGetRotateConfigs(t *testing.T) {
	t.Run("All rotateConfigs are set", func(t *testing.T) {
		// Create a sample LogConfig
		config := &LogConfig{
			RotateConfig: &RotateConfig{
				MaxSize:    100,
				MaxAge:     30,
				MaxBackups: 5,
				Compress:   true,
			},
			DebugRotate: &RotateConfig{
				MaxSize:    50,
				MaxAge:     7,
				MaxBackups: 3,
				Compress:   false,
			},
			OutputRotate: &RotateConfig{
				MaxSize:    150,
				MaxAge:     14,
				MaxBackups: 2,
				Compress:   true,
			},
			ErrorRotate: &RotateConfig{
				MaxSize:    80,
				MaxAge:     21,
				MaxBackups: 4,
				Compress:   false,
			},
		}

		// Call the function
		debugConfig, outputConfig, errorConfig := GetRotateConfigs(config)

		// Assert the returned values
		if config.DebugRotate != debugConfig {
			t.Errorf("Expected debugConfig to be %v, but got %v", config.DebugRotate, debugConfig)
		}

		if config.OutputRotate != outputConfig {
			t.Errorf("Expected outputConfig to be %v, but got %v", config.OutputRotate, outputConfig)
		}

		if config.ErrorRotate != errorConfig {
			t.Errorf("Expected errorConfig to be %v, but got %v", config.ErrorRotate, errorConfig)
		}
	})

	t.Run("All rotateConfigs are nil", func(t *testing.T) {
		// Create a sample LogConfig
		config := &LogConfig{}

		// Call the function
		debugConfig, outputConfig, errorConfig := GetRotateConfigs(config)

		// Assert the returned values
		if debugConfig != defaultRotateConfig {
			t.Errorf("Expected debugConfig to be %v, but got %v", defaultRotateConfig, debugConfig)
		}

		if outputConfig != defaultRotateConfig {
			t.Errorf("Expected outputConfig to be %v, but got %v", defaultRotateConfig, outputConfig)
		}

		if errorConfig != defaultRotateConfig {
			t.Errorf("Expected errorConfig to be %v, but got %v", defaultRotateConfig, errorConfig)
		}
	})

	t.Run("Basic rotateConfig is set", func(t *testing.T) {
		// Create a sample LogConfig
		config := &LogConfig{
			RotateConfig: &RotateConfig{
				MaxSize:    100,
				MaxAge:     30,
				MaxBackups: 5,
				Compress:   true,
			},
		}

		// Call the function
		debugConfig, outputConfig, errorConfig := GetRotateConfigs(config)

		// Assert the returned values
		if config.RotateConfig != debugConfig {
			t.Errorf("Expected debugConfig to be %v, but got %v", config.RotateConfig, debugConfig)
		}

		if config.RotateConfig != outputConfig {
			t.Errorf("Expected outputConfig to be %v, but got %v", config.RotateConfig, outputConfig)
		}

		if config.RotateConfig != errorConfig {
			t.Errorf("Expected errorConfig to be %v, but got %v", config.RotateConfig, errorConfig)
		}
	})
}

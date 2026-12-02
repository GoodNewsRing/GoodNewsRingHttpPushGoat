package config

import (
	"strconv"
	"testing"
)

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("SERVER_PORT", "")
	t.Setenv("LOG_LEVEL", "")

	LoadConfig()

	if AppConfig == nil {
		t.Fatal("AppConfig should not be nil after LoadConfig")
	}
	if AppConfig.ServerPort != 62570 {
		t.Errorf("default ServerPort = %d, want 62570", AppConfig.ServerPort)
	}
	if AppConfig.LogLevel != "info" {
		t.Errorf("default LogLevel = %q, want info", AppConfig.LogLevel)
	}
	if got := GetServerAddr(); got != ":62570" {
		t.Errorf("GetServerAddr() = %q, want :62570", got)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv("SERVER_PORT", "18080")
	t.Setenv("LOG_LEVEL", "debug")

	LoadConfig()

	if AppConfig.ServerPort != 18080 {
		t.Errorf("ServerPort = %d, want 18080", AppConfig.ServerPort)
	}
	if AppConfig.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", AppConfig.LogLevel)
	}
}

func TestLoadConfigInvalidPortFallsBack(t *testing.T) {
	t.Setenv("SERVER_PORT", "not-a-number")

	LoadConfig()

	if AppConfig.ServerPort != 62570 {
		t.Errorf("invalid SERVER_PORT should fall back to 62570, got %d", AppConfig.ServerPort)
	}
}

func TestGetServerAddr(t *testing.T) {
	AppConfig = &Config{ServerPort: 9999}
	if got := GetServerAddr(); got != ":"+strconv.Itoa(9999) {
		t.Errorf("GetServerAddr() = %q, want :9999", got)
	}
}

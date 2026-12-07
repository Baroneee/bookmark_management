package api

import "testing"

func TestNewConfigEnvironmentValues(t *testing.T) {
	t.Setenv("APP_NAME", "test-service")
	t.Setenv("APP_PORT", "9090")
	t.Setenv("INSTANCE_ID", "test-instance")
	t.Setenv("APP_BASE_PATH", "/api")

	cfg, err := NewConfig()
	if err != nil {
		t.Fatalf("NewConfig() error = %v", err)
	}
	if cfg.ServiceName != "test-service" || cfg.AppPort != 9090 || cfg.InstanceID != "test-instance" || cfg.BasePath != "/api" {
		t.Errorf("NewConfig() returned unexpected configuration: %+v", cfg)
	}
}

func TestNewConfigRejectsInvalidPort(t *testing.T) {
	t.Setenv("APP_PORT", "not-a-number")
	if _, err := NewConfig(); err == nil {
		t.Fatal("NewConfig() expected an error for an invalid APP_PORT")
	}
}

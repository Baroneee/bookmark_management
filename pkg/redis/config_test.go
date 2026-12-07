package redis

import "testing"

func TestNewConfigDefaults(t *testing.T) {
	cfg, err := newConfig("REDISTEST")
	if err != nil {
		t.Fatalf("newConfig() error = %v", err)
	}
	if cfg.Address != "localhost:6379" || cfg.Password != "" || cfg.DB != 0 {
		t.Errorf("unexpected default Redis config: %+v", cfg)
	}
}

func TestNewConfigEnvironmentOverrides(t *testing.T) {
	t.Setenv("REDISTEST_REDIS_ADDR", "redis.example:6380")
	t.Setenv("REDISTEST_REDIS_PASSWORD", "secret")
	t.Setenv("REDISTEST_REDIS_DB", "2")

	cfg, err := newConfig("REDISTEST")
	if err != nil {
		t.Fatalf("newConfig() error = %v", err)
	}
	if cfg.Address != "redis.example:6380" || cfg.Password != "secret" || cfg.DB != 2 {
		t.Errorf("environment values were not applied: %+v", cfg)
	}
}

func TestNewClientUsesEnvironmentConfiguration(t *testing.T) {
	t.Setenv("REDISTEST_REDIS_ADDR", "redis.example:6380")
	t.Setenv("REDISTEST_REDIS_PASSWORD", "secret")
	t.Setenv("REDISTEST_REDIS_DB", "3")

	client, err := NewClient("REDISTEST")
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer client.Close()

	options := client.Options()
	if options.Addr != "redis.example:6380" || options.Password != "secret" || options.DB != 3 {
		t.Errorf("client options do not match environment config: %+v", options)
	}
}

func TestNewConfigRejectsInvalidDatabaseNumber(t *testing.T) {
	t.Setenv("REDISTEST_REDIS_DB", "not-a-number")
	if _, err := newConfig("REDISTEST"); err == nil {
		t.Fatal("newConfig() expected an error for an invalid Redis DB number")
	}
}

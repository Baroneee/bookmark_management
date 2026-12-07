package sqldb

import "testing"

func TestNewConfigDefaultsAndDSN(t *testing.T) {
	cfg, err := newConfig("SQLTEST")
	if err != nil {
		t.Fatalf("newConfig() error = %v", err)
	}
	wantDSN := "host=localhost port=5432 user=admin password=admin dbname=bookmark sslmode=disable TimeZone=UTC"
	if got := cfg.GetDSN(); got != wantDSN {
		t.Errorf("GetDSN() = %q, want %q", got, wantDSN)
	}
}

func TestNewConfigEnvironmentOverrides(t *testing.T) {
	t.Setenv("SQLTEST_DB_HOST", "postgres.example")
	t.Setenv("SQLTEST_DB_PORT", "5433")
	t.Setenv("SQLTEST_DB_USER", "app")
	t.Setenv("SQLTEST_DB_PASS", "secret")
	t.Setenv("SQLTEST_DB_NAME", "appdb")
	t.Setenv("SQLTEST_DB_SSL_MODE", "require")
	t.Setenv("SQLTEST_DB_TIME_ZONE", "Asia/Ho_Chi_Minh")

	cfg, err := newConfig("SQLTEST")
	if err != nil {
		t.Fatalf("newConfig() error = %v", err)
	}
	wantDSN := "host=postgres.example port=5433 user=app password=secret dbname=appdb sslmode=require TimeZone=Asia/Ho_Chi_Minh"
	if got := cfg.GetDSN(); got != wantDSN {
		t.Errorf("GetDSN() = %q, want %q", got, wantDSN)
	}
}

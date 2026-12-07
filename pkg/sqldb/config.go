package sqldb

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type config struct {
	Host    string `default:"localhost" envconfig:"DB_HOST"`
	Port    string `default:"5432" envconfig:"DB_PORT"`
	User    string `default:"admin" envconfig:"DB_USER"`
	Pass    string `default:"admin" envconfig:"DB_PASS"`
	DBName  string `default:"bookmark" envconfig:"DB_NAME"`
	SSLMode string `default:"disable" envconfig:"DB_SSL_MODE"`
	TimeZone string `default:"UTC" envconfig:"DB_TIME_ZONE"`
}

func newConfig(envPrefix string) (*config, error) {
	cfg := &config{}
	err := envconfig.Process(envPrefix, cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

func (config *config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		config.Host, config.Port, config.User, config.Pass, config.DBName, config.SSLMode, config.TimeZone)
}

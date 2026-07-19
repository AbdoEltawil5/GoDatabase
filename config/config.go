package config

import "time"

type DatabaseConfig struct {
	ConnectionString string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration

	AutoMigrate bool
}

type Config struct {
	Database DatabaseConfig
}

func Load() (Config, error) {

	config := Config{
		Database: DatabaseConfig{
			ConnectionString: "host=localhost port=5432 user=admin password=secret dbname=whatsapp_db sslmode=disable",
			MaxOpenConns:     25,
			MaxIdleConns:     25,
			ConnMaxLifetime:  5 * time.Minute,

			AutoMigrate: true,
		},
	}

	return config, nil
}

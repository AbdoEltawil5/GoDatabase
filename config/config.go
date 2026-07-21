package config

import "time"

type DatabaseConfig struct {
	ConnectionString string
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  time.Duration

	AutoMigrate bool
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type WhatsAppConfig struct {
	BaseURL       string
	PhoneNumberId string
	AccessToken   string
}

type Config struct {
	Database DatabaseConfig
	Redis    RedisConfig
	WhatsApp WhatsAppConfig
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
		Redis: RedisConfig{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		},
		WhatsApp: WhatsAppConfig{
			BaseURL:       "http://localhost:8080/v20.0",
			PhoneNumberId: "222222222222222",
			AccessToken:   "",
		},
	}

	return config, nil
}

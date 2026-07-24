package config

import "os"

// Load reads optional development environment values, parses typed configuration, builds the database URL when necessary, and validates the final configuration.
func Load() (Config, error) {
	if err := loadDotEnv(".env"); err != nil {
		return Config{}, err
	}

	cfg := Config{
		App: AppConfig{
			Environment: env("APP_ENV", "development"),
			Port:        env("APP_PORT", "8080"),
			LogLevel:    env("APP_LOG_LEVEL", "info"),
		},
		Database: DatabaseConfig{URL: os.Getenv("DATABASE_URL")},
		JWT: JWTConfig{
			Issuer:        env("JWT_ISSUER", "halogold-backend"),
			AccessSecret:  os.Getenv("JWT_ACCESS_SECRET"),
			RefreshSecret: os.Getenv("JWT_REFRESH_SECRET"),
		},
		Seed: SeedConfig{
			AdminName:     env("SEED_ADMIN_NAME", "Nur Faid"),
			AdminEmail:    env("SEED_ADMIN_EMAIL", "nur.faid@kzquandary.com"),
			AdminPassword: env("SEED_ADMIN_PASSWORD", "Admin123!"),
		},
	}

	var err error
	if cfg.App.ReadTimeout, err = durationEnv("APP_READ_TIMEOUT", "10s"); err != nil {
		return Config{}, err
	}
	if cfg.App.WriteTimeout, err = durationEnv("APP_WRITE_TIMEOUT", "15s"); err != nil {
		return Config{}, err
	}
	if cfg.App.ShutdownTimeout, err = durationEnv("APP_SHUTDOWN_TIMEOUT", "10s"); err != nil {
		return Config{}, err
	}
	if cfg.Database.MaxConnLifetime, err = durationEnv("DB_MAX_CONN_LIFETIME", "30m"); err != nil {
		return Config{}, err
	}
	if cfg.Database.MaxConnIdleTime, err = durationEnv("DB_MAX_CONN_IDLE_TIME", "5m"); err != nil {
		return Config{}, err
	}
	if cfg.JWT.AccessDuration, err = durationEnv("JWT_ACCESS_DURATION", "15m"); err != nil {
		return Config{}, err
	}
	if cfg.JWT.RefreshDuration, err = durationEnv("JWT_REFRESH_DURATION", "168h"); err != nil {
		return Config{}, err
	}
	if cfg.Database.MaxConnections, err = int32Env("DB_MAX_CONNECTIONS", 20); err != nil {
		return Config{}, err
	}
	if cfg.Database.MinConnections, err = int32Env("DB_MIN_CONNECTIONS", 2); err != nil {
		return Config{}, err
	}
	if cfg.Seed.GoldBuyPrice, err = int64Env("SEED_GOLD_BUY_PRICE", 1_945_200); err != nil {
		return Config{}, err
	}
	if cfg.Seed.GoldBuybackPrice, err = int64Env("SEED_GOLD_BUYBACK_PRICE", 1_900_000); err != nil {
		return Config{}, err
	}

	if cfg.Database.URL == "" {
		cfg.Database.URL = buildDatabaseURL()
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

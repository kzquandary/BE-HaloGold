package config

import "time"

// Config stores typed configuration for its application subsystem.
type Config struct {
	App      AppConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Seed     SeedConfig
}

// AppConfig stores typed configuration for its application subsystem.
type AppConfig struct {
	Environment     string
	Port            string
	LogLevel        string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// DatabaseConfig stores typed configuration for its application subsystem.
type DatabaseConfig struct {
	URL             string
	MaxConnections  int32
	MinConnections  int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// JWTConfig stores typed configuration for its application subsystem.
type JWTConfig struct {
	Issuer          string
	AccessSecret    string
	RefreshSecret   string
	AccessDuration  time.Duration
	RefreshDuration time.Duration
}

// SeedConfig stores typed configuration for its application subsystem.
type SeedConfig struct {
	AdminName        string
	AdminEmail       string
	AdminPassword    string
	GoldBuyPrice     int64
	GoldBuybackPrice int64
}

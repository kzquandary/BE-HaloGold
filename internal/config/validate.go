package config

import "fmt"

// Validate rejects missing, unsafe, or internally inconsistent configuration before external resources are opened.
func (c Config) Validate() error {
	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL or DB_* settings are required")
	}
	if c.Database.MinConnections < 0 || c.Database.MaxConnections < 1 {
		return fmt.Errorf("database connection limits must be positive")
	}
	if c.Database.MinConnections > c.Database.MaxConnections {
		return fmt.Errorf("DB_MIN_CONNECTIONS cannot exceed DB_MAX_CONNECTIONS")
	}
	if len(c.JWT.AccessSecret) < 32 {
		return fmt.Errorf("JWT_ACCESS_SECRET must contain at least 32 characters")
	}
	if len(c.JWT.RefreshSecret) < 32 {
		return fmt.Errorf("JWT_REFRESH_SECRET must contain at least 32 characters")
	}
	if c.JWT.AccessSecret == c.JWT.RefreshSecret {
		return fmt.Errorf("JWT access and refresh secrets must be different")
	}
	if c.JWT.AccessDuration <= 0 || c.JWT.RefreshDuration <= 0 {
		return fmt.Errorf("JWT durations must be positive")
	}
	if c.JWT.AccessDuration >= c.JWT.RefreshDuration {
		return fmt.Errorf("JWT access duration must be shorter than refresh duration")
	}
	if c.Seed.GoldBuyPrice <= 0 || c.Seed.GoldBuybackPrice <= 0 {
		return fmt.Errorf("seed gold prices must be positive")
	}
	if c.Seed.GoldBuybackPrice > c.Seed.GoldBuyPrice {
		return fmt.Errorf("seed buyback price cannot exceed buy price")
	}
	return nil
}

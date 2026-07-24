package entity

import "time"

// GoldPrice is a framework-independent domain entity used by HaloGold business rules.
type GoldPrice struct {
	ID           int64
	BuyPrice     int64
	BuybackPrice int64
	Currency     string
	Unit         string
	EffectiveAt  time.Time
	IsActive     bool
	CreatedBy    *int64
	CreatedAt    time.Time
}

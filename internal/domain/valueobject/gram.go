package valueobject

import (
	"fmt"
	"strconv"
	"strings"
)

// Gram stores gold weight in ten-thousandths of a gram. The fixed-point model
// prevents binary floating-point drift in monetary transaction calculations.
type Gram int64

// GramScale defines how many fixed-point units represent one gram.
const GramScale int64 = 10_000

// NewGramFromUnits creates a Gram from already validated fixed-point units.
// Boundary adapters should use ParseGram for untrusted decimal input.
func NewGramFromUnits(units int64) Gram { return Gram(units) }

// ParseGram converts a decimal string into four-decimal fixed-point units
// without using floating-point arithmetic. Values with more than four decimal
// places or values outside int64 capacity are rejected.
func ParseGram(value string) (Gram, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, fmt.Errorf("gram is required")
	}

	negative := strings.HasPrefix(value, "-")
	if negative {
		value = strings.TrimPrefix(value, "-")
	}
	if value == "" || strings.HasPrefix(value, "+") || strings.HasPrefix(value, "-") {
		return 0, fmt.Errorf("invalid gram value")
	}

	parts := strings.Split(value, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("invalid gram value")
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid gram value: %w", err)
	}

	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	if len(fraction) > 4 {
		return 0, fmt.Errorf("gram supports at most four decimal places")
	}
	fraction += strings.Repeat("0", 4-len(fraction))

	frac := int64(0)
	if fraction != "" {
		frac, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid gram value: %w", err)
		}
	}
	if whole > (1<<63-1-frac)/GramScale {
		return 0, fmt.Errorf("gram value is too large")
	}

	units := whole*GramScale + frac
	if negative {
		units = -units
	}
	return Gram(units), nil
}

// Units returns the raw fixed-point units where 10,000 units equal one gram.
func (g Gram) Units() int64 { return int64(g) }

// IsPositive reports whether the gram value is greater than zero.
func (g Gram) IsPositive() bool { return g > 0 }

// Add returns the sum of two fixed-point gram values.
func (g Gram) Add(other Gram) Gram { return g + other }

// Sub returns the difference between two fixed-point gram values.
func (g Gram) Sub(other Gram) Gram { return g - other }

// LessThan reports whether this gram value is smaller than another value.
func (g Gram) LessThan(other Gram) bool { return g < other }

// Equal reports whether two fixed-point gram values contain identical units.
func (g Gram) Equal(other Gram) bool { return g == other }

// String formats the fixed-point value with exactly four fractional digits.
// The implementation also safely handles math.MinInt64.
func (g Gram) String() string {
	units := int64(g)
	sign := ""
	absolute := uint64(units)
	if units < 0 {
		sign = "-"
		// Convert through two's complement so math.MinInt64 is handled safely.
		absolute = uint64(-(units + 1)) + 1
	}
	return fmt.Sprintf("%s%d.%04d", sign, absolute/uint64(GramScale), absolute%uint64(GramScale))
}

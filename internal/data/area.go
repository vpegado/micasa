package data

import (
	"fmt"
)

const (
	UnitSqFt = "ft2"
	UnitM2   = "m2"
	// SqftPerM2 is the multiplier to convert square meters to square feet.
	SqftPerM2 = 10.7639104
)

// ToSquareFeet returns the area in square feet regardless of stored unit.
func (a Area) ToSquareFeet() float64 {
	if a.Unit == UnitM2 {
		return a.Amount * SqftPerM2
	}
	return a.Amount
}

// ToSquareMeters returns the area in square meters regardless of stored unit.
func (a Area) ToSquareMeters() float64 {
	if a.Unit == UnitSqFt {
		return a.Amount / SqftPerM2
	}
	return a.Amount
}

// Format returns a human-friendly string formatted to the requested unit.
// If unit is empty or unrecognized, it defaults to square feet.
func (a Area) Format(unit string) string {
	switch unit {
	case UnitM2:
		return fmt.Sprintf("%.2f m²", a.ToSquareMeters())
	default:
		// show no decimals for typical sqft values but keep one if fractional
		v := a.ToSquareFeet()
		if v == float64(int64(v)) {
			return fmt.Sprintf("%d ft²", int64(v))
		}
		return fmt.Sprintf("%.1f ft²", v)
	}
}

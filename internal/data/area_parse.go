package data

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var areaRe = regexp.MustCompile(`(?i)^\s*([0-9][0-9,_.]*?(?:\.[0-9]+)?)\s*(m2|m²|sqm|sq\s?m|ft2|ft²|sqft|sq\s?ft)?\s*$`)

// ParseOptionalArea accepts values like "1820", "169 m2", "1,820 sqft".
// Empty input returns zero Area (Amount 0, Unit "").
func ParseOptionalArea(input string) (Area, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return Area{}, nil
	}
	m := areaRe.FindStringSubmatch(trimmed)
	if m == nil {
		return Area{}, fmt.Errorf("invalid area value")
	}
	numStr := strings.ReplaceAll(m[1], ",", "")
	numStr = strings.ReplaceAll(numStr, "_", "")
	numStr = strings.ReplaceAll(numStr, ".", ".")
	v, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return Area{}, fmt.Errorf("invalid area number")
	}
	unitRaw := strings.ToLower(strings.TrimSpace(m[2]))
	var unit string
	switch unitRaw {
	case "m2", "m²", "sqm", "sq m":
		unit = "m2"
	case "ft2", "ft²", "sqft", "sq ft":
		unit = "ft2"
	case "":
		unit = "ft2" // default historic behaviour
	default:
		unit = "ft2"
	}
	return Area{Amount: v, Unit: unit}, nil
}

package data

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseOptionalArea(t *testing.T) {
	tests := []struct {
		input    string
		wantAmt  float64
		wantUnit string
		wantErr  bool
	}{
		{"", 0, "", false},
		{"1820", 1820, "ft2", false},
		{"1,820", 1820, "ft2", false},
		{"169 m2", 169, "m2", false},
		{"169 m²", 169, "m2", false},
		{"12.5 m2", 12.5, "m2", false},
		{"1820 sqft", 1820, "ft2", false},
		{"1820 ft²", 1820, "ft2", false},
		{"foo", 0, "", true},
		{"12..3", 0, "", true},
	}

	for _, tc := range tests {
		got, err := ParseOptionalArea(tc.input)
		if tc.wantErr {
			require.Error(t, err, "input %q should have errored", tc.input)
			continue
		}
		require.NoError(t, err, "input %q should parse", tc.input)
		require.InDelta(t, tc.wantAmt, got.Amount, 1e-9, "amount mismatch for %q", tc.input)
		require.Equal(t, tc.wantUnit, got.Unit, "unit mismatch for %q", tc.input)
	}
}

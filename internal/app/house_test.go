// Copyright 2026 Phillip Cloud
// Licensed under the Apache License, Version 2.0

package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAreaLabel(t *testing.T) {
	// zero value should be empty
	assert.Empty(t, areaLabel(0))

	// basic formatting
	got := areaLabel(1000)
	// 1000 ft² = 92.903 m² → rounds to 93
	assert.Contains(t, got, "1,000 ft²")
	assert.Contains(t, got, "93 m²")
}

func TestLotLabel(t *testing.T) {
	assert.Empty(t, lotLabel(0))
	got := lotLabel(2000)
	assert.Contains(t, got, "2,000 ft²")
	assert.Contains(t, got, "186 m²")
}

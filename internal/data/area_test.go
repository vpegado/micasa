// Copyright 2026 Phillip Cloud
// Licensed under the Apache License, Version 2.0

package data

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAreaIntScanPlain(t *testing.T) {
	var a AreaInt
	require.NoError(t, a.Scan(int64(1234)))
	assert.Equal(t, AreaInt(1234), a)
	require.NoError(t, a.Scan("5678"))
	assert.Equal(t, AreaInt(5678), a)
}

func TestAreaIntScanJSON(t *testing.T) {
	var a AreaInt
	// ft JSON
	require.NoError(t, a.Scan(`{"value":1485,"unit":"ft2"}`))
	assert.Equal(t, AreaInt(1485), a)
	// m2 JSON should convert
	require.NoError(t, a.Scan(`{"value":100,"unit":"m2"}`))
	assert.InDelta(t, 100*10.7639, float64(a), 1.0)
}

func TestAreaIntValuer(t *testing.T) {
	a := AreaInt(2000)
	v, err := a.Value()
	require.NoError(t, err)
	assert.Equal(t, int64(2000), v)
}

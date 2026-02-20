// Copyright 2026 Phillip Cloud
// Licensed under the Apache License, Version 2.0

package data

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// AreaInt is an integer footprint value measured in square feet. It is a
// distinct type so we can implement custom SQL scanning logic that gracefully
// handles the historical integer representation as well as the new JSON blob
// that some users accidentally ended up storing.
//
// The database column remains INTEGER; GORM will see the custom Scan method
// and invoke it when reading rows. The Scan implementation accepts the
// following source types:
//   * int64, float64            -> converted directly
//   * []byte / string containing a plain number (e.g. "1200")
//   * []byte / string containing a JSON object like
//        {"value":1485,"unit":"ft2"}
//   * []byte / string containing a JSON object with unit "m2" (value is
//        converted to square feet, rounding to nearest integer)
//
// The Valuer implementation simply returns the integer value so existing
// databases continue to store a plain integer.
//
// This type is used for HouseProfile.SquareFeet and LotSquareFeet.

type AreaInt int

// Int returns the underlying int value.
func (a AreaInt) Int() int { return int(a) }

// Scan implements sql.Scanner.
func (a *AreaInt) Scan(src interface{}) error {
	if src == nil {
		*a = 0
		return nil
	}
	switch v := src.(type) {
	case int64:
		*a = AreaInt(v)
		return nil
	case float64:
		*a = AreaInt(int(v))
		return nil
	case []byte:
		return a.scanFromString(string(v))
	case string:
		return a.scanFromString(v)
	default:
		return fmt.Errorf("unsupported type %T for AreaInt", src)
	}
}

func (a *AreaInt) scanFromString(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		*a = 0
		return nil
	}
	// try plain integer first
	if i, err := strconv.Atoi(s); err == nil {
		*a = AreaInt(i)
		return nil
	}
	// try JSON
	var obj struct {
		Value float64 `json:"value"`
		Unit  string  `json:"unit"`
	}
	if err := json.Unmarshal([]byte(s), &obj); err != nil {
		return ErrInvalidInt
	}
	if obj.Unit == "m2" || strings.HasPrefix(strings.ToLower(obj.Unit), "m") {
		// convert meters to feet
		sqft := int(obj.Value * 10.7639)
		*a = AreaInt(sqft)
		return nil
	}
	// otherwise assume value already feet
	*a = AreaInt(int(obj.Value))
	return nil
}

// Value implements driver.Valuer.
func (a AreaInt) Value() (driver.Value, error) {
	return int64(a), nil
}

// MarshalJSON makes JSON serialization behave like a plain int.
func (a AreaInt) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(a))
}

// UnmarshalJSON accepts either a number or the same objects accepted by Scan.
func (a *AreaInt) UnmarshalJSON(b []byte) error {
	// try number
	var i int
	if err := json.Unmarshal(b, &i); err == nil {
		*a = AreaInt(i)
		return nil
	}
	// fallback to string/object
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		return a.scanFromString(s)
	}
	return errors.New("invalid AreaInt JSON")
}

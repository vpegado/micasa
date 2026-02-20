package data

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// MigrateLegacyAreaColumns converts legacy numeric `square_feet` and
// `lot_square_feet` values into the new JSON Area format. It's safe to run
// repeatedly; already-JSON values are skipped.
func (s *Store) MigrateLegacyAreaColumns() error {
	// ensure table exists
	var tbl string
	if err := s.db.Raw("SELECT name FROM sqlite_master WHERE type='table' AND name='house_profiles'").Scan(&tbl).Error; err != nil {
		return fmt.Errorf("check table: %w", err)
	}
	if tbl == "" {
		return nil
	}

	query := `SELECT id, square_feet, lot_square_feet FROM house_profiles
WHERE (square_feet IS NOT NULL AND substr(square_feet,1,1) != '{')
   OR (lot_square_feet IS NOT NULL AND substr(lot_square_feet,1,1) != '{')`

	rows, err := s.db.Raw(query).Rows()
	if err != nil {
		return fmt.Errorf("query legacy areas: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id uint
		var sq sql.NullString
		var lot sql.NullString
		if err := rows.Scan(&id, &sq, &lot); err != nil {
			return fmt.Errorf("scan legacy row: %w", err)
		}
		var newSq *string
		var newLot *string

		if sq.Valid {
			sVal := strings.TrimSpace(sq.String)
			if sVal != "" && sVal[0] != '{' {
				cleaned := strings.ReplaceAll(sVal, ",", "")
				cleaned = strings.ReplaceAll(cleaned, "_", "")
				if v, err := strconv.ParseFloat(cleaned, 64); err == nil {
					b, _ := json.Marshal(Area{Amount: v, Unit: "ft2"})
					sStr := string(b)
					newSq = &sStr
				}
			}
		}

		if lot.Valid {
			lVal := strings.TrimSpace(lot.String)
			if lVal != "" && lVal[0] != '{' {
				cleaned := strings.ReplaceAll(lVal, ",", "")
				cleaned = strings.ReplaceAll(cleaned, "_", "")
				if v, err := strconv.ParseFloat(cleaned, 64); err == nil {
					b, _ := json.Marshal(Area{Amount: v, Unit: "ft2"})
					lStr := string(b)
					newLot = &lStr
				}
			}
		}

		if newSq != nil || newLot != nil {
			if newSq != nil && newLot != nil {
				if err := s.db.Exec("UPDATE house_profiles SET square_feet = ?, lot_square_feet = ? WHERE id = ?", *newSq, *newLot, id).Error; err != nil {
					return fmt.Errorf("update legacy areas: %w", err)
				}
			} else if newSq != nil {
				if err := s.db.Exec("UPDATE house_profiles SET square_feet = ? WHERE id = ?", *newSq, id).Error; err != nil {
					return fmt.Errorf("update legacy square_feet: %w", err)
				}
			} else {
				if err := s.db.Exec("UPDATE house_profiles SET lot_square_feet = ? WHERE id = ?", *newLot, id).Error; err != nil {
					return fmt.Errorf("update legacy lot_square_feet: %w", err)
				}
			}
		}
	}

	return nil
}

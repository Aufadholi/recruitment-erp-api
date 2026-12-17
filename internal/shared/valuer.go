package shared

import (
	"database/sql/driver"

	"github.com/google/uuid"
)

// ToUUIDValuers converts a slice of UUIDs into []driver.Valuer for GORM Gen In() clauses.
func ToUUIDValuers(ids []uuid.UUID) []driver.Valuer {
	vals := make([]driver.Valuer, 0, len(ids))
	for _, id := range ids {
		vals = append(vals, id)
	}
	return vals
}

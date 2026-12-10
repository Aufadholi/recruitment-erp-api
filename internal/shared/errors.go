package shared

import (
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

var (
	ErrNotFound    = errors.New("data not found")
	ErrDuplicate   = errors.New("duplicate data")
	ErrEmptyUpdate = errors.New("no fields provided for update")
)

func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

func IsUniqueViolation(err error) bool {
	return errors.Is(err, gorm.ErrDuplicatedKey)
}

func ToHumaError(err error, resource string) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return huma.Error404NotFound(resource + " not found")
	case errors.Is(err, ErrDuplicate):
		return huma.Error409Conflict(resource + " already exists")
	case errors.Is(err, ErrEmptyUpdate):
		return huma.Error400BadRequest("no fields provided for update")
	default:
		return huma.Error500InternalServerError("internal server error", err)
	}
}

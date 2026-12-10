package employmenttype

import (
	"time"

	"github.com/google/uuid"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/shared"
)

type EmploymentTypeItem struct {
	ID        uuid.UUID `gorm:"column:id;type:uuid;primaryKey;default:uuidv7()" json:"id"`
	Code      string    `gorm:"column:code;type:character varying(30);not null" json:"code"`
	Name      string    `gorm:"column:name;type:character varying(100);not null" json:"name"`
	IsActive  bool      `gorm:"column:is_active;type:boolean;not null;default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp with time zone;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp with time zone;not null;default:now()" json:"updated_at"`
}

type ListInput struct {
	shared.ListQuery
}

type DetailOutput struct {
	Body EmploymentTypeItem
}

type CreateInput struct {
	Body struct {
		Code string `json:"code" minLength:"2" maxLength:"30" doc:"Kode unik tipe pekerjaan" example:"FT"`
		Name string `json:"name" minLength:"2" maxLength:"100" doc:"Nama tipe pekerjaan" example:"Full Time"`
	}
}

type UpdateInput struct {
	shared.IDPathInput
	Body struct {
		Code     *string `json:"code" minLength:"2" maxLength:"30" doc:"Kode unik tipe pekerjaan" example:"FT"`
		Name     *string `json:"name" minLength:"2" maxLength:"100" doc:"Nama tipe pekerjaan" example:"Full Time"`
		IsActive *bool   `json:"is_active" doc:"Status aktif tipe pekerjaan"`
	}
}

func toItem(m *model.EmploymentType) EmploymentTypeItem {
	return EmploymentTypeItem{
		ID:        m.ID,
		Code:      m.Code,
		Name:      m.Name,
		IsActive:  m.IsActive,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

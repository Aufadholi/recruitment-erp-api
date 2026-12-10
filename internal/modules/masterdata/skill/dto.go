package skill

import (
	"time"

	"github.com/google/uuid"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/shared"
)

type SkillItem struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	Category  *string   `json:"category,omitempty"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListInput struct {
	shared.ListQuery
	Category string `query:"category" doc:"Filter by skill category"`
}

type DetailOutput struct {
	Body SkillItem
}

type CreateInput struct {
	Body struct {
		Name     string  `json:"name" minLength:"1" maxLength:"100" doc:"Nama skill" example:"Next.js"`
		Slug     string  `json:"slug,omitempty" maxLength:"100" doc:"Slug unik (otomatis dibuat dari name jika kosong)" example:"next-js"`
		Category *string `json:"category,omitempty" maxLength:"80" doc:"Kategori skill (opsional)" example:"Frontend"`
	}
}

type UpdateInput struct {
	shared.IDPathInput
	Body struct {
		Name     *string `json:"name,omitempty" minLength:"1" maxLength:"100" doc:"Nama skill" example:"Go"`
		Slug     *string `json:"slug,omitempty" minLength:"1" maxLength:"100" doc:"Slug unik skill" example:"go"`
		Category *string `json:"category,omitempty" maxLength:"80" doc:"Kategori skill (kirim string kosong untuk mengosongkan)"`
		IsActive *bool   `json:"is_active,omitempty" doc:"Status aktif skill"`
	}
}

func toItem(m *model.Skill) SkillItem {
	return SkillItem{
		ID:        m.ID,
		Slug:      m.Slug,
		Name:      m.Name,
		Category:  m.Category,
		IsActive:  m.IsActive,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

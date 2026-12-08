package department

import (
	"recruitment-erp-api/internal/gen/model"
	"time"

	"github.com/google/uuid"
)

type DepartmentItem struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginationMeta struct {
	Page       int   `json:"page" example:"1"`
	Limit      int   `json:"limit" example:"10"`
	TotalItems int64 `json:"total_items" example:"100"`
	TotalPages int   `json:"total_pages" example:"10"`
}

type ListInput struct {
	Page   int    `query:"page" default:"1" minimum:"1" doc:"Nomor halaman"`
	Limit  int    `query:"limit" default:"10" minimum:"1" maximum:"100" doc:"Jumlah data per halaman"`
	Search string `query:"search" maxLength:"100" doc:"Cari berdasarkan kode atau nama departemen"`
	Status string `query:"status" enum:"all,active,inactive" default:"all" doc:"Filter status aktif"`
}

type ListOutput struct {
	Body struct {
		Data []DepartmentItem `json:"data"`
		Meta PaginationMeta   `json:"meta"`
	}
}

// --- Get by ID ---

type GetInput struct {
	ID uuid.UUID `path:"id" doc:"UUID Departemen"`
}

type DetailOutput struct {
	Body DepartmentItem
}

// --- Create ---

type CreateInput struct {
	Body struct {
		Code string `json:"code" minLength:"2" maxLength:"30" doc:"Kode unik departemen" example:"ENG"`
		Name string `json:"name" minLength:"2" maxLength:"120" doc:"Nama departemen" example:"Engineering"`
	}
}

type UpdateInput struct {
	ID   uuid.UUID `path:"id" doc:"UUID Departemen"`
	Body struct {
		Code     *string `json:"code,omitempty" minLength:"2" maxLength:"30" doc:"Kode unik departemen" example:"ENG"`
		Name     *string `json:"name,omitempty" minLength:"2" maxLength:"120" doc:"Nama departemen" example:"Engineering"`
		IsActive *bool   `json:"is_active,omitempty" doc:"Status aktif departemen"`
	}
}

type DeleteInput struct {
	ID uuid.UUID `path:"id" doc:"UUID Departemen"`
}

func toItem(m *model.Department) DepartmentItem {
	return DepartmentItem{
		ID:        m.ID,
		Code:      m.Code,
		Name:      m.Name,
		IsActive:  m.IsActive,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

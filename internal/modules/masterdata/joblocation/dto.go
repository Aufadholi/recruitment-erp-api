package joblocation

import (
	"time"

	"github.com/google/uuid"

	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/shared"
)

type JobLocationItem struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	City      string    `json:"city"`
	Province  *string   `json:"province,omitempty"`
	Country   string    `json:"country"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListInput struct {
	shared.ListQuery
	City string `query:"city" doc:"Filter by city name"`
}

type DetailOutput struct {
	Body JobLocationItem
}

type CreateInput struct {
	Body struct {
		Code     string  `json:"code" minLength:"2" maxLength:"30" doc:"Kode unik lokasi kerja" example:"BDG-HQ"`
		Name     string  `json:"name" minLength:"2" maxLength:"120" doc:"Nama kantor atau lokasi" example:"Bandung Head Office"`
		City     string  `json:"city" minLength:"2" maxLength:"100" doc:"Kota" example:"Bandung"`
		Province *string `json:"province,omitempty" maxLength:"100" doc:"Provinsi (opsional)" example:"Jawa Barat"`
		Country  string  `json:"country,omitempty" maxLength:"100" default:"Indonesia" doc:"Negara" example:"Indonesia"`
	}
}

type UpdateInput struct {
	shared.IDPathInput
	Body struct {
		Code     *string `json:"code,omitempty" minLength:"2" maxLength:"30" doc:"Kode unik lokasi kerja" example:"JKT-BR"`
		Name     *string `json:"name,omitempty" minLength:"2" maxLength:"120" doc:"Nama kantor atau lokasi" example:"Jakarta Branch"`
		City     *string `json:"city,omitempty" minLength:"2" maxLength:"100" doc:"Kota" example:"Jakarta Selatan"`
		Province *string `json:"province,omitempty" maxLength:"100" doc:"Provinsi (kirim string kosong untuk mengosongkan)"`
		Country  *string `json:"country,omitempty" minLength:"2" maxLength:"100" doc:"Negara" example:"Indonesia"`
		IsActive *bool   `json:"is_active,omitempty" doc:"Status aktif lokasi"`
	}
}

func toItem(m *model.JobLocation) JobLocationItem {
	return JobLocationItem{
		ID:        m.ID,
		Code:      m.Code,
		Name:      m.Name,
		City:      m.City,
		Province:  m.Province,
		Country:   m.Country,
		IsActive:  m.IsActive,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

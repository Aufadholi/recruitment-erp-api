package jobposting

import (
	"time"

	"github.com/google/uuid"

	"recruitment-erp-api/internal/shared"
)

type RefItem struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

type LocationRefItem struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	City     string    `json:"city"`
	Province *string   `json:"province,omitempty"`
	Country  string    `json:"country"`
}

type JobSkillItem struct {
	ID         uuid.UUID `json:"id"`
	Slug       string    `json:"slug"`
	Name       string    `json:"name"`
	Category   *string   `json:"category,omitempty"`
	IsRequired bool      `json:"is_required"`
}

type JobSkillInput struct {
	SkillID    uuid.UUID `json:"skill_id"`
	IsRequired bool      `json:"is_required"`
}

type AdminJobPostingItem struct {
	ID              uuid.UUID       `json:"id"`
	Code            string          `json:"code"`
	Slug            string          `json:"slug"`
	Title           string          `json:"title"`
	Department      RefItem         `json:"department"`
	JobLocation     LocationRefItem `json:"job_location"`
	JobLevel        RefItem         `json:"job_level"`
	EmploymentType  RefItem         `json:"employment_type"`
	WorkMode        string          `json:"work_mode"`
	Headcount       int16           `json:"headcount"`
	SalaryMin       *int64          `json:"salary_min,omitempty"`
	SalaryMax       *int64          `json:"salary_max,omitempty"`
	SalaryCurrency  string          `json:"salary_currency"`
	IsSalaryVisible bool            `json:"is_salary_visible"`
	Status          string          `json:"status"`
	PublishedAt     *time.Time      `json:"published_at,omitempty"`
	ClosedAt        *time.Time      `json:"closed_at,omitempty"`
	ExpiresAt       *time.Time      `json:"expires_at,omitempty"`
	Skills          []JobSkillItem  `json:"skills"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type AdminJobPostingDetail struct {
	AdminJobPostingItem
	Summary      *string    `json:"summary,omitempty"`
	Description  string     `json:"description"`
	Requirements string     `json:"requirements"`
	Benefits     *string    `json:"benefits,omitempty"`
	CreatedBy    uuid.UUID  `json:"created_by"`
	UpdatedBy    *uuid.UUID `json:"updated_by,omitempty"`
}

type AdminDetailOutput struct {
	Body AdminJobPostingDetail
}

type AdminListJobPostingsInput struct {
	Page          int    `query:"page" default:"1" minimum:"1" doc:"Page number"`
	Limit         int    `query:"limit" default:"20" minimum:"1" maximum:"100" doc:"Items per page"`
	Search        string `query:"search" doc:"Search by code or title"`
	Status        string `query:"status" enum:",DRAFT,PUBLISHED,CLOSED,ARCHIVED" doc:"Filter by status"`
	DepartmentID  string `query:"department_id" doc:"Filter by department UUID"`
	JobLocationID string `query:"job_location_id" doc:"Filter by job location UUID"`
	WorkMode      string `query:"work_mode" enum:",ONSITE,HYBRID,REMOTE" doc:"Filter by work mode"`
}

type CreateJobPostingInput struct {
	Body struct {
		Code             string          `json:"code" minLength:"2" maxLength:"40" doc:"Kode internal lowongan" example:"REQ-2026-001"`
		Title            string          `json:"title" minLength:"3" maxLength:"150" doc:"Judul posisi" example:"Senior Backend Engineer"`
		DepartmentID     uuid.UUID       `json:"department_id" doc:"UUID departemen"`
		JobLocationID    uuid.UUID       `json:"job_location_id" doc:"UUID lokasi kerja"`
		JobLevelID       uuid.UUID       `json:"job_level_id" doc:"UUID level jabatan"`
		EmploymentTypeID uuid.UUID       `json:"employment_type_id" doc:"UUID tipe pekerjaan"`
		WorkMode         string          `json:"work_mode" default:"ONSITE" enum:"ONSITE,HYBRID,REMOTE" doc:"Mode kerja"`
		Headcount        int16           `json:"headcount" default:"1" minimum:"1" maximum:"1000" doc:"Jumlah kebutuhan orang"`
		SalaryMin        *int64          `json:"salary_min,omitempty" minimum:"0" doc:"Batas bawah gaji"`
		SalaryMax        *int64          `json:"salary_max,omitempty" minimum:"0" doc:"Batas atas gaji"`
		SalaryCurrency   string          `json:"salary_currency,omitempty" default:"IDR" minLength:"3" maxLength:"3" doc:"Kode mata uang ISO 4217"`
		IsSalaryVisible  bool            `json:"is_salary_visible" default:"false" doc:"Tampilkan rentang gaji ke pelamar"`
		Summary          *string         `json:"summary,omitempty" doc:"Ringkasan singkat lowongan"`
		Description      string          `json:"description" minLength:"10" doc:"Deskripsi pekerjaan"`
		Requirements     string          `json:"requirements" minLength:"10" doc:"Kualifikasi pelamar"`
		Benefits         *string         `json:"benefits,omitempty" doc:"Benefit yang ditawarkan"`
		ExpiresAt        *time.Time      `json:"expires_at,omitempty" doc:"Batas akhir lamaran (opsional)"`
		Skills           []JobSkillInput `json:"skills,omitempty" doc:"Daftar skill yang dibutuhkan"`
	}
}

type UpdateJobPostingInput struct {
	shared.IDPathInput
	Body struct {
		Code             *string          `json:"code,omitempty" minLength:"2" maxLength:"40"`
		Title            *string          `json:"title,omitempty" minLength:"3" maxLength:"150"`
		DepartmentID     *uuid.UUID       `json:"department_id,omitempty"`
		JobLocationID    *uuid.UUID       `json:"job_location_id,omitempty"`
		JobLevelID       *uuid.UUID       `json:"job_level_id,omitempty"`
		EmploymentTypeID *uuid.UUID       `json:"employment_type_id,omitempty"`
		WorkMode         *string          `json:"work_mode,omitempty" enum:"ONSITE,HYBRID,REMOTE"`
		Headcount        *int16           `json:"headcount,omitempty" minimum:"1" maximum:"1000"`
		SalaryMin        *int64           `json:"salary_min,omitempty" minimum:"0"`
		SalaryMax        *int64           `json:"salary_max,omitempty" minimum:"0"`
		SalaryCurrency   *string          `json:"salary_currency,omitempty" minLength:"3" maxLength:"3"`
		IsSalaryVisible  *bool            `json:"is_salary_visible,omitempty"`
		Summary          *string          `json:"summary,omitempty"`
		Description      *string          `json:"description,omitempty" minLength:"10"`
		Requirements     *string          `json:"requirements,omitempty" minLength:"10"`
		Benefits         *string          `json:"benefits,omitempty"`
		ExpiresAt        *time.Time       `json:"expires_at,omitempty"`
		Skills           *[]JobSkillInput `json:"skills,omitempty" doc:"Jika dikirim, menggantikan seluruh daftar skill lowongan"`
	}
}

type ChangeJobPostingStatusInput struct {
	shared.IDPathInput
	Body struct {
		Status string `json:"status" enum:"DRAFT,PUBLISHED,CLOSED,ARCHIVED" doc:"Status tujuan lowongan"`
	}
}

// --- Public Portal DTOs ---

type PublicJobPostingItem struct {
	ID             uuid.UUID       `json:"id"`
	Slug           string          `json:"slug"`
	Title          string          `json:"title"`
	Department     RefItem         `json:"department"`
	JobLocation    LocationRefItem `json:"job_location"`
	JobLevel       RefItem         `json:"job_level"`
	EmploymentType RefItem         `json:"employment_type"`
	WorkMode       string          `json:"work_mode"`
	Headcount      int16           `json:"headcount"`
	SalaryMin      *int64          `json:"salary_min,omitempty"`
	SalaryMax      *int64          `json:"salary_max,omitempty"`
	SalaryCurrency string          `json:"salary_currency"`
	Summary        *string         `json:"summary,omitempty"`
	PublishedAt    *time.Time      `json:"published_at,omitempty"`
	ExpiresAt      *time.Time      `json:"expires_at,omitempty"`
	Skills         []JobSkillItem  `json:"skills"`
}

type PublicJobPostingDetail struct {
	PublicJobPostingItem
	Description  string  `json:"description"`
	Requirements string  `json:"requirements"`
	Benefits     *string `json:"benefits,omitempty"`
}

type PublicDetailOutput struct {
	Body PublicJobPostingDetail
}

type PublicSlugPathInput struct {
	Slug string `path:"slug" doc:"Slug lowongan publik"`
}

type PublicListJobPostingsInput struct {
	Page             int    `query:"page" default:"1" minimum:"1"`
	Limit            int    `query:"limit" default:"20" minimum:"1" maximum:"100"`
	Search           string `query:"search" doc:"Search by job title"`
	DepartmentID     string `query:"department_id" doc:"Filter by department UUID"`
	JobLocationID    string `query:"job_location_id" doc:"Filter by job location UUID"`
	JobLevelID       string `query:"job_level_id" doc:"Filter by job level UUID"`
	EmploymentTypeID string `query:"employment_type_id" doc:"Filter by employment type UUID"`
	WorkMode         string `query:"work_mode" enum:",ONSITE,HYBRID,REMOTE" doc:"Filter by work mode"`
}

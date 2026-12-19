package application

import (
	"time"

	"github.com/google/uuid"

	"recruitment-erp-api/internal/modules/recruitment/applicant"
)

// --- Shared DTO ---

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

type JobRef struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Slug     string    `json:"slug"`
	Title    string    `json:"title"`
	WorkMode string    `json:"work_mode"`
	Status   string    `json:"status"`
}

type ApplicantBrief struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	FullName string    `json:"full_name"`
	Email    string    `json:"email"`
	Phone    string    `json:"phone"`
}

type StatusLogItem struct {
	ID         uuid.UUID  `json:"id"`
	FromStatus *string    `json:"from_status,omitempty"`
	ToStatus   string     `json:"to_status"`
	ActorType  string     `json:"actor_type"`
	ActorID    *uuid.UUID `json:"actor_id,omitempty"`
	Note       *string    `json:"note,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type ApplicationFileRef struct {
	ID           uuid.UUID `json:"id"`
	FileKind     string    `json:"file_kind"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	DownloadPath string    `json:"download_path"`
}

// --- Portal Pelamar DTO ---

type SubmitApplicationInput struct {
	Body struct {
		JobPostingID uuid.UUID `json:"job_posting_id" doc:"UUID lowongan yang dilamar (harus berstatus PUBLISHED)"`
	}
}

type WithdrawApplicationInput struct {
	ID   uuid.UUID `path:"id"`
	Body struct {
		Note *string `json:"note,omitempty" maxLength:"500" doc:"Alasan penarikan lamaran (opsional)"`
	}
}

type PortalListInput struct {
	Page   int    `query:"page" default:"1" minimum:"1"`
	Limit  int    `query:"limit" default:"10" minimum:"1" maximum:"50"`
	Status string `query:"status" enum:",APPLIED,PSIKOTEST,DISC,KRAEPELIN,ACCEPTED,REJECTED,WITHDRAW"`
}

type PortalApplicationItem struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Job         JobRef    `json:"job"`
	Status      string    `json:"status"`
	StatusLast  *string   `json:"status_last,omitempty"`
	SubmittedAt time.Time `json:"submitted_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PortalApplicationDetail struct {
	ID              uuid.UUID                  `json:"id"`
	Code            string                     `json:"code"`
	Job             JobRef                     `json:"job"`
	Status          string                     `json:"status"`
	StatusLast      *string                    `json:"status_last,omitempty"`
	SubmittedAt     time.Time                  `json:"submitted_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
	CV              *ApplicationFileRef        `json:"cv,omitempty"`
	Photo           *ApplicationFileRef        `json:"photo,omitempty"`
	ProfileSnapshot applicant.ApplicantProfile `json:"profile_snapshot"`
	StatusLogs      []StatusLogItem            `json:"status_logs"`
}

type PortalApplicationListOutput struct {
	Body struct {
		Data []PortalApplicationItem `json:"data"`
		Meta PaginationMeta          `json:"meta"`
	}
}

type PortalApplicationDetailOutput struct {
	Body PortalApplicationDetail
}

// --- Admin ERP DTO ---

type AdminListInput struct {
	Page         int    `query:"page" default:"1" minimum:"1"`
	Limit        int    `query:"limit" default:"10" minimum:"1" maximum:"100"`
	Search       string `query:"search" doc:"Cari berdasarkan kode lamaran, nama, atau email pelamar"`
	JobPostingID string `query:"job_posting_id" doc:"Filter berdasarkan UUID lowongan"`
	Status       string `query:"status" enum:",APPLIED,PSIKOTEST,DISC,KRAEPELIN,ACCEPTED,REJECTED,WITHDRAW"`
}

type AdminUpdateStatusInput struct {
	ID   uuid.UUID `path:"id"`
	Body struct {
		Status string  `json:"status" enum:"PSIKOTEST,DISC,KRAEPELIN,ACCEPTED,REJECTED" doc:"Status tahapan tujuan"`
		Note   *string `json:"note,omitempty" maxLength:"1000" doc:"Catatan HR untuk log perpindahan status"`
	}
}

type AdminFilePathInput struct {
	ID     uuid.UUID `path:"id"`
	FileID uuid.UUID `path:"file_id"`
}

type AdminApplicationItem struct {
	ID          uuid.UUID      `json:"id"`
	Code        string         `json:"code"`
	Job         JobRef         `json:"job"`
	Applicant   ApplicantBrief `json:"applicant"`
	Status      string         `json:"status"`
	StatusLast  *string        `json:"status_last,omitempty"`
	SubmittedAt time.Time      `json:"submitted_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type AdminApplicationDetail struct {
	ID              uuid.UUID                  `json:"id"`
	Code            string                     `json:"code"`
	Job             JobRef                     `json:"job"`
	Applicant       ApplicantBrief             `json:"applicant"`
	Status          string                     `json:"status"`
	StatusLast      *string                    `json:"status_last,omitempty"`
	SubmittedAt     time.Time                  `json:"submitted_at"`
	UpdatedAt       time.Time                  `json:"updated_at"`
	CV              *ApplicationFileRef        `json:"cv,omitempty"`
	Photo           *ApplicationFileRef        `json:"photo,omitempty"`
	ProfileSnapshot applicant.ApplicantProfile `json:"profile_snapshot"`
	StatusLogs      []StatusLogItem            `json:"status_logs"`
}

type AdminApplicationListOutput struct {
	Body struct {
		Data []AdminApplicationItem `json:"data"`
		Meta PaginationMeta         `json:"meta"`
	}
}

type AdminApplicationDetailOutput struct {
	Body AdminApplicationDetail
}

type FileDownloadOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	CacheControl       string `header:"Cache-Control"`
	Body               []byte
}

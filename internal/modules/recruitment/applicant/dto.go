package applicant

import (
	"mime/multipart"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const MaxExperiences = 5

// --- Auth Pelamar ---

type RegisterInput struct {
	Body struct {
		FullName string `json:"full_name" minLength:"2" maxLength:"150" example:"Budi Santoso"`
		Email    string `json:"email" format:"email" maxLength:"150" example:"budi@example.com"`
		Phone    string `json:"phone" minLength:"8" maxLength:"30" example:"081234567890"`
		Password string `json:"password" minLength:"8" maxLength:"72" example:"Rahasia123!"`
	}
}

type LoginInput struct {
	Body struct {
		Email    string `json:"email" format:"email" example:"budi@example.com"`
		Password string `json:"password" minLength:"1" maxLength:"72" example:"Rahasia123!"`
	}
}

type ApplicantSummary struct {
	ID                 uuid.UUID  `json:"id"`
	Code               string     `json:"code"`
	FullName           string     `json:"full_name"`
	Email              string     `json:"email"`
	Phone              string     `json:"phone"`
	IsProfileCompleted bool       `json:"is_profile_completed"`
	ProfileCompletedAt *time.Time `json:"profile_completed_at,omitempty"`
}

type AuthOutputBody struct {
	AccessToken string           `json:"access_token"`
	TokenType   string           `json:"token_type" example:"Bearer"`
	ExpiresAt   time.Time        `json:"expires_at"`
	Applicant   ApplicantSummary `json:"applicant"`
}

type PortalRefreshInput struct {
	RefreshToken string `cookie:"portal_refresh_token" doc:"HttpOnly refresh token cookie"`
}

type AuthOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
	Body      AuthOutputBody
}

type PortalLogoutOutput struct {
	SetCookie http.Cookie `header:"Set-Cookie"`
}

// --- Profil Lengkap Pelamar ---

type EmploymentTypeRef struct {
	ID   uuid.UUID `json:"id"`
	Code string    `json:"code"`
	Name string    `json:"name"`
}

type PublicEmploymentTypesOutput struct {
	Body struct {
		Data []EmploymentTypeRef `json:"data"`
	}
}

type ApplicantFileItem struct {
	ID           uuid.UUID `json:"id"`
	FileKind     string    `json:"file_kind" example:"CV"`
	OriginalName string    `json:"original_name" example:"cv-budi.pdf"`
	MimeType     string    `json:"mime_type" example:"application/pdf"`
	SizeBytes    int64     `json:"size_bytes" example:"204800"`
	DownloadPath string    `json:"download_path" example:"/api/v1/portal/files/019..."`
	CreatedAt    time.Time `json:"created_at"`
}

type FileUploadInput struct {
	RawBody multipart.Form
}

type FileUploadOutput struct {
	Body ApplicantFileItem
}

type FileDownloadOutput struct {
	ContentType        string `header:"Content-Type"`
	ContentDisposition string `header:"Content-Disposition"`
	CacheControl       string `header:"Cache-Control"`
	Body               []byte
}

type FamilyMemberItem struct {
	ID             uuid.UUID `json:"id"`
	RelationType   string    `json:"relation_type" example:"FATHER"`
	FullName       *string   `json:"full_name,omitempty"`
	Phone          *string   `json:"phone,omitempty"`
	RelationLabel  *string   `json:"relation_label,omitempty"`
	EducationLevel *string   `json:"education_level,omitempty"`
	Occupation     *string   `json:"occupation,omitempty"`
	Age            *int16    `json:"age,omitempty"`
}

type ExperienceItem struct {
	ID             uuid.UUID         `json:"id"`
	CompanyName    string            `json:"company_name"`
	JobTitle       string            `json:"job_title"`
	EmploymentType EmploymentTypeRef `json:"employment_type"`
	ProvinceCode   *string           `json:"province_code,omitempty"`
	ProvinceName   *string           `json:"province_name,omitempty"`
	CityName       string            `json:"city_name"`
	Country        string            `json:"country"`
	StartDate      string            `json:"start_date" example:"2024-01-01"`
	EndDate        *string           `json:"end_date,omitempty" example:"2025-06-30"`
	IsCurrent      bool              `json:"is_current"`
	Description    *string           `json:"description,omitempty"`
}

type EducationItem struct {
	ID              uuid.UUID `json:"id"`
	InstitutionName string    `json:"institution_name"`
	EducationLevel  string    `json:"education_level"`
	Major           *string   `json:"major,omitempty"`
	StartDate       string    `json:"start_date" example:"2020-09-01"`
	EndDate         *string   `json:"end_date,omitempty" example:"2024-08-31"`
	IsCurrent       bool      `json:"is_current"`
	Description     *string   `json:"description,omitempty"`
}

type ApplicantProfile struct {
	ID                 uuid.UUID          `json:"id"`
	Code               string             `json:"code"`
	FullName           string             `json:"full_name"`
	Email              string             `json:"email"`
	Phone              string             `json:"phone"`
	IsProfileCompleted bool               `json:"is_profile_completed"`
	ProfileCompletedAt *time.Time         `json:"profile_completed_at,omitempty"`
	CV                 *ApplicantFileItem `json:"cv,omitempty"`
	Photo              *ApplicantFileItem `json:"photo,omitempty"`
	IjazahNilai        *ApplicantFileItem `json:"ijazah_nilai,omitempty"`
	FamilyMembers      []FamilyMemberItem `json:"family_members"`
	Experiences        []ExperienceItem   `json:"experiences"`
	Educations         []EducationItem    `json:"educations"`
}

type ProfileOutput struct {
	Body ApplicantProfile
}

// --- Input Update Profil (Lamar Pertama Kali & Edit Profile) ---

type FamilyMemberInput struct {
	RelationType   string  `json:"relation_type" enum:"FATHER,MOTHER,EMERGENCY" example:"FATHER"`
	FullName       *string `json:"full_name,omitempty" maxLength:"150"`
	Phone          *string `json:"phone,omitempty" maxLength:"30"`
	RelationLabel  *string `json:"relation_label,omitempty" maxLength:"50"`
	EducationLevel *string `json:"education_level,omitempty" maxLength:"100"`
	Occupation     *string `json:"occupation,omitempty" maxLength:"100"`
	Age            *int16  `json:"age,omitempty" minimum:"0" maximum:"120"`
}

type ExperienceInput struct {
	CompanyName      string    `json:"company_name" minLength:"2" maxLength:"150"`
	JobTitle         string    `json:"job_title" minLength:"2" maxLength:"120"`
	EmploymentTypeID uuid.UUID `json:"employment_type_id"`
	ProvinceCode     *string   `json:"province_code,omitempty" maxLength:"2"`
	ProvinceName     *string   `json:"province_name,omitempty" maxLength:"100"`
	CityName         string    `json:"city_name" minLength:"2" maxLength:"100"`
	Country          string    `json:"country" minLength:"2" maxLength:"100" default:"Indonesia"`
	StartDate        string    `json:"start_date" pattern:"^[0-9]{4}-[0-9]{2}-[0-9]{2}$" example:"2024-01-01"`
	EndDate          *string   `json:"end_date,omitempty" pattern:"^[0-9]{4}-[0-9]{2}-[0-9]{2}$" example:"2025-06-30"`
	IsCurrent        bool      `json:"is_current"`
	Description      *string   `json:"description,omitempty" maxLength:"2000"`
}

type EducationInput struct {
	InstitutionName string  `json:"institution_name" minLength:"2" maxLength:"150"`
	EducationLevel  string  `json:"education_level" minLength:"2" maxLength:"100" example:"S1"`
	Major           *string `json:"major,omitempty" maxLength:"120" example:"Teknik Informatika"`
	StartDate       string  `json:"start_date" pattern:"^[0-9]{4}-[0-9]{2}-[0-9]{2}$" example:"2020-09-01"`
	EndDate         *string `json:"end_date,omitempty" pattern:"^[0-9]{4}-[0-9]{2}-[0-9]{2}$" example:"2024-08-31"`
	IsCurrent       bool    `json:"is_current"`
	Description     *string `json:"description,omitempty" maxLength:"2000"`
}

type UpdateProfileInput struct {
	Body struct {
		FullName      string              `json:"full_name" minLength:"2" maxLength:"150"`
		Phone         string              `json:"phone" minLength:"8" maxLength:"30"`
		FamilyMembers []FamilyMemberInput `json:"family_members" maxItems:"3"`
		Experiences   []ExperienceInput   `json:"experiences" maxItems:"5"`
		Educations    []EducationInput    `json:"educations" minItems:"1" maxItems:"10"`
	}
}

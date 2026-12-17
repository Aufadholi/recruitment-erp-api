package applicant

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestBuildFamilyModels(t *testing.T) {
	applicantID, _ := uuid.NewV7()
	fatherName := "Budi"
	motherName := "Siti"

	t.Run("valid family members normalized", func(t *testing.T) {
		models, err := buildFamilyModels(applicantID, []FamilyMemberInput{
			{RelationType: " father ", FullName: &fatherName},
			{RelationType: "MOTHER", FullName: &motherName},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(models) != 2 {
			t.Fatalf("got %d models, want 2", len(models))
		}
		if models[0].RelationType != "FATHER" {
			t.Errorf("got %q, want FATHER", models[0].RelationType)
		}
	})

	t.Run("reject invalid relation type", func(t *testing.T) {
		_, err := buildFamilyModels(applicantID, []FamilyMemberInput{
			{RelationType: "SIBLING"},
		})
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("got err %v, want %v", err, ErrValidation)
		}
	})

	t.Run("reject duplicate relation type", func(t *testing.T) {
		_, err := buildFamilyModels(applicantID, []FamilyMemberInput{
			{RelationType: "FATHER"},
			{RelationType: "father"},
		})
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("got err %v, want %v", err, ErrValidation)
		}
	})
}

func TestBuildExperienceModels(t *testing.T) {
	applicantID, _ := uuid.NewV7()
	empTypeID, _ := uuid.NewV7()
	badEnd := "2023-01-01"

	t.Run("deduplicate employment type IDs and default country", func(t *testing.T) {
		end := "2025-01-01"
		models, empIDs, err := buildExperienceModels(applicantID, []ExperienceInput{
			{
				CompanyName:      "PT Satu",
				JobTitle:         "Backend",
				EmploymentTypeID: empTypeID,
				CityName:         "Jakarta",
				StartDate:        "2024-01-01",
				EndDate:          &end,
			},
			{
				CompanyName:      "PT Dua",
				JobTitle:         "Lead",
				EmploymentTypeID: empTypeID,
				CityName:         "Bandung",
				StartDate:        "2025-02-01",
				IsCurrent:        true,
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(models) != 2 {
			t.Fatalf("got %d models, want 2", len(models))
		}
		if len(empIDs) != 1 {
			t.Fatalf("got %d deduplicated empTypeIDs, want 1", len(empIDs))
		}
		if models[0].Country != "Indonesia" {
			t.Errorf("got country %q, want Indonesia", models[0].Country)
		}
	})

	t.Run("reject end_date before start_date", func(t *testing.T) {
		_, _, err := buildExperienceModels(applicantID, []ExperienceInput{
			{
				CompanyName:      "PT Satu",
				JobTitle:         "Backend",
				EmploymentTypeID: empTypeID,
				CityName:         "Jakarta",
				StartDate:        "2024-01-01",
				EndDate:          &badEnd,
			},
		})
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("got err %v, want %v", err, ErrValidation)
		}
	})
}

func TestBuildEducationModels(t *testing.T) {
	applicantID, _ := uuid.NewV7()
	badEnd := "2019-01-01"

	_, err := buildEducationModels(applicantID, []EducationInput{
		{
			InstitutionName: "Universitas Indonesia",
			EducationLevel:  "S1",
			StartDate:       "2020-09-01",
			EndDate:         &badEnd,
		},
	})
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("got err %v, want %v", err, ErrValidation)
	}
}

func TestSanitizeFileName(t *testing.T) {
	if got := sanitizeFileName(`../../evil"file.pdf`, "cv.pdf"); got != `evilfile.pdf` {
		t.Errorf("got %q, want %q", got, "evilfile.pdf")
	}
	if got := sanitizeFileName("   ", "cv.pdf"); got != "cv.pdf" {
		t.Errorf("got %q, want %q", got, "cv.pdf")
	}
}

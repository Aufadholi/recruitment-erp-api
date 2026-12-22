package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/gen"
	"gorm.io/gorm"

	"recruitment-erp-api/internal/database"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := database.NewPostgres(context.Background(), dsn, false)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	g := gen.NewGenerator(gen.Config{
		OutPath:           "./internal/gen/query",
		ModelPkgPath:      "model",
		Mode:              gen.WithDefaultQuery | gen.WithQueryInterface,
		FieldNullable:     true,
		FieldWithIndexTag: true,
		FieldWithTypeTag:  true,
	})

	g.UseDB(db)

	g.WithImportPkgPath("github.com/google/uuid")
	g.WithDataTypeMap(map[string]func(gorm.ColumnType) (dataType string){
		"uuid": func(columnType gorm.ColumnType) string {
			if nullable, ok := columnType.Nullable(); ok && nullable {
				return "*uuid.UUID"
			}
			return "uuid.UUID"
		},
	})

	tables := []string{
		"roles",
		"permissions",
		"role_permissions",
		"users",
		"departments",
		"job_locations",
		"job_levels",
		"employment_types",
		"skills",
		"job_postings",
		"job_posting_skills",
		"applicants",
		"applicant_files",
		"applicant_family_members",
		"applicant_experiences",
		"applicant_educations",
		"applications",
		"application_status_logs",
		"refresh_tokens",
	}

	models := make([]any, 0, len(tables))
	for _, table := range tables {
		models = append(models, g.GenerateModel(table))
	}

	g.ApplyBasic(models...)
	g.Execute()
}

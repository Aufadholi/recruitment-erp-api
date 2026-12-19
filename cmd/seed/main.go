package main

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"recruitment-erp-api/internal/database"
	"recruitment-erp-api/internal/gen/model"
	"recruitment-erp-api/internal/gen/query"
)

func main() {
	_ = godotenv.Load()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx := context.Background()
	db, err := database.NewPostgres(ctx, dsn, false)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	q := query.Use(db)

	// 1. Seed Role SUPER_ADMIN
	r := q.Role
	role, err := r.WithContext(ctx).Where(r.Code.Eq("SUPER_ADMIN")).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		id, _ := uuid.NewV7()
		desc := "Full access to all ERP modules"
		role = &model.Role{
			ID:          id,
			Code:        "SUPER_ADMIN",
			Name:        "Super Administrator",
			Description: &desc,
			IsSystem:    true,
		}
		if err := r.WithContext(ctx).Create(role); err != nil {
			log.Fatalf("create role: %v", err)
		}
		log.Println("seeded role: SUPER_ADMIN")
	} else if err != nil {
		log.Fatalf("query role: %v", err)
	}

	// 2. Seed Permissions awal
	seedPerms := []struct {
		code   string
		module string
	}{
		{"departments:read", "master_data"},
		{"departments:write", "master_data"},
		{"employment_types:read", "master_data"},
		{"employment_types:write", "master_data"},
		{"job_levels:read", "master_data"},
		{"job_levels:write", "master_data"},
		{"job_locations:read", "master_data"},
		{"job_locations:write", "master_data"},
		{"skills:read", "master_data"},
		{"skills:write", "master_data"},
		{"job_postings:read", "recruitment"},
		{"job_postings:write", "recruitment"},
		{"job_postings:publish", "recruitment"},
		{"applications:read", "View job applications and applicant snapshots"},
		{"applications:write", "Update application status and notes"},
	}

	p := q.Permission
	rp := q.RolePermission
	for _, sp := range seedPerms {
		perm, err := p.WithContext(ctx).Where(p.Code.Eq(sp.code)).First()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			id, _ := uuid.NewV7()
			perm = &model.Permission{
				ID:     id,
				Code:   sp.code,
				Module: sp.module,
			}
			if err := p.WithContext(ctx).Create(perm); err != nil {
				log.Fatalf("create permission %s: %v", sp.code, err)
			}
			log.Printf("seeded permission: %s\n", sp.code)
		} else if err != nil {
			log.Fatalf("query permission: %v", err)
		}

		// Hubungkan ke role SUPER_ADMIN (abaikan jika sudah ada)
		if err := rp.WithContext(ctx).
			Clauses(clause.OnConflict{DoNothing: true}).
			Create(&model.RolePermission{
				RoleID:       role.ID,
				PermissionID: perm.ID,
			}); err != nil {
			log.Fatalf("link role_permission: %v", err)
		}
	}

	// 3. Seed User Admin Default
	u := q.User
	const adminEmail = "admin@erp.local"
	_, err = u.WithContext(ctx).Where(u.Email.Lower().Eq(adminEmail)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		hash, err := bcrypt.GenerateFromPassword([]byte("Admin123!"), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("hash password: %v", err)
		}
		id, _ := uuid.NewV7()
		empCode := "EMP-0001"
		admin := &model.User{
			ID:           id,
			RoleID:       role.ID,
			EmployeeCode: &empCode,
			FullName:     "ERP Super Admin",
			Email:        adminEmail,
			PasswordHash: string(hash),
			IsActive:     true,
		}
		if err := u.WithContext(ctx).Create(admin); err != nil {
			log.Fatalf("create admin user: %v", err)
		}
		log.Println("seeded user: admin@erp.local (password: Admin123!)")
	} else if err != nil {
		log.Fatalf("query user: %v", err)
	}

	log.Println("seeding complete")
}

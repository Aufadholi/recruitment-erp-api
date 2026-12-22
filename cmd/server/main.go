package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"recruitment-erp-api/internal/database"
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/modules/auth"
	"recruitment-erp-api/internal/modules/masterdata/department"
	"recruitment-erp-api/internal/modules/masterdata/employmenttype"
	"recruitment-erp-api/internal/modules/masterdata/joblevel"
	"recruitment-erp-api/internal/modules/masterdata/joblocation"
	"recruitment-erp-api/internal/modules/masterdata/region"
	"recruitment-erp-api/internal/modules/masterdata/skill"
	"recruitment-erp-api/internal/modules/recruitment/applicant"
	"recruitment-erp-api/internal/modules/recruitment/application"
	"recruitment-erp-api/internal/modules/recruitment/jobposting"
	"recruitment-erp-api/internal/storage"
)

type HealthOutput struct {
	Body struct {
		Status   string `json:"status" example:"ok"`
		Database string `json:"database" example:"connected"`
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("application error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load()

	env := os.Getenv("APP_ENV")
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return errors.New("JWT_SECRET is required")
	}

	accessExpireMinutes := 15
	if raw := os.Getenv("JWT_ACCESS_EXPIRE_MINUTES"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			accessExpireMinutes = parsed
		}
	}

	refreshExpireHours := 24
	if raw := os.Getenv("JWT_REFRESH_EXPIRE_HOURS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			refreshExpireHours = parsed
		}
	} else if raw := os.Getenv("JWT_EXPIRE_HOURS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			refreshExpireHours = parsed
		}
	}

	isDev := env != "production"
	if !isDev {
		gin.SetMode(gin.ReleaseMode)
	}

	cookieSecure := !isDev
	if raw := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			cookieSecure = parsed
		}
	}
	cookieSameSite := http.SameSiteLaxMode
	switch strings.ToLower(strings.TrimSpace(os.Getenv("COOKIE_SAMESITE"))) {
	case "strict":
		cookieSameSite = http.SameSiteStrictMode
	case "none":
		cookieSameSite = http.SameSiteNoneMode
	}
	cookieCfg := auth.NewCookieConfig(cookieSecure, cookieSameSite)

	db, err := database.NewPostgres(context.Background(), dsn, isDev)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("failed to close database", "error", err)
		}
	}()

	router := gin.New()
	router.Use(gin.Recovery())

	corsOrigins := []string{"http://localhost:3000", "http://localhost:3001"}
	if rawOrigins := os.Getenv("CORS_ORIGINS"); rawOrigins != "" {
		parts := strings.Split(rawOrigins, ",")
		corsOrigins = make([]string, 0, len(parts))
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				corsOrigins = append(corsOrigins, trimmed)
			}
		}
	}
	router.Use(cors.New(cors.Config{
		AllowOrigins:     corsOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	config := huma.DefaultConfig("Recruitment ERP API", "1.0.0")
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearer": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
		},
	}
	api := humagin.New(router, config)

	huma.Get(api, "/health", func(ctx context.Context, _ *struct{}) (*HealthOutput, error) {
		if err := sqlDB.PingContext(ctx); err != nil {
			return nil, huma.Error503ServiceUnavailable("Database is not connected")
		}

		resp := &HealthOutput{}
		resp.Body.Status = "ok"
		resp.Body.Database = "connected"
		return resp, nil
	})

	q := query.Use(db)
	tokenMgr := auth.NewTokenManager(jwtSecret, time.Duration(accessExpireMinutes)*time.Minute)
	refreshStore := auth.NewRefreshStore(q, time.Duration(refreshExpireHours)*time.Hour)
	authSvc := auth.NewService(q, tokenMgr, refreshStore)

	authAPI := huma.NewGroup(api, "/api/v1/auth")
	auth.RegisterPublicRoutes(authAPI, authSvc, cookieCfg)

	jobpostingSvc := jobposting.NewService(q)
	publicAPI := huma.NewGroup(api, "/api/v1/public")
	jobposting.RegisterPublicRoutes(publicAPI, jobpostingSvc)

	adminAPI := huma.NewGroup(api, "/api/v1/admin")
	adminAPI.UseMiddleware(auth.RequiredAuth(api, tokenMgr))
	adminAPI.UseSimpleModifier(func(op *huma.Operation) {
		op.Security = []map[string][]string{{"bearer": {}}}
	})

	fileStore, err := storage.NewLocalStorage(os.Getenv("STORAGE_LOCAL_DIR"))
	if err != nil {
		return fmt.Errorf("init local storage: %w", err)
	}

	applicantSvc := applicant.NewService(q, tokenMgr, refreshStore, fileStore)

	portalAuthAPI := huma.NewGroup(api, "/api/v1/portal/auth")
	applicant.RegisterPublicRoutes(portalAuthAPI, publicAPI, applicantSvc, cookieCfg)

	portalAPI := huma.NewGroup(api, "/api/v1/portal")
	portalAPI.UseMiddleware(auth.RequiredApplicantAuth(api, tokenMgr))
	portalAPI.UseSimpleModifier(func(op *huma.Operation) {
		op.Security = []map[string][]string{{"bearer": {}}}
	})
	applicant.RegisterProtectedRoutes(portalAPI, applicantSvc)

	auth.RegisterProtectedRoutes(adminAPI, authSvc)

	deptSvc := department.NewService(q)
	department.RegisterRoutes(adminAPI, deptSvc)

	empTypeSvc := employmenttype.NewService(q)
	employmenttype.RegisterRoutes(adminAPI, empTypeSvc)

	jobLevelSvc := joblevel.NewService(q)
	joblevel.RegisterRoutes(adminAPI, jobLevelSvc)

	jobLocationSvc := joblocation.NewService(q)
	joblocation.RegisterRoutes(adminAPI, jobLocationSvc)

	skillSvc := skill.NewService(q)
	skill.RegisterRoutes(adminAPI, skillSvc)

	jobPostingSvc := jobposting.NewService(q)
	jobposting.RegisterAdminRoutes(adminAPI, jobPostingSvc)

	regionSvc := region.NewService()
	region.NewHandler(regionSvc).RegisterRoutes(api)

	applicationSvc := application.NewService(q, applicantSvc, fileStore)
	application.RegisterPortalRoutes(portalAPI, applicationSvc)
	application.RegisterAdminRoutes(adminAPI, applicationSvc)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		slog.Info("shutting down server")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("forced shutdown: %w", err)
	}

	return nil
}

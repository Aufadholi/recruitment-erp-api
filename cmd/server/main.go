package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	// Tambahkan di blok import:
	"recruitment-erp-api/internal/gen/query"
	"recruitment-erp-api/internal/modules/masterdata/department"

	"recruitment-erp-api/internal/database"
	"recruitment-erp-api/internal/modules/auth"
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

	_ = godotenv.Load()

	env := os.Getenv("APP_ENV")
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL is not set")
		os.Exit(1)
	}

	isDev := env != "production"
	if isDev {
		gin.SetMode(gin.ReleaseMode)
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		slog.Error("JWT_SECRET is required")
		os.Exit(1)
	}
	jwtExpireHours, _ := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))

	db, err := database.NewPostgres(context.Background(), dsn, isDev)
	if err != nil {
		slog.Error("Failed to Connect Database", "Errors", err)
		os.Exit(1)
	}
	sqlDB, _ := db.DB()
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("failed to close database", "error", err)
		}
	}()

	router := gin.New()
	router.Use(gin.Recovery())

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
	tokenMgr := auth.NewTokenManager(jwtSecret, jwtExpireHours)
	authSvc := auth.NewService(q, tokenMgr)

	authAPI := huma.NewGroup(api, "/api/v1/auth")
	auth.RegisterPublicRoutes(authAPI, authSvc)

	adminAPI := huma.NewGroup(api, "/api/v1/admin")
	adminAPI.UseMiddleware(auth.RequiredAuth(api, tokenMgr))
	adminAPI.UseSimpleModifier(func(op *huma.Operation) {
		op.Security = []map[string][]string{{"bearer": {}}}
	})
	auth.RegisterProtectedRoutes(adminAPI, authSvc)
	deptSvc := department.NewService(q)
	department.RegisterRoutes(adminAPI, deptSvc)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("Server Starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server errors", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("forced shutdown", "error", err)
	}
}

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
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

	db, err := database.NewPostgres(context.Background(), dsn, isDev)
	if err != nil {
		slog.Error("Failed to Connect Database", "Errors", err)
		os.Exit(1)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	router := gin.New()
	router.Use(gin.Recovery())

	config := huma.DefaultConfig("Recruitment ERP API", "1.0.0")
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

	adminAPI := huma.NewGroup(api, "/api/v1/admin")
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

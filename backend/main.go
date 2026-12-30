package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

var (
	Logger      *slog.Logger
	Conn        *pgxpool.Pool
	MinioClient *minio.Client
)

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func runHealthcheck(url string) {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		os.Exit(1)
	}
	os.Exit(0)
}

func init() {
	// Load .env when present (local dev), but never exit when missing (Docker / CI).
	_ = godotenv.Load()
	lvlStr := getEnv("LOG_LEVEL", "INFO")

	var lvl slog.Leveler

	switch lvlStr {
	case "DEBUG":
		lvl = slog.LevelDebug
	case "WARN":
		lvl = slog.LevelWarn
	case "ERROR":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	Logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
	Logger.Info("initialized env", "task", "init env")
}

func main() {
	healthcheck := flag.Bool("healthcheck", false, "run HTTP healthcheck against /api/health")
	flag.Parse()

	port := getEnv("PORT", "3000")
	if *healthcheck {
		runHealthcheck(fmt.Sprintf("http://127.0.0.1:%s/api/health", port))
	}

	ctx := context.Background()
	conStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		getEnv("POSTGRES_USER", "postgres"),
		getEnv("POSTGRES_PASSWORD", "postgres"),
		getEnv("POSTGRES_URL", "localhost"),
		getEnv("POSTGRES_PORT", "5432"),
		getEnv("POSTGRES_DB", "marmot"),
	)

	var err error
	Conn, err = pgxpool.New(ctx, conStr)
	if err != nil {
		Logger.Error("unable to connect to database", "error", err)
		os.Exit(1)
	}
	defer Conn.Close()

	if err := Conn.Ping(ctx); err != nil {
		Logger.Error("unable to ping database", "error", err)
		os.Exit(1)
	}

	// Initialize MinIO client
	minioHost := getEnv("MINIO_HOST", "localhost")
	minioPort := getEnv("MINIO_PORT", "9000")
	minioEndpoint := fmt.Sprintf("%s:%s", minioHost, minioPort)
	minioUseSSL := strings.EqualFold(getEnv("MINIO_USE_SSL", "false"), "true")

	MinioClient, err = minio.New(minioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(getEnv("MINIO_ROOT_USER", "minioadmin"), getEnv("MINIO_ROOT_PASSWORD", "minioadmin"), ""),
		Secure: minioUseSSL,
	})
	if err != nil {
		Logger.Error("unable to initialize MinIO client", "error", err)
		os.Exit(1)
	}
	Logger.Info("connected to MinIO", "endpoint", minioEndpoint)

	// Initialize edge sync table
	if err := InitEdgeDatapointsTable(ctx); err != nil {
		Logger.Warn("could not ensure edge_datapoints table", "error", err)
	}

	// Initialize extensions table & MinIO bucket
	if err := InitExtensionsTable(ctx); err != nil {
		Logger.Warn("could not ensure extensions table", "error", err)
	}

	// Initialize dashboards table. Must run after InitEdgeDatapointsTable,
	// because its site_id foreign key references the sites table.
	if err := InitDashboardsTable(ctx); err != nil {
		Logger.Warn("could not ensure dashboards table", "error", err)
	}

	router := chi.NewRouter()
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Register Health Check Endpoint
	router.Get("/api/health", HealthCheckHandler)

	// Register SVG Catalog Endpoints
	router.Post("/api/svgs/upload", UploadSVGHandler)
	router.Get("/api/svgs", ListSVGHandler)
	router.Get("/api/svgs/{id}/content", GetSVGContentHandler)
	router.Delete("/api/svgs/{id}", DeleteSVGHandler)

	// Register Edge Sync Endpoint
	router.Post("/api/edge/datapoints", SyncEdgeDatapointsHandler)

	// Register Site Management Endpoints
	router.Get("/api/sites", ListSitesHandler)
	router.Post("/api/sites", CreateSiteHandler)
	router.Get("/api/sites/{id}", GetSiteHandler)
	router.Put("/api/sites/{id}", UpdateSiteHandler)
	router.Delete("/api/sites/{id}", DeleteSiteHandler)

	// Register Historical Telemetry Query Endpoint
	router.Get("/api/telemetry/history", GetTelemetryHistoryHandler)

	// Register Extension Endpoints
	router.Post("/api/extensions/upload", UploadExtensionHandler)
	router.Get("/api/extensions", ListExtensionsHandler)
	router.Get("/api/extensions/{id}/bundle", GetExtensionBundleHandler)
	router.Delete("/api/extensions/{id}", DeleteExtensionHandler)
	router.Patch("/api/extensions/{id}/toggle", ToggleExtensionHandler)

	// Register Dashboard Persistence Endpoints
	router.Get("/api/dashboards", ListDashboardsHandler)
	router.Post("/api/dashboards", CreateDashboardHandler)
	router.Get("/api/dashboards/{id}", GetDashboardHandler)
	router.Put("/api/dashboards/{id}", UpdateDashboardHandler)
	router.Delete("/api/dashboards/{id}", DeleteDashboardHandler)
	router.Post("/api/dashboards/{id}/duplicate", DuplicateDashboardHandler)

	api := humachi.New(router, huma.DefaultConfig("marmot", "0.0.1"))

	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Path:          "/api/datapoints",
		Summary:       "Fetches unique datapoints",
		Tags:          []string{"Datapoints"},
		DefaultStatus: http.StatusOK,
	}, GetDatapoints)

	// An explicit server with timeouts.
	//
	// `http.ListenAndServe` builds a zero-value http.Server, which leaves
	// IdleTimeout, ReadTimeout and WriteTimeout at 0 — meaning "never". Idle
	// keep-alive connections then stay open indefinitely, and the Vite dev proxy
	// can hand a new request to a socket that has already been torn down. That
	// surfaces as an intermittent 502 Bad Gateway from :5173 while nothing is
	// logged here, because the request never reaches this process.
	//
	// IdleTimeout is the important one: it makes this server the predictable
	// closer, so pooled connections are retired before the proxy reuses them.
	listenAddr := getEnv("LISTEN_ADDR", fmt.Sprintf("0.0.0.0:%s", port))
	server := &http.Server{
		Addr:              listenAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       15 * time.Second,
	}

	go func() {
		Logger.Info("server listening", "addr", listenAddr, "docs", fmt.Sprintf("http://%s/docs", listenAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			Logger.Error("unable to startup webserver", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	Logger.Info("shutting down marmot-cloud...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		Logger.Error("graceful shutdown failed", "error", err)
	}
	Logger.Info("marmot-cloud stopped")
}

type componentHealth struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// HealthCheckHandler checks real PostgreSQL and MinIO connectivity for Admin Diagnostics.
func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	dbHealth := componentHealth{
		Status:  "healthy",
		Message: "Central PostgreSQL config store connected",
	}
	if Conn == nil {
		dbHealth = componentHealth{Status: "down", Message: "Database pool not initialized"}
	} else if err := Conn.Ping(ctx); err != nil {
		dbHealth = componentHealth{Status: "down", Message: "Database unreachable: " + err.Error()}
	}

	minioHealth := componentHealth{
		Status:  "healthy",
		Message: "Central S3 Object Storage active",
	}
	if MinioClient == nil {
		minioHealth = componentHealth{Status: "down", Message: "MinIO client not initialized"}
	} else if exists, err := MinioClient.BucketExists(ctx, ExtensionsBucketName); err != nil {
		minioHealth = componentHealth{Status: "down", Message: "MinIO unreachable: " + err.Error()}
	} else if !exists {
		minioHealth = componentHealth{Status: "degraded", Message: fmt.Sprintf("Bucket '%s' missing", ExtensionsBucketName)}
	}

	overall := "healthy"
	httpStatus := http.StatusOK
	if dbHealth.Status == "down" || minioHealth.Status == "down" {
		overall = "degraded"
		httpStatus = http.StatusServiceUnavailable
	} else if minioHealth.Status == "degraded" {
		overall = "degraded"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status":   overall,
		"cloudApi": componentHealth{Status: "healthy", Message: "Cloud REST API online & responsive"},
		"database": dbHealth,
		"minio":    minioHealth,
	})
}

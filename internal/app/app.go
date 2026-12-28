package app

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/LewisHendy2605/VehicleScout/internal/logger"
	"github.com/LewisHendy2605/VehicleScout/internal/middleware"
	"github.com/LewisHendy2605/VehicleScout/internal/routes"
	"github.com/LewisHendy2605/VehicleScout/public"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func NewApp() error {
	// Load environment
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("loading .env file: %w", err)
	}

	// Initialize logger
	logger, err := logger.New("app")
	if err != nil {
		return fmt.Errorf("initializing logger: %w", err)
	}

	slog.SetDefault(logger)

	// Validate environment
	protocol := strings.ToLower(os.Getenv("PROTOCOL"))
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	if protocol != "http" && protocol != "https" {
		return errors.New("PROTOCOL must be either http or https")
	}

	if host == "" {
		return errors.New("HOST is required")
	}

	if net.ParseIP(host) == nil {
		if strings.ContainsAny(host, "/:@?#") {
			return errors.New("HOST must be a hostname or IP address")
		}

		if _, err := url.Parse("http://" + host); err != nil {
			return errors.New("HOST is invalid")
		}
	}

	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return errors.New("PORT must be between 1 and 65535")
	}

	// Initialize router
	r := chi.NewRouter()

	// Middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.ClientIPFromHeader("CF-Connecting-IP"))
	r.Use(middleware.Logger(logger))
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.Timeout(30 * time.Second))
	r.Use(chiMiddleware.Compress(5))
	r.Use(chiMiddleware.CleanPath)

	// Redirects
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/dashboard", http.StatusFound)
	})

	// Routes
	r.Mount("/dashboard", routes.DashboardRoutes())
	r.Mount("/lookup", routes.LookupRoutes())

	// File Server
	publicFS, err := fs.Sub(public.Files, ".")
	if err != nil {
		return fmt.Errorf("creating public filesystem: %w", err)
	}
	FileServer(r, "/public", http.FS(publicFS))

	// Start server
	address := net.JoinHostPort(host, port)

	slog.Info("server starting",
		"protocol", protocol,
		"host", host,
		"port", port,
	)

	if protocol == "https" {
		return http.ListenAndServeTLS(address, os.Getenv("TLS_CERT"), os.Getenv("TLS_KEY"), r)
	}

	return http.ListenAndServe(address, r)
}

// static files from a http.FileSystem.
func FileServer(r chi.Router, path string, root http.FileSystem) {
	if strings.ContainsAny(path, "{}*") {
		panic("FileServer does not permit any URL parameters.")
	}

	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", 301).ServeHTTP)
		path += "/"
	}
	path += "*"

	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

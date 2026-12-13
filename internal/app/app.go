package app

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/LewisHendy2605/VehicleScout/internal/logger"
	"github.com/LewisHendy2605/VehicleScout/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
)

func NewApp() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	logger, err := logger.New("app")
	if err != nil {
		log.Fatal(err)
	}

	slog.SetDefault(logger)

	r := chi.NewRouter()
	/// r.Use(middleware.Logger)
	r.Use(middleware.Logger(logger))
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello World!"))
	})

	protocol := strings.ToLower(os.Getenv("PROTOCOL"))
	host := os.Getenv("HOST")
	port := os.Getenv("PORT")

	// fmt.Printf("Server listening on %s://%s:%s \r\n", protocol, host, port)
	slog.Info("server listening", "port", port, "host", host)

	if protocol == "http" {
		http.ListenAndServe(fmt.Sprintf("%s:%s", host, port), r)
	} else {
		slog.Error("unsupported protocol", "protocol", protocol)
	}

}

package main

import (
	"log/slog"
	"os"

	"github.com/LewisHendy2605/VehicleScout/internal/app"
)

func main() {
	if err := app.NewApp(); err != nil {
		slog.Error("application failed", "error", err)
		os.Exit(1)
	}
}

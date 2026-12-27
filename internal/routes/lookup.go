package routes

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/LewisHendy2605/VehicleScout/internal/dvla"
	"github.com/LewisHendy2605/VehicleScout/internal/ui"
	"github.com/go-chi/chi/v5"
)

func LookupRoutes() *chi.Mux {
	router := chi.NewRouter()

	router.Get("/", getLookup)

	return router
}

func getLookup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	regParam := r.URL.Query().Get("registration")

	if regParam == "" {
		http.Error(w, "Registration number is required", http.StatusBadRequest)
		return
	}

	slog.Debug("new vehicle lookup")

	client := dvla.NewClient(dvla.Config{
		APIKey: os.Getenv("DVLA_API_KEY"),
	})

	vehicle, err := client.GetVehicle(ctx, regParam)
	if err != nil {
		slog.Error("vehicle lookup failed", "error", err)

		http.Error(w, "Unable to retrieve vehicle details", http.StatusBadGateway)
		return
	}

	slog.Info("vehicle lookup successful", "make", vehicle.Make)

	err = ui.LookupPage(vehicle).Render(ctx, w)
	if err != nil {
		slog.Error("rendering lookup page", "error", err)
		return
	}
}

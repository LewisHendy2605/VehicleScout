package routes

import (
	"log/slog"
	"net/http"

	"github.com/LewisHendy2605/VehicleScout/internal/ui"
	"github.com/go-chi/chi/v5"
)

func DashboardRoutes() *chi.Mux {
	router := chi.NewRouter()

	router.Get("/", getDashboard)

	return router
}

func getDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	err := ui.DashboardPage().Render(ctx, w)
	if err != nil {
		slog.Error("rendering dashboard", "error", err)
	}
}

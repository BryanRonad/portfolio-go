package portfolio

import (
	"database/sql"
	"net/http"

	"portfolio/backend/internal/services/portfolio/handlers"
)

func RegisterRoutes(mux *http.ServeMux, db *sql.DB) {
	h := handlers.NewHandler(db)

	mux.HandleFunc("GET /api/v1/about", h.GetAbout)
	mux.HandleFunc("POST /api/v1/about", h.UpdateAbout)

	mux.HandleFunc("GET /api/v1/experience", h.GetAllExperiences)
	mux.HandleFunc("POST /api/v1/experience", h.CreateExperience)
	mux.HandleFunc("PUT /api/v1/experience/{id}", h.UpdateExperience)
	mux.HandleFunc("DELETE /api/v1/experience/{id}", h.DeleteExperience)

	mux.HandleFunc("GET /api/v1/projects", h.GetAllProjects)
	mux.HandleFunc("POST /api/v1/projects", h.CreateProject)
	mux.HandleFunc("PUT /api/v1/projects/{id}", h.UpdateProject)
	mux.HandleFunc("DELETE /api/v1/projects/{id}", h.DeleteProject)

	mux.HandleFunc("GET /api/v1/resume", h.GetResume)
	mux.HandleFunc("POST /api/v1/resume", h.UpdateResume)
}

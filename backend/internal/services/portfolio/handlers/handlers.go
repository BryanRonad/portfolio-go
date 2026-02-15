package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"portfolio/backend/internal/common/logger"
	"portfolio/backend/internal/common/response"
	"portfolio/backend/internal/services/portfolio/models"
	"portfolio/backend/internal/services/portfolio/repository"
)

type Handler struct {
	aboutRepo      *repository.AboutRepository
	experienceRepo *repository.ExperienceRepository
	projectRepo    *repository.ProjectRepository
	resumeRepo     *repository.ResumeRepository
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{
		aboutRepo:      repository.NewAboutRepository(db),
		experienceRepo: repository.NewExperienceRepository(db),
		projectRepo:    repository.NewProjectRepository(db),
		resumeRepo:     repository.NewResumeRepository(db),
	}
}

func (h *Handler) GetAbout(w http.ResponseWriter, r *http.Request) {
	about, err := h.aboutRepo.GetAbout()
	if err != nil {
		logger.Error("get about failed", "error", err)
		response.SendSuccess(w, http.StatusOK, struct{}{})
		return
	}
	response.SendSuccess(w, http.StatusOK, about)
}

func (h *Handler) UpdateAbout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" {
		response.SendError(w, http.StatusBadRequest, "content required")
		return
	}

	about, err := h.aboutRepo.UpdateAbout(req.Content)
	if err != nil {
		logger.Error("update about failed", "error", err)
		response.SendError(w, http.StatusInternalServerError, "failed to update")
		return
	}
	response.SendSuccess(w, http.StatusOK, about)
}

func (h *Handler) GetAllExperiences(w http.ResponseWriter, r *http.Request) {
	experiences, err := h.experienceRepo.GetAllExperiences()
	if err != nil {
		logger.Error("get experiences failed", "error", err)
		response.SendError(w, http.StatusInternalServerError, "failed to fetch")
		return
	}
	if experiences == nil {
		experiences = []models.Experience{}
	}
	response.SendSuccess(w, http.StatusOK, experiences)
}

func (h *Handler) CreateExperience(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Company      string   `json:"company"`
		Role         string   `json:"role"`
		StartDate    string   `json:"start_date"`
		EndDate      *string  `json:"end_date,omitempty"`
		Description  string   `json:"description"`
		Descriptions []string `json:"descriptions"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Company == "" || req.Role == "" || req.StartDate == "" {
		response.SendError(w, http.StatusBadRequest, "company, role, start_date required")
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid start_date format")
		return
	}

	var endDate *time.Time
	if req.EndDate != nil {
		parsed, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			response.SendError(w, http.StatusBadRequest, "invalid end_date format")
			return
		}
		endDate = &parsed
	}

	description := req.Description
	if len(req.Descriptions) > 0 {
		description = req.Descriptions[0]
	}

	exp, err := h.experienceRepo.CreateExperience(req.Company, req.Role, description, startDate, endDate)
	if err != nil {
		logger.Error("create experience failed", "error", err)
		response.SendError(w, http.StatusInternalServerError, "failed to create")
		return
	}

	if len(req.Descriptions) > 0 {
		exp.Descriptions = req.Descriptions
	}

	response.SendSuccess(w, http.StatusCreated, exp)
}

func (h *Handler) UpdateExperience(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req struct {
		Company      string   `json:"company"`
		Role         string   `json:"role"`
		StartDate    string   `json:"start_date"`
		EndDate      *string  `json:"end_date,omitempty"`
		Description  string   `json:"description"`
		Descriptions []string `json:"descriptions"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Company == "" || req.Role == "" || req.StartDate == "" {
		response.SendError(w, http.StatusBadRequest, "company, role, start_date required")
		return
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid start_date format")
		return
	}

	var endDate *time.Time
	if req.EndDate != nil {
		parsed, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			response.SendError(w, http.StatusBadRequest, "invalid end_date format")
			return
		}
		endDate = &parsed
	}

	description := req.Description
	if len(req.Descriptions) > 0 {
		description = req.Descriptions[0]
	}

	exp, err := h.experienceRepo.UpdateExperience(id, req.Company, req.Role, description, startDate, endDate)
	if err != nil {
		logger.Error("update experience failed", "error", err)
		response.SendError(w, http.StatusNotFound, "not found")
		return
	}

	if len(req.Descriptions) > 0 {
		exp.Descriptions = req.Descriptions
	}

	response.SendSuccess(w, http.StatusOK, exp)
}

func (h *Handler) DeleteExperience(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.experienceRepo.DeleteExperience(id); err != nil {
		logger.Error("delete experience failed", "error", err)
		response.SendError(w, http.StatusNotFound, "not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetAllProjects(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projectRepo.GetAllProjects()
	if err != nil {
		logger.Error("get projects failed", "error", err)
		response.SendError(w, http.StatusInternalServerError, "failed to fetch")
		return
	}
	if projects == nil {
		projects = []models.Project{}
	}
	response.SendSuccess(w, http.StatusOK, projects)
}

func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string                `json:"title"`
		Description string                `json:"description"`
		Link        string                `json:"link"`
		Tags        []string              `json:"tags"`
		Media       []models.ProjectMedia `json:"media"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		response.SendError(w, http.StatusBadRequest, "title required")
		return
	}

	proj, err := h.projectRepo.CreateProject(req.Title, req.Description, req.Link, req.Tags, req.Media)
	if err != nil {
		logger.Error("create project failed", "error", err)
		response.SendError(w, http.StatusInternalServerError, "failed to create")
		return
	}

	response.SendSuccess(w, http.StatusCreated, proj)
}

func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req struct {
		Title       string                `json:"title"`
		Description string                `json:"description"`
		Link        string                `json:"link"`
		Tags        []string              `json:"tags"`
		Media       []models.ProjectMedia `json:"media"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		response.SendError(w, http.StatusBadRequest, "title required")
		return
	}

	proj, err := h.projectRepo.UpdateProject(id, req.Title, req.Description, req.Link, req.Tags, req.Media)
	if err != nil {
		logger.Error("update project failed", "error", err)
		response.SendError(w, http.StatusNotFound, "not found")
		return
	}

	response.SendSuccess(w, http.StatusOK, proj)
}

func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.projectRepo.DeleteProject(id); err != nil {
		logger.Error("delete project failed", "error", err)
		response.SendError(w, http.StatusNotFound, "not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetResume(w http.ResponseWriter, r *http.Request) {
	resume, err := h.resumeRepo.GetResume()
	if err != nil {
		logger.Error("get resume failed", "error", err)
		response.SendError(w, http.StatusNotFound, "not found")
		return
	}
	response.SendSuccess(w, http.StatusOK, resume)
}

func (h *Handler) UpdateResume(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Content == "" {
		response.SendError(w, http.StatusBadRequest, "content required")
		return
	}

	resume, err := h.resumeRepo.UpdateResume(req.Content)
	if err != nil {
		logger.Error("update resume failed", "error", err)
		response.SendError(w, http.StatusInternalServerError, "failed to update")
		return
	}

	response.SendSuccess(w, http.StatusOK, resume)
}

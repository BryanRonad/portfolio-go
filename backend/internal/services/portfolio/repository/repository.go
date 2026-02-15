package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"portfolio/backend/internal/services/portfolio/models"
)

func marshalJSON(data interface{}) interface{} {
	b, err := json.Marshal(data)
	if err != nil {
		return nil
	}
	return string(b)
}

func unmarshalJSON(data []byte, v interface{}) error {
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, v)
}

type AboutRepository struct {
	db *sql.DB
}

func NewAboutRepository(db *sql.DB) *AboutRepository {
	return &AboutRepository{db: db}
}

func (r *AboutRepository) GetAbout() (*models.About, error) {
	row := r.db.QueryRow("SELECT id, content, updated_at FROM about LIMIT 1")
	var a models.About
	err := row.Scan(&a.ID, &a.Content, &a.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AboutRepository) UpdateAbout(content string) (*models.About, error) {
	result, err := r.db.Exec("UPDATE about SET content = ?, updated_at = NOW() WHERE id = 1", content)
	if err != nil {
		return nil, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rows == 0 {
		_, err := r.db.Exec("INSERT INTO about (id, content, updated_at) VALUES (1, ?, NOW())", content)
		if err != nil {
			return nil, err
		}
	}

	return r.GetAbout()
}

type ExperienceRepository struct {
	db *sql.DB
}

func NewExperienceRepository(db *sql.DB) *ExperienceRepository {
	return &ExperienceRepository{db: db}
}

func (r *ExperienceRepository) GetAllExperiences() ([]models.Experience, error) {
	rows, err := r.db.Query(`
		SELECT id, company, role, start_date, end_date, description, 
		       COALESCE(descriptions, JSON_ARRAY()) as descriptions, created_at, updated_at
		FROM experience
		ORDER BY start_date DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exps []models.Experience
	for rows.Next() {
		var e models.Experience
		var descJSON []byte
		err := rows.Scan(&e.ID, &e.Company, &e.Role, &e.StartDate, &e.EndDate,
			&e.Description, &descJSON, &e.CreatedAt, &e.UpdatedAt)
		if err != nil {
			return nil, err
		}
		unmarshalJSON(descJSON, &e.Descriptions)
		exps = append(exps, e)
	}
	return exps, rows.Err()
}

func (r *ExperienceRepository) GetExperienceByID(id int) (*models.Experience, error) {
	row := r.db.QueryRow(`
		SELECT id, company, role, start_date, end_date, description,
		       COALESCE(descriptions, JSON_ARRAY()) as descriptions, created_at, updated_at
		FROM experience
		WHERE id = ?
	`, id)

	var e models.Experience
	var descJSON []byte
	err := row.Scan(&e.ID, &e.Company, &e.Role, &e.StartDate, &e.EndDate,
		&e.Description, &descJSON, &e.CreatedAt, &e.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	unmarshalJSON(descJSON, &e.Descriptions)
	return &e, nil
}

func (r *ExperienceRepository) CreateExperience(company, role, description string, startDate time.Time, endDate *time.Time) (*models.Experience, error) {
	descriptions := []string{}
	if description != "" {
		descriptions = []string{description}
	}

	result, err := r.db.Exec(`
		INSERT INTO experience (company, role, start_date, end_date, description, descriptions, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, company, role, startDate, endDate, description, marshalJSON(descriptions))
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetExperienceByID(int(id))
}

func (r *ExperienceRepository) UpdateExperience(id int, company, role, description string, startDate time.Time, endDate *time.Time) (*models.Experience, error) {
	descriptions := []string{}
	if description != "" {
		descriptions = []string{description}
	}

	result, err := r.db.Exec(`
		UPDATE experience
		SET company = ?, role = ?, start_date = ?, end_date = ?, description = ?, descriptions = ?, updated_at = NOW()
		WHERE id = ?
	`, company, role, startDate, endDate, description, marshalJSON(descriptions), id)
	if err != nil {
		return nil, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, fmt.Errorf("not found")
	}

	return r.GetExperienceByID(id)
}

func (r *ExperienceRepository) DeleteExperience(id int) error {
	result, err := r.db.Exec("DELETE FROM experience WHERE id = ?", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

type ProjectRepository struct {
	db *sql.DB
}

func NewProjectRepository(db *sql.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) GetAllProjects() ([]models.Project, error) {
	rows, err := r.db.Query(`
		SELECT id, title, description, link, 
		       COALESCE(tags, JSON_ARRAY()) as tags, COALESCE(media, JSON_ARRAY()) as media,
		       created_at, updated_at
		FROM projects
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projs []models.Project
	for rows.Next() {
		var p models.Project
		var tagsJSON, mediaJSON []byte
		err := rows.Scan(&p.ID, &p.Title, &p.Description, &p.Link, &tagsJSON, &mediaJSON, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		unmarshalJSON(tagsJSON, &p.Tags)
		unmarshalJSON(mediaJSON, &p.Media)
		projs = append(projs, p)
	}
	return projs, rows.Err()
}

func (r *ProjectRepository) GetProjectByID(id int) (*models.Project, error) {
	row := r.db.QueryRow(`
		SELECT id, title, description, link,
		       COALESCE(tags, JSON_ARRAY()) as tags, COALESCE(media, JSON_ARRAY()) as media,
		       created_at, updated_at
		FROM projects
		WHERE id = ?
	`, id)

	var p models.Project
	var tagsJSON, mediaJSON []byte
	err := row.Scan(&p.ID, &p.Title, &p.Description, &p.Link, &tagsJSON, &mediaJSON, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	unmarshalJSON(tagsJSON, &p.Tags)
	unmarshalJSON(mediaJSON, &p.Media)
	return &p, nil
}

func (r *ProjectRepository) CreateProject(title, description, link string, tags []string, media []models.ProjectMedia) (*models.Project, error) {
	result, err := r.db.Exec(`
		INSERT INTO projects (title, description, link, tags, media, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())
	`, title, description, link, marshalJSON(tags), marshalJSON(media))
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetProjectByID(int(id))
}

func (r *ProjectRepository) UpdateProject(id int, title, description, link string, tags []string, media []models.ProjectMedia) (*models.Project, error) {
	result, err := r.db.Exec(`
		UPDATE projects
		SET title = ?, description = ?, link = ?, tags = ?, media = ?, updated_at = NOW()
		WHERE id = ?
	`, title, description, link, marshalJSON(tags), marshalJSON(media), id)
	if err != nil {
		return nil, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rows == 0 {
		return nil, fmt.Errorf("not found")
	}

	return r.GetProjectByID(id)
}

func (r *ProjectRepository) DeleteProject(id int) error {
	result, err := r.db.Exec("DELETE FROM projects WHERE id = ?", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

type ResumeRepository struct {
	db *sql.DB
}

func NewResumeRepository(db *sql.DB) *ResumeRepository {
	return &ResumeRepository{db: db}
}

func (r *ResumeRepository) GetResume() (*models.Resume, error) {
	row := r.db.QueryRow("SELECT id, content, updated_at FROM resume LIMIT 1")
	var res models.Resume
	err := row.Scan(&res.ID, &res.Content, &res.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("not found")
	}
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *ResumeRepository) UpdateResume(content string) (*models.Resume, error) {
	result, err := r.db.Exec("UPDATE resume SET content = ?, updated_at = NOW() WHERE id = 1", content)
	if err != nil {
		return nil, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rows == 0 {
		_, err := r.db.Exec("INSERT INTO resume (id, content, updated_at) VALUES (1, ?, NOW())", content)
		if err != nil {
			return nil, err
		}
	}

	return r.GetResume()
}

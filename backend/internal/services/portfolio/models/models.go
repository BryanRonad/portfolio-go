package models

import "time"

type About struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Experience struct {
	ID           int        `json:"id"`
	Company      string     `json:"company"`
	Role         string     `json:"role"`
	StartDate    time.Time  `json:"start_date"`
	EndDate      *time.Time `json:"end_date,omitempty"`
	Description  string     `json:"description"`
	Descriptions []string   `json:"descriptions"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type ProjectMedia struct {
	Type    string `json:"type"`
	URL     string `json:"url"`
	Caption string `json:"caption"`
	VideoID string `json:"video_id,omitempty"`
}

type Project struct {
	ID          int            `json:"id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Link        string         `json:"link"`
	Tags        []string       `json:"tags"`
	Media       []ProjectMedia `json:"media"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type Resume struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

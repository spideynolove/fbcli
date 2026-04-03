package auth

import (
	"time"
)

type TokenMetadata struct {
	UserID    string    `json:"user_id"`
	Scopes    []string  `json:"scopes"`
	ExpiresAt time.Time `json:"expires_at"`
	AppID     string    `json:"app_id"`
}

type TokenStatus struct {
	IsValid         bool      `json:"is_valid"`
	ExpiresAt       time.Time `json:"expires_at"`
	Scopes          []string  `json:"scopes"`
	ExpiresInDays   int64     `json:"expires_in_days"`
	RequiresRefresh bool      `json:"requires_refresh"`
}

type Page struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	AccessToken string   `json:"access_token"`
	Tasks       []string `json:"tasks"`
}

type PagesResponse struct {
	Data []Page `json:"data"`
}

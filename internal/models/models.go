package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	UserID       uuid.UUID
	Login        string
	PasswordHash []byte
	CreatedAt    int64
}

type InfoDocument struct {
	ID       uuid.UUID              `json:"id"`
	Name     string                 `json:"name"`
	File     bool                   `json:"file"`
	Public   bool                   `json:"public" `
	Token    string                 `json:"token"`
	Mime     string                 `json:"mime"`
	Grant    []string               `json:"grant"`
	JsonData map[string]interface{} `json:"json"`
	Created  time.Time              `json:"created"`
}

type DocsQuery struct {
	Login       string
	FilterKey   string
	FilterValue string
	Limit       int
}


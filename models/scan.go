package models

import "time"

type ScanResult struct {
	ID         uint      `gorm:"primaryKey"   json:"id"`
	Filename   string    `gorm:"size:255;not null" json:"filename"`
	Text       string    `gorm:"type:text"    json:"text"`
	Confidence float64   `json:"confidence"`
	Language   string    `gorm:"size:50"      json:"language"`
	FileSize   int       `json:"file_size"`
	CreatedAt  time.Time `json:"created_at"`
}

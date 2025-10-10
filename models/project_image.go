package models

import (
	"time"

	"gorm.io/gorm"
)

type ProjectImage struct {
	ImageID      uint           `json:"image_id" gorm:"primaryKey;autoIncrement"`
	ProjectID    uint           `json:"project_id" gorm:"not null"`
	ImageURL     string         `json:"image_url" gorm:"not null"`
	ImageAltText string         `json:"image_alt_text"`
	DisplayOrder int            `json:"display_order" gorm:"default:0"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`

	// Relationships
	Project Project `json:"project" gorm:"foreignKey:ProjectID"`
}

type ProjectImageCreateRequest struct {
	ImageURL     string `json:"image_url"`
	ImageAltText string `json:"image_alt_text"`
	DisplayOrder int    `json:"display_order"`
}

type ProjectImageResponse struct {
	ImageID      uint   `json:"image_id"`
	ProjectID    uint   `json:"project_id"`
	ImageURL     string `json:"image_url"`
	ImageAltText string `json:"image_alt_text"`
	DisplayOrder int    `json:"display_order"`
	CreatedAt    time.Time `json:"created_at"`
}

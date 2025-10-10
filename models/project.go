package models

import (
	"time"

	"gorm.io/gorm"
)

type Project struct {
	ProjectID   uint           `json:"project_id" gorm:"primaryKey;autoIncrement"`
	Title       string         `json:"title" gorm:"not null;uniqueIndex"`
	Description string         `json:"description"`
	Images      []ProjectImage `json:"images" gorm:"foreignKey:ProjectID"`
	BasePrice   float64        `json:"base_price" gorm:"type:decimal(10,2);not null"`
	ProjectType string         `json:"project_type" gorm:"default:'NORMAL';check:project_type IN ('VIP', 'NORMAL')"`
	BidStatus   string         `json:"bid_status" gorm:"default:'progress'"`
	CreatedBy   uint           `json:"created_by" gorm:"not null"`
	EndDate     time.Time      `json:"end_date" gorm:"not null"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	Creator User  `json:"creator" gorm:"foreignKey:CreatedBy"`
	Bids    []Bid `json:"bids" gorm:"foreignKey:ProjectID"`
}

type ProjectCreateRequest struct {
	Title       string                      `json:"title"`
	Description string                      `json:"description"`
	Images      []ProjectImageCreateRequest `json:"images"`
	BasePrice   float64                     `json:"base_price"`
	EndDate     time.Time                   `json:"end_date"`
}

type ProjectResponse struct {
	ProjectID   uint                   `json:"project_id"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Images      []ProjectImageResponse `json:"images"`
	BasePrice   float64                `json:"base_price"`
	ProjectType string                 `json:"project_type"`
	BidStatus   string                 `json:"bid_status"`
	CreatedBy   uint                   `json:"created_by"`
	Creator     UserResponse           `json:"creator"`
	EndDate     time.Time              `json:"end_date"`
	CreatedAt   time.Time              `json:"created_at"`
	BidCount    int                    `json:"bid_count"`
}

type ProjectListResponse struct {
	Projects []ProjectResponse `json:"projects"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	Limit    int               `json:"limit"`
}

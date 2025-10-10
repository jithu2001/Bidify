package models

import (
	"time"

	"gorm.io/gorm"
)

type Bid struct {
	BidID     uint           `json:"bid_id" gorm:"primaryKey;autoIncrement"`
	ProjectID uint           `json:"project_id" gorm:"not null"`
	UserID    uint           `json:"user_id" gorm:"not null"`
	BidAmount float64        `json:"bid_amount" gorm:"type:decimal(10,2);not null"`
	BidStatus string         `json:"bid_status" gorm:"default:'progress'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Project Project `json:"project" gorm:"foreignKey:ProjectID;references:ProjectID"`
	User    User    `json:"user" gorm:"foreignKey:UserID;references:UserID"`
}

type BidCreateRequest struct {
	ProjectID uint    `json:"project_id" validate:"required"`
	BidAmount float64 `json:"bid_amount" validate:"required,gt=0"`
}

type BidResponse struct {
	BidID     uint         `json:"bid_id"`
	ProjectID uint         `json:"project_id"`
	UserID    uint         `json:"user_id"`
	BidAmount float64      `json:"bid_amount"`
	BidStatus string       `json:"bid_status"`
	CreatedAt time.Time    `json:"created_at"`
	User      UserResponse `json:"user"`
}

type BidListResponse struct {
	Bids  []BidResponse `json:"bids"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

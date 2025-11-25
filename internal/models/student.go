package models

import (
	"time"

	"gorm.io/gorm"
)

type Student struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Name          string         `gorm:"size:100;not null" json:"name"`
	Gender        string         `gorm:"size:10" json:"gender"`
	Birthday      *time.Time     `json:"birthday"`
	InstitutionID uint           `gorm:"index;not null" json:"institution_id"`
	Institution   *Institution   `gorm:"foreignKey:InstitutionID" json:"institution,omitempty"`
	ParentID      uint           `gorm:"index;not null" json:"parent_id"`
	Parent        *User          `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Active        bool           `gorm:"default:true" json:"active"`
}

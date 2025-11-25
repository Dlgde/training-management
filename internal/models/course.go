package models

import (
	"time"

	"gorm.io/gorm"
)

type Course struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Name          string         `gorm:"size:200;not null" json:"name"`
	Type          string         `gorm:"size:50" json:"type"`
	Description   string         `gorm:"type:text" json:"description"`
	InstitutionID uint           `gorm:"index;not null" json:"institution_id"`
	Institution   *Institution   `gorm:"foreignKey:InstitutionID" json:"institution,omitempty"`
	Active        bool           `gorm:"default:true" json:"active"`
}

type CoursePackage struct {
	ID             uint           `gorm:"primarykey" json:"id"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
	StudentID      uint           `gorm:"index;not null" json:"student_id"`
	Student        *Student       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	CourseID       uint           `gorm:"index;not null" json:"course_id"`
	Course         *Course        `gorm:"foreignKey:CourseID" json:"course,omitempty"`
	TotalHours     int            `gorm:"not null" json:"total_hours"`
	RemainingHours int            `gorm:"not null" json:"remaining_hours"`
	Price          float64        `gorm:"type:decimal(10,2)" json:"price"`
	ValidFrom      time.Time      `json:"valid_from"`
	ValidUntil     time.Time      `json:"valid_until"`
	Active         bool           `gorm:"default:true" json:"active"`
}

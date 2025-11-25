package models

import (
	"time"

	"gorm.io/gorm"
)

type ScheduleStatus string

const (
	ScheduleStatusPending   ScheduleStatus = "pending"
	ScheduleStatusOngoing   ScheduleStatus = "ongoing"
	ScheduleStatusCompleted ScheduleStatus = "completed"
	ScheduleStatusCancelled ScheduleStatus = "cancelled"
)

type Schedule struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	CourseID      uint           `gorm:"index;not null" json:"course_id"`
	Course        *Course        `gorm:"foreignKey:CourseID" json:"course,omitempty"`
	TeacherID     uint           `gorm:"index;not null" json:"teacher_id"`
	Teacher       *User          `gorm:"foreignKey:TeacherID" json:"teacher,omitempty"`
	StartTime     time.Time      `gorm:"not null" json:"start_time"`
	EndTime       time.Time      `gorm:"not null" json:"end_time"`
	Classroom     string         `gorm:"size:100" json:"classroom"`
	Capacity      int            `gorm:"default:20" json:"capacity"`
	Status        ScheduleStatus `gorm:"size:20;default:'pending'" json:"status"`
	InstitutionID uint           `gorm:"index;not null" json:"institution_id"`
	Institution   *Institution   `gorm:"foreignKey:InstitutionID" json:"institution,omitempty"`
}

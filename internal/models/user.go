package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleSuperAdmin UserRole = "super_admin"
	RoleAdmin      UserRole = "admin"
	RoleTeacher    UserRole = "teacher"
	RoleParent     UserRole = "parent"
)

type User struct {
	ID            uint           `gorm:"primarykey" json:"id"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
	Username      string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Password      string         `gorm:"size:255;not null" json:"-"`
	Name          string         `gorm:"size:100;not null" json:"name"`
	Phone         string         `gorm:"size:20" json:"phone"`
	Role          UserRole       `gorm:"size:20;not null" json:"role"`
	InstitutionID *uint          `gorm:"index" json:"institution_id"`
	Institution   *Institution   `gorm:"foreignKey:InstitutionID" json:"institution,omitempty"`
	Active        bool           `gorm:"default:true" json:"active"`
}

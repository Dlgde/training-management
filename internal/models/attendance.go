package models

import (
	"time"

	"gorm.io/gorm"
)

type AttendanceStatus string

const (
	AttendanceNormal AttendanceStatus = "normal"
	AttendanceLate   AttendanceStatus = "late"
	AttendanceLeave  AttendanceStatus = "leave"
	AttendanceAbsent AttendanceStatus = "absent"
)

type Attendance struct {
	ID          uint             `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
	DeletedAt   gorm.DeletedAt   `gorm:"index" json:"-"`
	ScheduleID  uint             `gorm:"index;not null" json:"schedule_id"`
	Schedule    *Schedule        `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
	StudentID   uint             `gorm:"index;not null" json:"student_id"`
	Student     *Student         `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	CheckInTime *time.Time       `json:"check_in_time"`
	Status      AttendanceStatus `gorm:"size:20;not null" json:"status"`
	OperatorID  uint             `gorm:"index" json:"operator_id"`
	Operator    *User            `gorm:"foreignKey:OperatorID" json:"operator,omitempty"`
	Remark      string           `gorm:"type:text" json:"remark"`
}

type CourseConsumption struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	PackageID  uint           `gorm:"index;not null" json:"package_id"`
	Package    *CoursePackage `gorm:"foreignKey:PackageID" json:"package,omitempty"`
	StudentID  uint           `gorm:"index;not null" json:"student_id"`
	Student    *Student       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	ScheduleID uint           `gorm:"index;not null" json:"schedule_id"`
	Schedule   *Schedule      `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
	Hours      int            `gorm:"not null" json:"hours"`
	OperatorID uint           `gorm:"index;not null" json:"operator_id"`
	Operator   *User          `gorm:"foreignKey:OperatorID" json:"operator,omitempty"`
	Remark     string         `gorm:"type:text" json:"remark"`
}

type LeaveRequest struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
	StudentID  uint           `gorm:"index;not null" json:"student_id"`
	Student    *Student       `gorm:"foreignKey:StudentID" json:"student,omitempty"`
	ScheduleID uint           `gorm:"index;not null" json:"schedule_id"`
	Schedule   *Schedule      `gorm:"foreignKey:ScheduleID" json:"schedule,omitempty"`
	Reason     string         `gorm:"type:text;not null" json:"reason"`
	Status     string         `gorm:"size:20;default:'pending'" json:"status"` // pending, approved, rejected
	ApproverID *uint          `gorm:"index" json:"approver_id"`
	Approver   *User          `gorm:"foreignKey:ApproverID" json:"approver,omitempty"`
	ApprovedAt *time.Time     `json:"approved_at"`
}

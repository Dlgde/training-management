package handlers

import (
	"net/http"
	"strconv"
	"time"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AttendanceHandler struct {
	db *gorm.DB
}

func NewAttendanceHandler(db *gorm.DB) *AttendanceHandler {
	return &AttendanceHandler{db: db}
}

type CheckInRequest struct {
	ScheduleID uint   `json:"schedule_id" binding:"required"`
	StudentID  uint   `json:"student_id" binding:"required"`
	Status     string `json:"status" binding:"required"`
	Remark     string `json:"remark"`
}

// CheckIn 学员签到
// @Summary 学员签到
// @Description 学员签到，正常签到和迟到会自动销课
// @Tags 签到管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CheckInRequest true "签到信息"
// @Success 200 {object} map[string]interface{} "签到成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 401 {object} map[string]string "未认证"
// @Failure 403 {object} map[string]string "权限不足"
// @Router /attendances/check-in [post]
func (h *AttendanceHandler) CheckIn(c *gin.Context) {
	var req CheckInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	userID := c.GetUint("user_id")
	institutionID := c.GetUint("institution_id")

	// 验证排课是否存在且属于同一机构
	var schedule models.Schedule
	if err := h.db.Where("id = ? AND institution_id = ?", req.ScheduleID, institutionID).First(&schedule).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "排课不存在"})
		return
	}

	// 验证学员是否存在且属于同一机构
	var student models.Student
	if err := h.db.Where("id = ? AND institution_id = ?", req.StudentID, institutionID).First(&student).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学员不存在"})
		return
	}

	// 检查是否已签到
	var existingAttendance models.Attendance
	if err := h.db.Where("schedule_id = ? AND student_id = ?", req.ScheduleID, req.StudentID).First(&existingAttendance).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该学员已签到"})
		return
	}

	now := time.Now()
	attendance := models.Attendance{
		ScheduleID:  req.ScheduleID,
		StudentID:   req.StudentID,
		CheckInTime: &now,
		Status:      models.AttendanceStatus(req.Status),
		OperatorID:  userID,
		Remark:      req.Remark,
	}

	// 开启事务：签到 + 销课
	err := h.db.Transaction(func(tx *gorm.DB) error {
		// 创建签到记录
		if err := tx.Create(&attendance).Error; err != nil {
			return err
		}

		// 如果是正常签到，自动销课
		if req.Status == string(models.AttendanceNormal) || req.Status == string(models.AttendanceLate) {
			// 查找学员的有效课程包
			var pkg models.CoursePackage
			if err := tx.Where("student_id = ? AND course_id = ? AND remaining_hours > 0 AND valid_until > ? AND active = ?",
				req.StudentID, schedule.CourseID, time.Now(), true).
				Order("valid_until ASC").First(&pkg).Error; err != nil {
				return err
			}

			// 扣除课时
			pkg.RemainingHours -= 1
			if err := tx.Save(&pkg).Error; err != nil {
				return err
			}

			// 创建销课记录
			consumption := models.CourseConsumption{
				PackageID:  pkg.ID,
				StudentID:  req.StudentID,
				ScheduleID: req.ScheduleID,
				Hours:      1,
				OperatorID: userID,
				Remark:     "签到自动销课",
			}
			if err := tx.Create(&consumption).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "签到失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "签到成功", "data": attendance})
}

func (h *AttendanceHandler) ListBySchedule(c *gin.Context) {
	scheduleID := c.Param("schedule_id")
	institutionID := c.GetUint("institution_id")

	var attendances []models.Attendance
	if err := h.db.Preload("Student").Preload("Operator").
		Joins("JOIN schedules ON attendances.schedule_id = schedules.id").
		Where("attendances.schedule_id = ? AND schedules.institution_id = ?", scheduleID, institutionID).
		Find(&attendances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": attendances})
}

func (h *AttendanceHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var req struct {
		Status string `json:"status"`
		Remark string `json:"remark"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	var attendance models.Attendance
	if err := h.db.Joins("JOIN schedules ON attendances.schedule_id = schedules.id").
		Where("attendances.id = ? AND schedules.institution_id = ?", id, institutionID).
		First(&attendance).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "签到记录不存在"})
		return
	}

	attendance.Status = models.AttendanceStatus(req.Status)
	attendance.Remark = req.Remark

	if err := h.db.Save(&attendance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "data": attendance})
}

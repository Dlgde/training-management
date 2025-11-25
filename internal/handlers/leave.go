package handlers

import (
	"net/http"
	"strconv"
	"time"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LeaveHandler struct {
	db *gorm.DB
}

func NewLeaveHandler(db *gorm.DB) *LeaveHandler {
	return &LeaveHandler{db: db}
}

func (h *LeaveHandler) List(c *gin.Context) {
	institutionID := c.GetUint("institution_id")

	var leaves []models.LeaveRequest
	if err := h.db.Preload("Student").Preload("Schedule").Preload("Approver").
		Joins("JOIN students ON leave_requests.student_id = students.id").
		Where("students.institution_id = ?", institutionID).
		Order("created_at DESC").Find(&leaves).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": leaves})
}

func (h *LeaveHandler) Approve(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetUint("user_id")
	institutionID := c.GetUint("institution_id")

	var leave models.LeaveRequest
	if err := h.db.Joins("JOIN students ON leave_requests.student_id = students.id").
		Where("leave_requests.id = ? AND students.institution_id = ?", id, institutionID).
		First(&leave).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "请假申请不存在"})
		return
	}

	if leave.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该请假申请已处理"})
		return
	}

	now := time.Now()
	leave.Status = "approved"
	leave.ApproverID = &userID
	leave.ApprovedAt = &now

	if err := h.db.Save(&leave).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "审批失败"})
		return
	}

	// 自动创建请假签到记录
	attendance := models.Attendance{
		ScheduleID: leave.ScheduleID,
		StudentID:  leave.StudentID,
		Status:     models.AttendanceLeave,
		OperatorID: userID,
		Remark:     "请假：" + leave.Reason,
	}
	h.db.Create(&attendance)

	c.JSON(http.StatusOK, gin.H{"message": "审批通过", "data": leave})
}

func (h *LeaveHandler) Reject(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	userID := c.GetUint("user_id")
	institutionID := c.GetUint("institution_id")

	var leave models.LeaveRequest
	if err := h.db.Joins("JOIN students ON leave_requests.student_id = students.id").
		Where("leave_requests.id = ? AND students.institution_id = ?", id, institutionID).
		First(&leave).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "请假申请不存在"})
		return
	}

	if leave.Status != "pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该请假申请已处理"})
		return
	}

	now := time.Now()
	leave.Status = "rejected"
	leave.ApproverID = &userID
	leave.ApprovedAt = &now

	if err := h.db.Save(&leave).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "审批失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已拒绝", "data": leave})
}

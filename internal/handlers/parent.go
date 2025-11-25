package handlers

import (
	"net/http"
	"strconv"
	"time"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ParentHandler struct {
	db *gorm.DB
}

func NewParentHandler(db *gorm.DB) *ParentHandler {
	return &ParentHandler{db: db}
}

// GetMyStudents 获取我的孩子列表
// @Summary 获取我的孩子列表
// @Description 家长查看自己的孩子列表
// @Tags 家长端
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "查询成功"
// @Failure 401 {object} map[string]string "未认证"
// @Router /parent/students [get]
func (h *ParentHandler) GetMyStudents(c *gin.Context) {
	parentID := c.GetUint("user_id")

	var students []models.Student
	if err := h.db.Where("parent_id = ?", parentID).Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": students})
}

func (h *ParentHandler) GetStudentSchedules(c *gin.Context) {
	studentID, _ := strconv.Atoi(c.Param("id"))
	parentID := c.GetUint("user_id")

	// 验证学员属于当前家长
	var student models.Student
	if err := h.db.Where("id = ? AND parent_id = ?", studentID, parentID).First(&student).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}

	// 获取学员的课程包
	var packages []models.CoursePackage
	if err := h.db.Where("student_id = ? AND active = ?", studentID, true).Find(&packages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	courseIDs := make([]uint, 0)
	for _, pkg := range packages {
		courseIDs = append(courseIDs, pkg.CourseID)
	}

	// 获取相关课程的排课
	var schedules []models.Schedule
	if err := h.db.Where("course_id IN ? AND start_time > ?", courseIDs, time.Now()).
		Preload("Course").Preload("Teacher").
		Order("start_time ASC").Find(&schedules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": schedules})
}

func (h *ParentHandler) GetStudentAttendances(c *gin.Context) {
	studentID, _ := strconv.Atoi(c.Param("id"))
	parentID := c.GetUint("user_id")

	// 验证学员属于当前家长
	var student models.Student
	if err := h.db.Where("id = ? AND parent_id = ?", studentID, parentID).First(&student).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}

	var attendances []models.Attendance
	if err := h.db.Where("student_id = ?", studentID).
		Preload("Schedule").Preload("Schedule.Course").
		Order("created_at DESC").Find(&attendances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": attendances})
}

func (h *ParentHandler) GetStudentPackages(c *gin.Context) {
	studentID, _ := strconv.Atoi(c.Param("id"))
	parentID := c.GetUint("user_id")

	// 验证学员属于当前家长
	var student models.Student
	if err := h.db.Where("id = ? AND parent_id = ?", studentID, parentID).First(&student).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问"})
		return
	}

	var packages []models.CoursePackage
	if err := h.db.Where("student_id = ?", studentID).
		Preload("Course").Find(&packages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": packages})
}

func (h *ParentHandler) CreateLeaveRequest(c *gin.Context) {
	parentID := c.GetUint("user_id")

	var req struct {
		StudentID  uint   `json:"student_id" binding:"required"`
		ScheduleID uint   `json:"schedule_id" binding:"required"`
		Reason     string `json:"reason" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	// 验证学员属于当前家长
	var student models.Student
	if err := h.db.Where("id = ? AND parent_id = ?", req.StudentID, parentID).First(&student).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权操作"})
		return
	}

	leaveRequest := models.LeaveRequest{
		StudentID:  req.StudentID,
		ScheduleID: req.ScheduleID,
		Reason:     req.Reason,
		Status:     "pending",
	}

	if err := h.db.Create(&leaveRequest).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "请假申请已提交", "data": leaveRequest})
}

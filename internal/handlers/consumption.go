package handlers

import (
	"net/http"
	"strconv"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ConsumptionHandler struct {
	db *gorm.DB
}

func NewConsumptionHandler(db *gorm.DB) *ConsumptionHandler {
	return &ConsumptionHandler{db: db}
}

func (h *ConsumptionHandler) List(c *gin.Context) {
	institutionID := c.GetUint("institution_id")
	var consumptions []models.CourseConsumption

	query := h.db.Preload("Student").Preload("Schedule").Preload("Package").Preload("Operator").
		Joins("JOIN students ON course_consumptions.student_id = students.id").
		Where("students.institution_id = ?", institutionID)

	if err := query.Find(&consumptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": consumptions})
}

func (h *ConsumptionHandler) ListByStudent(c *gin.Context) {
	studentID, _ := strconv.Atoi(c.Param("student_id"))
	institutionID := c.GetUint("institution_id")

	// 验证学员属于当前机构
	var student models.Student
	if err := h.db.Where("id = ? AND institution_id = ?", studentID, institutionID).First(&student).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学员不存在"})
		return
	}

	var consumptions []models.CourseConsumption
	if err := h.db.Where("student_id = ?", studentID).
		Preload("Schedule").Preload("Package").Preload("Operator").
		Order("created_at DESC").Find(&consumptions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": consumptions})
}

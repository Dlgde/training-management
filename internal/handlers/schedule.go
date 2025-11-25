package handlers

import (
	"net/http"
	"strconv"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ScheduleHandler struct {
	db *gorm.DB
}

func NewScheduleHandler(db *gorm.DB) *ScheduleHandler {
	return &ScheduleHandler{db: db}
}

func (h *ScheduleHandler) Create(c *gin.Context) {
	var schedule models.Schedule
	if err := c.ShouldBindJSON(&schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	institutionID := c.GetUint("institution_id")
	schedule.InstitutionID = institutionID

	if err := h.db.Create(&schedule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "data": schedule})
}

func (h *ScheduleHandler) List(c *gin.Context) {
	institutionID := c.GetUint("institution_id")
	var schedules []models.Schedule
	if err := h.db.Where("institution_id = ?", institutionID).
		Preload("Course").Preload("Teacher").Find(&schedules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": schedules})
}

func (h *ScheduleHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var schedule models.Schedule
	if err := h.db.Where("id = ? AND institution_id = ?", id, institutionID).
		Preload("Course").Preload("Teacher").First(&schedule).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "排课不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": schedule})
}

func (h *ScheduleHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var schedule models.Schedule
	if err := h.db.Where("id = ? AND institution_id = ?", id, institutionID).First(&schedule).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "排课不存在"})
		return
	}

	if err := c.ShouldBindJSON(&schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if err := h.db.Save(&schedule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "data": schedule})
}

package handlers

import (
	"net/http"
	"strconv"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CourseHandler struct {
	db *gorm.DB
}

func NewCourseHandler(db *gorm.DB) *CourseHandler {
	return &CourseHandler{db: db}
}

// Create 创建课程
// @Summary 创建课程
// @Description 创建新的课程
// @Tags 课程管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param course body models.Course true "课程信息"
// @Success 200 {object} map[string]interface{} "创建成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 401 {object} map[string]string "未认证"
// @Failure 403 {object} map[string]string "权限不足"
// @Router /courses [post]
func (h *CourseHandler) Create(c *gin.Context) {
	var course models.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	institutionID := c.GetUint("institution_id")
	course.InstitutionID = institutionID

	if err := h.db.Create(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "data": course})
}

// List 课程列表
// @Summary 获取课程列表
// @Description 获取当前机构的所有课程
// @Tags 课程管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "查询成功"
// @Failure 401 {object} map[string]string "未认证"
// @Router /courses [get]
func (h *CourseHandler) List(c *gin.Context) {
	institutionID := c.GetUint("institution_id")
	var courses []models.Course
	if err := h.db.Where("institution_id = ?", institutionID).Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": courses})
}

func (h *CourseHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var course models.Course
	if err := h.db.Where("id = ? AND institution_id = ?", id, institutionID).First(&course).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": course})
}

func (h *CourseHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var course models.Course
	if err := h.db.Where("id = ? AND institution_id = ?", id, institutionID).First(&course).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
		return
	}

	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if err := h.db.Save(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "data": course})
}

package handlers

import (
	"net/http"
	"strconv"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StudentHandler struct {
	db *gorm.DB
}

func NewStudentHandler(db *gorm.DB) *StudentHandler {
	return &StudentHandler{db: db}
}

// Create 创建学员
// @Summary 创建学员
// @Description 创建新的学员
// @Tags 学员管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param student body models.Student true "学员信息"
// @Success 200 {object} map[string]interface{} "创建成功"
// @Failure 400 {object} map[string]string "请求参数错误"
// @Failure 401 {object} map[string]string "未认证"
// @Failure 403 {object} map[string]string "权限不足"
// @Router /students [post]
func (h *StudentHandler) Create(c *gin.Context) {
	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	institutionID := c.GetUint("institution_id")
	student.InstitutionID = institutionID

	if err := h.db.Create(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "data": student})
}

// List 学员列表
// @Summary 获取学员列表
// @Description 获取当前机构的所有学员
// @Tags 学员管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "查询成功"
// @Failure 401 {object} map[string]string "未认证"
// @Router /students [get]
func (h *StudentHandler) List(c *gin.Context) {
	institutionID := c.GetUint("institution_id")
	var students []models.Student
	if err := h.db.Where("institution_id = ?", institutionID).Preload("Parent").Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": students})
}

func (h *StudentHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var student models.Student
	if err := h.db.Where("id = ? AND institution_id = ?", id, institutionID).Preload("Parent").First(&student).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学员不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": student})
}

func (h *StudentHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	institutionID := c.GetUint("institution_id")

	var student models.Student
	if err := h.db.Where("id = ? AND institution_id = ?", id, institutionID).First(&student).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学员不存在"})
		return
	}

	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if err := h.db.Save(&student).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "data": student})
}

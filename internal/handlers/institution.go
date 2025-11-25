package handlers

import (
	"net/http"
	"strconv"
	"training-management/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InstitutionHandler struct {
	db *gorm.DB
}

func NewInstitutionHandler(db *gorm.DB) *InstitutionHandler {
	return &InstitutionHandler{db: db}
}

func (h *InstitutionHandler) Create(c *gin.Context) {
	var institution models.Institution
	if err := c.ShouldBindJSON(&institution); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if err := h.db.Create(&institution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "data": institution})
}

func (h *InstitutionHandler) List(c *gin.Context) {
	var institutions []models.Institution
	if err := h.db.Find(&institutions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": institutions})
}

func (h *InstitutionHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var institution models.Institution
	if err := h.db.First(&institution, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "机构不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": institution})
}

func (h *InstitutionHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var institution models.Institution
	if err := h.db.First(&institution, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "机构不存在"})
		return
	}

	if err := c.ShouldBindJSON(&institution); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if err := h.db.Save(&institution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "data": institution})
}

func (h *InstitutionHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.db.Delete(&models.Institution{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

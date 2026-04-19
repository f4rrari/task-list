package controllers

import (
	"backend/config"
	"backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 创建任务
func CreateTask(c *gin.Context) {
	var task models.Task

	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误"})
		return
	}

	if task.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "任务标题不能为空"})
		return
	}

	userIDValue, _ := c.Get("userID")
	userID := userIDValue.(uint)

	task.UserID = userID

	if err := config.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建任务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "创建任务成功",
		"task":    task,
	})
}

// 获取当前用户任务列表
func GetTasks(c *gin.Context) {
	userIDValue, _ := c.Get("userID")
	userID := userIDValue.(uint)

	var tasks []models.Task

	if err := config.DB.Where("user_id = ?", userID).Order("id desc").Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取任务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "获取任务成功",
		"tasks":   tasks,
	})
}

// 更新任务
func UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var task models.Task

	// 查找任务
	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	// 验证是不是自己的任务
	userIDValue, _ := c.Get("userID")
	userID := userIDValue.(uint)

	if task.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限操作"})
		return
	}

	// 接收更新数据
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 更新字段
	task.Title = input.Title
	task.Description = input.Description
	task.Completed = input.Completed
	task.Priority = input.Priority

	config.DB.Save(&task)

	c.JSON(http.StatusOK, gin.H{
		"message": "更新成功",
		"task":    task,
	})
}

// 删除任务
func DeleteTask(c *gin.Context) {
	id := c.Param("id")

	var task models.Task

	if err := config.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	// 验证是不是自己的任务
	userIDValue, _ := c.Get("userID")
	userID := userIDValue.(uint)

	if task.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限操作"})
		return
	}

	config.DB.Delete(&task)

	c.JSON(http.StatusOK, gin.H{
		"message": "删除成功",
	})
}

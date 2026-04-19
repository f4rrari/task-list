package main

import (
	"time"

	"backend/config"
	"backend/controllers"
	"backend/middleware"
	"backend/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	config.InitDB()

	// 自动迁移（建表）
	err := config.DB.AutoMigrate(&models.User{}, &models.Task{})
	if err != nil {
		panic("数据表迁移失败")
	}

	// 创建 Gin 实例
	r := gin.Default()

	// ✅ 跨域配置（前端必须用这个）
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// 测试接口
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Task List API running",
		})
	})

	// 用户接口
	r.POST("/api/register", controllers.Register)
	r.POST("/api/login", controllers.Login)

	// JWT 鉴权分组
	authGroup := r.Group("/api")
	authGroup.Use(middleware.JWTAuthMiddleware())
	{
		// 用户信息
		authGroup.GET("/userinfo", controllers.UserInfo)

		// 任务接口
		authGroup.POST("/tasks", controllers.CreateTask)
		authGroup.GET("/tasks", controllers.GetTasks)
		authGroup.PUT("/tasks/:id", controllers.UpdateTask)
		authGroup.DELETE("/tasks/:id", controllers.DeleteTask)
	}

	// 启动服务
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}

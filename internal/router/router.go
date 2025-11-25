package router

import (
	"training-management/internal/handlers"
	"training-management/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "training-management/docs" // swagger docs
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// 公开接口
		auth := v1.Group("/auth")
		{
			authHandler := handlers.NewAuthHandler(db)
			auth.POST("/login", authHandler.Login)
		}

		// 需要认证的接口
		authorized := v1.Group("")
		authorized.Use(middleware.AuthMiddleware())
		{
			// 机构管理（超级管理员）
			institutions := authorized.Group("/institutions")
			institutions.Use(middleware.RoleMiddleware("super_admin"))
			{
				institutionHandler := handlers.NewInstitutionHandler(db)
				institutions.POST("", institutionHandler.Create)
				institutions.GET("", institutionHandler.List)
				institutions.GET("/:id", institutionHandler.Get)
				institutions.PUT("/:id", institutionHandler.Update)
				institutions.DELETE("/:id", institutionHandler.Delete)
			}

			// 学员管理
			students := authorized.Group("/students")
			students.Use(middleware.RoleMiddleware("admin", "teacher"))
			{
				studentHandler := handlers.NewStudentHandler(db)
				students.POST("", studentHandler.Create)
				students.GET("", studentHandler.List)
				students.GET("/:id", studentHandler.Get)
				students.PUT("/:id", studentHandler.Update)
			}

			// 课程管理
			courses := authorized.Group("/courses")
			{
				courseHandler := handlers.NewCourseHandler(db)
				courses.GET("", courseHandler.List)
				courses.GET("/:id", courseHandler.Get)

				// 管理员和教师可以创建修改
				courses.POST("", middleware.RoleMiddleware("admin", "teacher"), courseHandler.Create)
				courses.PUT("/:id", middleware.RoleMiddleware("admin", "teacher"), courseHandler.Update)
			}

			// 排课管理
			schedules := authorized.Group("/schedules")
			{
				scheduleHandler := handlers.NewScheduleHandler(db)
				schedules.GET("", scheduleHandler.List)
				schedules.GET("/:id", scheduleHandler.Get)
				schedules.POST("", middleware.RoleMiddleware("admin", "teacher"), scheduleHandler.Create)
				schedules.PUT("/:id", middleware.RoleMiddleware("admin", "teacher"), scheduleHandler.Update)
			}

			// 签到管理
			attendances := authorized.Group("/attendances")
			attendances.Use(middleware.RoleMiddleware("admin", "teacher"))
			{
				attendanceHandler := handlers.NewAttendanceHandler(db)
				attendances.POST("/check-in", attendanceHandler.CheckIn)
				attendances.GET("/schedule/:schedule_id", attendanceHandler.ListBySchedule)
				attendances.PUT("/:id", attendanceHandler.Update)
			}

			// 销课记录
			consumptions := authorized.Group("/consumptions")
			{
				consumptionHandler := handlers.NewConsumptionHandler(db)
				consumptions.GET("", consumptionHandler.List)
				consumptions.GET("/student/:student_id", consumptionHandler.ListByStudent)
			}

			// 家长端接口
			parent := authorized.Group("/parent")
			parent.Use(middleware.RoleMiddleware("parent"))
			{
				parentHandler := handlers.NewParentHandler(db)
				parent.GET("/students", parentHandler.GetMyStudents)
				parent.GET("/students/:id/schedules", parentHandler.GetStudentSchedules)
				parent.GET("/students/:id/attendances", parentHandler.GetStudentAttendances)
				parent.GET("/students/:id/packages", parentHandler.GetStudentPackages)
				parent.POST("/leave-requests", parentHandler.CreateLeaveRequest)
			}

			// 请假审批
			leaves := authorized.Group("/leave-requests")
			{
				leaveHandler := handlers.NewLeaveHandler(db)
				leaves.GET("", leaveHandler.List)
				leaves.PUT("/:id/approve", middleware.RoleMiddleware("admin", "teacher"), leaveHandler.Approve)
				leaves.PUT("/:id/reject", middleware.RoleMiddleware("admin", "teacher"), leaveHandler.Reject)
			}
		}
	}

	return r
}

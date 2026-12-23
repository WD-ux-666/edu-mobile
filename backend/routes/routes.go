// routes/routes.go
// 路由注册 —— Node.js 对应：app.use('/api/auth', authRouter)
package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WD-ux-666/edu-mobile/backend/handlers"
	"github.com/WD-ux-666/edu-mobile/backend/middleware"
)

// Setup 注册所有路由
func Setup(r *gin.Engine) {
	// 健康检查（方便你在浏览器里试 http://localhost:3000/api/health）
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": "服务运行中"})
	})

	api := r.Group("/api")
	{
		api.POST("/auth/login", handlers.Login)

		auth := api.Group("")
		auth.Use(middleware.Auth())
		{
			auth.GET("/schedule", handlers.GetSchedule)
			auth.GET("/score/list", handlers.GetScores)
			auth.GET("/user/profile", handlers.GetProfile)
			auth.GET("/announcement/list", handlers.GetAnnouncements)
			auth.GET("/announcement/detail", handlers.GetAnnouncementsDetail)
		}
	}
}

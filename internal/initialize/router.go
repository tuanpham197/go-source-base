package initialize

import (
	"fmt"

	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/global"
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/routers"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {

	var r *gin.Engine

	fmt.Println("CONFIG :: ", global.Config.Server.Mode)
	if global.Config.Server.Mode == "dev" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
		r = gin.Default()
	} else {
		gin.SetMode(gin.ReleaseMode)
		r = gin.New()
		r.Use(gin.Recovery())
	}

	// middleware
	// r.Use() // logging
	// r.Use() // cross
	// r.Use() // limiter global

	userRouter := routers.RouterGroupApp.User

	MainGroup := r.Group("/api/v1")
	{
		MainGroup.GET("checkstatus", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"message": "ok 2",
			})
		}) // tracking monitor
	}
	{
		userRouter.NewUserRouter(MainGroup)
		userRouter.NewPostRouter(MainGroup)
	}

	return r
}

package user

import (
	"git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/controller/auth"

	"github.com/gin-gonic/gin"
	// "git.z-cloud.com.vn/z-cloud/z-erp-internal-be/internal/wire"
)

type UserRouter struct{}

func (p *UserRouter) NewUserRouter(Router *gin.RouterGroup) {

	// userController, _ := wire.InitializeUserWire()
	// Public api router for Users
	UserRouterPublic := Router.Group("/users")
	{
		UserRouterPublic.GET("/:id")
		UserRouterPublic.POST("/register", auth.CLogin.Register)
		UserRouterPublic.POST("/login", auth.CLogin.Login)
		UserRouterPublic.POST("/change-password", auth.CLogin.UpdatePassword)
		UserRouterPublic.POST("/verify-account", auth.CLogin.VerifyOTP)
	}

	// Private api router for Users
	UserRouterPrivate := Router.Group("/users")
	// UserRouterPrivate.Use(Limter())
	// UserRouterPrivate.Use(Auth())
	// UserRouterPrivate.Use(Permission())
	{
		UserRouterPrivate.GET("/get-info")
	}
}

package user

import "github.com/gin-gonic/gin"

type PostRouter struct{}

func (p *PostRouter) NewPostRouter(Router *gin.RouterGroup) {

	// Public api router for posts
	PostRouterPublic := Router.Group("/posts")
	{
		PostRouterPublic.GET("/")
		PostRouterPublic.GET("/search")
	}

	// Private api router for posts
	PostRouterPrivate := Router.Group("/posts")
	{
		PostRouterPrivate.POST("/:id/favorite")
		PostRouterPrivate.POST("")
		PostRouterPrivate.POST("/:id/comments")
	}
}

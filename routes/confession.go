package routes

import (
	"mistir/controllers"
	middlewares "mistir/middlewares"

	"github.com/gin-gonic/gin"
)

func ConfessionRoutes(r *gin.Engine) {

	// PUBLIC ROUTES
	r.POST("/signup", controllers.Signup)
	r.POST("/login", controllers.Login)

	r.GET("/confessions", controllers.GetConfessions)
	r.GET("/confessions/trending", controllers.GetTrendingConfessions)
	r.GET("/confessions/:id/comments", controllers.GetComments)
	r.GET("/communities", controllers.GetCommunities)
	r.GET("/communities/:id/confessions", controllers.GetCommunityConfessions)

	// PROTECTED ROUTES
	auth := r.Group("/")
	auth.Use(middlewares.AuthMiddleware())
	auth.Use(middlewares.RateLimiter())
	auth.Use(middlewares.CheckBan())

	auth.POST("/confessions", controllers.PostConfession)
	auth.POST("/confessions/:id/vote", controllers.VoteConfession)

	auth.POST("/confessions/:id/comments", controllers.PostComment)
	auth.POST("/comments/:id/vote", controllers.VoteComment)

	auth.POST("/reports", controllers.ReportItem)
	auth.POST("/confessions/:id/pin", controllers.PinConfession)
}

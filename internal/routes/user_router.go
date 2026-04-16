package routes

import (
	handler "rezafauzan/koda-b6-backend2/internal/handlers"

	"github.com/gin-gonic/gin"
)

func UserRouter(r *gin.Engine) {
	userRouter := r.Group("/users")
	{
		userRouter.POST("", handler.RegisterUserHandler)
	}
	// userRouter.GET("/users", handler.GetAllUsers)
	// userRouter.GET("/users/:id", handler.GetUserById)
	// userRouter.OPTIONS("/login", handler.Login)
	// userRouter.POST("/login", handler.Login)
	// userRouter.DELETE("/users/:id", handler.DeleteUserById)
	// userRouter.PATCH("/users/:id", handler.UpdateUserById)
}

package handler

import (
	"net/http"
	model "rezafauzan/koda-b6-backend2/internal/models"
	service "rezafauzan/koda-b6-backend2/internal/services"

	"github.com/gin-gonic/gin"
)

func RegisterUserHandler(ctx *gin.Context) {
var payload model.UserModel
	err := ctx.ShouldBindJSON(&payload)
	if err != nil{
		ctx.JSON(http.StatusBadRequest, model.Response{
			Success: false,
			Messages: "Failed to create users",
			ResponseBody: model.UserModel{},
		})
	}else{
		service.RegisterValidation(payload)
	}
}
package main

import (
	"fmt"
	"os"
	"rezafauzan/koda-b6-backend2/internal/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	router := gin.Default()
	routes.UserRouter(router)
	router.Run(fmt.Sprintf("localhost:%s", os.Getenv("PORT")))
}
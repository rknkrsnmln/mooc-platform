package main

import (
	"github.com/gin-gonic/gin"
	"github.com/rknkrsnmln/mooc-platform/handler"
	"github.com/rknkrsnmln/mooc-platform/user"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	dsn := "host=mooc_db user=admin password=moocpassword123 dbname=mooc_marketplace port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database")
	}

	userRepo := user.NewRepository(db)
	userService := user.NewService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	router := gin.Default()
	api := router.Group("/api/v1")
	{
		api.POST("/users", userHandler.RegisterUser)
	}

	router.Run(":8080")
}

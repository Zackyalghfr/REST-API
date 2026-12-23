package main

import (
	"log"

	"example.com/belajar-go/config"
	"example.com/belajar-go/controllers"
	"example.com/belajar-go/middleware"
	"example.com/belajar-go/models"
	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	err := config.DB.AutoMigrate(&models.User{}, &models.Event{}, &models.Registration{})
	if err != nil {
		log.Fatalf("failed to migrate: %v", err)
	}

	server := gin.Default()

	api := server.Group("/api")
	{
		// auth
		api.POST("/auth/register", controllers.RegisterUser)
		api.POST("/auth/login", controllers.LoginUser)

		// events untuk publik
		api.GET("/events", controllers.GetEvents)
		api.GET("/events/:id", controllers.GetEventsById)

		// registrations
		protected.POST("/events/:id/register", controllers.RegisterEvent)
		protected.DELETE("/events/:id/register", controllers.CancelEventRegistration)

		// wajib login dan menggunakan token
		protected := api.Group("")
		protected.Use(middleware.AuthRequired)
		{
			protected.POST("/events", controllers.CreateEvents)
			protected.PUT("/events/:id", controllers.UpdateEvent)
			protected.DELETE("/events/:id", controllers.DeleteEvent)
		}
	}

	server.Run(":8080")
}

package main

import (
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "project/database"   // 👈 Changed from chirp-api to project
    "project/handlers"   // 👈 Changed from chirp-api to project
)

func main() {
    // Connect to database
    database.Connect()

    // Create router (like Laravel routes)
    router := gin.Default()

    // CORS middleware
    router.Use(cors.New(cors.Config{
        AllowOrigins: []string{"http://localhost:3000"},
        AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
        AllowHeaders: []string{"Content-Type"},
    }))

    // Routes
    router.GET("/chirps", handlers.GetChirps)
    router.POST("/chirps", handlers.CreateChirp)
    router.DELETE("/chirps/:id", handlers.DeleteChirp)

    // Start server
    router.Run(":8000")
}

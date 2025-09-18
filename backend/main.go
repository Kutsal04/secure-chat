package main

import (
    "log"
    "os"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found")
    }

    // Initialize database
    InitDatabase()

    // Initialize Gin router
    router := gin.Default()

    // CORS middleware
    config := cors.DefaultConfig()
    origins := os.Getenv("CORS_ORIGINS")
    if origins == "" {
        origins = "http://localhost:3000"
    }
    config.AllowOrigins = []string{origins}
    config.AllowCredentials = true
    config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
    router.Use(cors.New(config))

    // Health check route
    router.GET("/api/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "ok", "message": "Server is running"})
    })

    // Auth routes
    auth := router.Group("/api/auth")
    {
        auth.POST("/register", RegisterHandler)
        auth.POST("/login", LoginHandler)
    }

    // Protected routes
    api := router.Group("/api")
    api.Use(AuthMiddleware())
    {
        api.GET("/me", GetMeHandler)
        api.GET("/conversations", GetConversationsHandler)
        api.POST("/conversations", CreateConversationHandler)
        api.GET("/conversations/:id/messages", GetMessagesHandler)
        api.POST("/messages", SendMessageHandler)
    }

    // WebSocket route
    router.GET("/ws", WebSocketHandler)

    // Start WebSocket hub
    go hub.Run()

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("Server starting on port %s", port)
    router.Run(":" + port)
}

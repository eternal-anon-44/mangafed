package main

import (
	"log"
	"net/http"
	"os"

	"mangafed/internal/db"
	"mangafed/internal/handlers"
	"mangafed/internal/ipfs"
	"mangafed/internal/repository"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// 1. Initialize Infrastructure
	db.InitDB()
	defer db.Pool.Close()

	ipfs.InitIPFS()

	// 2. Initialize Repositories
	mangaRepo := repository.NewMangaRepository(db.Pool)
	chapterRepo := repository.NewChapterRepository(db.Pool)

	// 3. Initialize Handlers
	mangaHandler := handlers.MangaHandler{Repo: mangaRepo}
	chapterHandler := handlers.ChapterHandler{Repo: chapterRepo}

	// 4. Setup Gin Router
	router := gin.Default()

	// --- ADD THIS CORS MIDDLEWARE BLOCK ---
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// Handle browser preflight requests
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})
	// --------------------------------------

	// Set a higher memory limit for multipart forms (manga zips can be large)
	router.MaxMultipartMemory = 50 << 20 // 50 MB

	// 5. API Routes
	api := router.Group("/api/v1")
	{
		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "federation node active"})
		})

		// Manga Routes
		api.GET("/manga", mangaHandler.ListRecent)
		api.GET("/manga/:id", mangaHandler.GetByID)
		api.POST("/manga", mangaHandler.CreateManga)

		// Chapter Routes
		api.GET("/manga/:id/chapters", chapterHandler.ListByManga)
		api.POST("/manga/:id/chapters", chapterHandler.UploadChapter) // The upload endpoint
	}

	// Federation Routes (ActivityPub stubs)
	// Initialize Federation Handler
	fedHandler := handlers.FederationHandler{
		Domain: "localhost:8081", // Change to real domain in production
	}

	// Discovery Route
	ap := router.Group("/.well-known")
	{
		ap.GET("/webfinger", fedHandler.WebFinger)
	}

	// Actor Routes
	users := router.Group("/users")
	{
		users.GET("/:username", fedHandler.GetActor)
		users.POST("/:username/inbox", fedHandler.Inbox) // The server can now receive messages
	}
	{
		ap.GET("/webfinger", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": "Webfinger stub"})
		})
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // Using 8081 so we don't conflict with IPFS Gateway
	}
	log.Printf("Starting MangaFed node on port %s", port)
	router.Run(":" + port)
}

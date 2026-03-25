package handlers

import (
	"net/http"
	"strconv"

	"mangafed/internal/models"
	"mangafed/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MangaHandler struct {
	Repo repository.MangaRepository
}

func (h *MangaHandler) ListRecent(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", "20")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	mangas, err := h.Repo.ListRecent(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch manga"})
		return
	}

	c.JSON(http.StatusOK, mangas)
}

func (h *MangaHandler) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID format"})
		return
	}

	manga, err := h.Repo.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Manga not found"})
		return
	}

	c.JSON(http.StatusOK, manga)
}

func (h *MangaHandler) CreateManga(c *gin.Context) {
	// Define the JSON payload we expect from the frontend
	var input struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description"`
		Author      string `json:"author"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input: title is required"})
		return
	}

	// Map it to our database model
	manga := &models.Manga{
		Title:       input.Title,
		Description: input.Description,
		Author:      input.Author,
		// UploaderID and CoverIPFSHash would go here in a fully fleshed out version
	}

	// Save to PostgreSQL
	if err := h.Repo.Create(c.Request.Context(), manga); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save manga to database"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Manga series created successfully",
		"manga":   manga,
	})
}

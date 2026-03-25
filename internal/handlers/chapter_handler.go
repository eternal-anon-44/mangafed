package handlers

import (
	"net/http"
	"os"
	"strconv"

	"mangafed/internal/federation"
	"mangafed/internal/ipfs"
	"mangafed/internal/models"
	"mangafed/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ChapterHandler struct {
	Repo repository.ChapterRepository
}

func (h *ChapterHandler) UploadChapter(c *gin.Context) {
	mangaIDParam := c.Param("id")
	mangaID, err := uuid.Parse(mangaIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Manga ID"})
		return
	}

	// 1. Grab the uploaded file from the request
	file, err := c.FormFile("archive")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No archive file provided. Must be a .zip or .cbz"})
		return
	}

	// 2. Save it temporarily to disk
	tempArchive := "./temp_" + file.Filename
	if err := c.SaveUploadedFile(file, tempArchive); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file temporarily"})
		return
	}
	defer os.Remove(tempArchive) // Always clean up

	// 3. Push to IPFS (The function we wrote in Phase 2)
	cid, err := ipfs.UploadMangaChapter(tempArchive)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "IPFS upload failed: " + err.Error()})
		return
	}

	// 4. Save the CID and chapter metadata to PostgreSQL
	chapNum, _ := strconv.ParseFloat(c.PostForm("chapter_number"), 64)
	chapter := &models.Chapter{
		MangaID:           mangaID,
		ChapterNumber:     chapNum,
		Title:             c.PostForm("title"),
		IPFSDirectoryHash: cid,
		// UploaderID would be pulled from the JWT token here in a real app
	}

	if err := h.Repo.Create(c.Request.Context(), chapter); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save chapter to database"})
		return
	}

	// 5. Broadcast to the Federation (Running in a background goroutine so we don't block the user's HTTP response)
	go federation.BroadcastNewChapter("localhost:8081", "local_scanlator", chapter)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Chapter uploaded and pinned successfully",
		"chapter": chapter,
	})
}

func (h *ChapterHandler) ListByManga(c *gin.Context) {
	mangaID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Manga ID"})
		return
	}

	chapters, err := h.Repo.GetByMangaID(c.Request.Context(), mangaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch chapters"})
		return
	}

	c.JSON(http.StatusOK, chapters)
}

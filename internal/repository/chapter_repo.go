package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"mangafed/internal/models"
)

type ChapterRepository interface {
	Create(ctx context.Context, c *models.Chapter) error
	GetByMangaID(ctx context.Context, mangaID uuid.UUID) ([]*models.Chapter, error)
}

type chapterRepo struct {
	db *pgxpool.Pool
}

func NewChapterRepository(db *pgxpool.Pool) ChapterRepository {
	return &chapterRepo{db: db}
}

func (r *chapterRepo) Create(ctx context.Context, c *models.Chapter) error {
	query := `
		INSERT INTO chapters (manga_id, chapter_number, title, ipfs_directory_hash, uploader_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query, c.MangaID, c.ChapterNumber, c.Title, c.IPFSDirectoryHash, c.UploaderID).
		Scan(&c.ID, &c.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert chapter: %w", err)
	}
	return nil
}

func (r *chapterRepo) GetByMangaID(ctx context.Context, mangaID uuid.UUID) ([]*models.Chapter, error) {
	query := `
		SELECT id, manga_id, chapter_number, title, ipfs_directory_hash, uploader_id, created_at
		FROM chapters
		WHERE manga_id = $1
		ORDER BY chapter_number DESC
	`
	rows, err := r.db.Query(ctx, query, mangaID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch chapters for manga: %w", err)
	}
	defer rows.Close()

	var chapters []*models.Chapter
	for rows.Next() {
		c := &models.Chapter{}
		if err := rows.Scan(&c.ID, &c.MangaID, &c.ChapterNumber, &c.Title, &c.IPFSDirectoryHash, &c.UploaderID, &c.CreatedAt); err != nil {
			return nil, err
		}
		chapters = append(chapters, c)
	}
	return chapters, nil
}

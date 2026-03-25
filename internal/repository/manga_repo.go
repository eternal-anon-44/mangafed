package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"mangafed/internal/models"
)

type MangaRepository interface {
	Create(ctx context.Context, m *models.Manga) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Manga, error)
	ListRecent(ctx context.Context, limit int, offset int) ([]*models.Manga, error)
}

type mangaRepo struct {
	db *pgxpool.Pool
}

func NewMangaRepository(db *pgxpool.Pool) MangaRepository {
	return &mangaRepo{db: db}
}

func (r *mangaRepo) Create(ctx context.Context, m *models.Manga) error {
	query := `
		INSERT INTO mangas (title, description, author, cover_ipfs_hash, uploader_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query, m.Title, m.Description, m.Author, m.CoverIPFSHash, m.UploaderID).
		Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert manga: %w", err)
	}
	return nil
}

func (r *mangaRepo) GetByID(ctx context.Context, id uuid.UUID) (*models.Manga, error) {
	query := `
		SELECT id, title, description, author, cover_ipfs_hash, uploader_id, created_at
		FROM mangas WHERE id = $1
	`
	m := &models.Manga{}
	err := r.db.QueryRow(ctx, query, id).
		Scan(&m.ID, &m.Title, &m.Description, &m.Author, &m.CoverIPFSHash, &m.UploaderID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manga by ID: %w", err)
	}
	return m, nil
}

func (r *mangaRepo) ListRecent(ctx context.Context, limit int, offset int) ([]*models.Manga, error) {
	query := `
		SELECT id, title, description, author, cover_ipfs_hash, uploader_id, created_at
		FROM mangas
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list recent manga: %w", err)
	}
	defer rows.Close()

	var mangas []*models.Manga
	for rows.Next() {
		m := &models.Manga{}
		if err := rows.Scan(&m.ID, &m.Title, &m.Description, &m.Author, &m.CoverIPFSHash, &m.UploaderID, &m.CreatedAt); err != nil {
			return nil, err
		}
		mangas = append(mangas, m)
	}
	return mangas, nil
}

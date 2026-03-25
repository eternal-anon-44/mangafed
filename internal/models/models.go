package models

import (
	"time"
	"github.com/google/uuid"
)

type Instance struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Domain    string    `json:"domain" db:"domain"`
	Software  string    `json:"software" db:"software"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type User struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	Username   string     `json:"username" db:"username"`
	InstanceID *uuid.UUID `json:"instance_id,omitempty" db:"instance_id"`
	PublicKey  string     `json:"public_key" db:"public_key"`
	PrivateKey string     `json:"-" db:"private_key"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
}

type Manga struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	Title         string     `json:"title" db:"title"`
	Description   string     `json:"description" db:"description"`
	Author        string     `json:"author" db:"author"`
	CoverIPFSHash string     `json:"cover_ipfs_hash" db:"cover_ipfs_hash"`
	UploaderID    *uuid.UUID `json:"uploader_id,omitempty" db:"uploader_id"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
}

type Chapter struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	MangaID           uuid.UUID  `json:"manga_id" db:"manga_id"`
	ChapterNumber     float64    `json:"chapter_number" db:"chapter_number"`
	Title             string     `json:"title" db:"title"`
	IPFSDirectoryHash string     `json:"ipfs_directory_hash" db:"ipfs_directory_hash"`
	UploaderID        *uuid.UUID `json:"uploader_id,omitempty" db:"uploader_id"`
	CreatedAt         time.Time  `json:"created_at" db:"created_at"`
}

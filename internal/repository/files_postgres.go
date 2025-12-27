package repository

import (
	"file-storage-service/internal/model"

	"github.com/jmoiron/sqlx"
)

const (
	createFile  = "INSERT INTO files (user_id, filename, url, size, content_type, created_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING url"
	getAllFiles = "SELECT id, user_id, filename, url, size, content_type, created_at FROM files"
	getFileById = "SELECT id, user_id, filename, url, size, content_type, created_at FROM files WHERE id = $1"
	deleteFile  = "DELETE FROM files WHERE id = $1"
)

type FilesPostgresRepository struct {
	db *sqlx.DB
}

func NewFilesPostgresRepository(db *sqlx.DB) *FilesPostgresRepository {
	return &FilesPostgresRepository{db: db}
}

func (r *FilesPostgresRepository) Create(file model.File) (string, error) {
	var url string

	row := r.db.QueryRow(createFile, file.UserId, file.Filename, file.Url, file.Size, file.ContentType, file.CreatedAt)
	err := row.Scan(&url)

	if err != nil {
		return url, err
	}

	return url, nil
}

func (r *FilesPostgresRepository) GetAll() ([]model.File, error) {
	var files []model.File

	if err := r.db.Select(&files, getAllFiles); err != nil {
		return nil, err
	}

	return files, nil
}

func (r *FilesPostgresRepository) GetById(id int) (model.File, error) {
	var file model.File

	if err := r.db.Get(&file, getFileById, id); err != nil {
		return file, err
	}

	return file, nil
}

func (r *FilesPostgresRepository) Delete(id int) error {
	_, err := r.db.Exec(deleteFile, id)
	return err
}

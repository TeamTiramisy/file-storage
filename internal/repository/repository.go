package repository

import (
	"file-storage-service/internal/model"

	"github.com/jmoiron/sqlx"
)

type AuthRepository interface {
	CreateUser(user model.User) (model.User, error)
	GetUser(username, password string) (model.User, error)
}

type FilesRepository interface {
	Create(file model.File) (string, error)
	GetAll() ([]model.File, error)
	GetById(id int) (model.File, error)
	Delete(id int) error
}

type Repository struct {
	AuthRepository
	FilesRepository
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		AuthRepository:  NewAuthPostgresRepository(db),
		FilesRepository: NewFilesPostgresRepository(db),
	}
}

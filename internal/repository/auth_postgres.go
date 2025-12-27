package repository

import (
	"file-storage-service/internal/model"

	"github.com/jmoiron/sqlx"
)

const (
	createUser = "INSERT INTO users (username, password, firstname, lastname, role) VALUES ($1, $2, $3, $4, $5) RETURNING id, username, firstname, lastname, role"
	getUser    = "SELECT  id, username, password, firstname, lastname, role FROM users WHERE username = $1 AND password = $2"
)

type AuthPostgresRepository struct {
	db *sqlx.DB
}

func NewAuthPostgresRepository(db *sqlx.DB) *AuthPostgresRepository {
	return &AuthPostgresRepository{db: db}
}

func (r *AuthPostgresRepository) CreateUser(user model.User) (model.User, error) {
	var userCreated model.User

	row := r.db.QueryRow(createUser, user.Username, user.Password, user.Firstname, user.Lastname, user.Role)
	err := row.Scan(
		&userCreated.Id,
		&userCreated.Username,
		&userCreated.Firstname,
		&userCreated.Lastname,
		&userCreated.Role,
	)

	if err != nil {
		return userCreated, err
	}

	return userCreated, nil
}

func (r *AuthPostgresRepository) GetUser(username, password string) (model.User, error) {
	var user model.User

	err := r.db.Get(&user, getUser, username, password)

	return user, err
}

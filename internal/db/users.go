package db

import (
	"database/sql"
	"errors"

	"citizen_archive/internal/models"
)

type Users struct {
	db *sql.DB
}

func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

func (r *Users) ByID(id int64) (*models.User, error) {
	row := r.db.QueryRow(`
SELECT id, provider, provider_user_id, email, display_name, created_at
FROM users WHERE id = ?`, id)
	var u models.User
	err := row.Scan(&u.ID, &u.Provider, &u.ProviderUID, &u.Email, &u.DisplayName, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

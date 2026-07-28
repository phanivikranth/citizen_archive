package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"citizen_archive/internal/models"
)

type Photos struct {
	db *sql.DB
}

func NewPhotos(db *sql.DB) *Photos {
	return &Photos{db: db}
}

func (r *Photos) ListRecent(limit int) ([]models.Photo, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query(`
SELECT id, uploader_id, title, location, taken_on, description, r2_key, created_at
FROM photos
ORDER BY created_at DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPhotos(rows)
}

func (r *Photos) ByID(id int64) (*models.Photo, error) {
	row := r.db.QueryRow(`
SELECT id, uploader_id, title, location, taken_on, description, r2_key, created_at
FROM photos WHERE id = ?`, id)
	var p models.Photo
	err := row.Scan(&p.ID, &p.UploaderID, &p.Title, &p.Location, &p.TakenOn, &p.Description, &p.R2Key, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

type PhotoInsert struct {
	UploaderID  int64
	Title       string
	Location    string
	TakenOn     string
	Description string
	R2Key       string
}

func (r *Photos) Insert(in PhotoInsert) (*models.Photo, error) {
	now := time.Now().Unix()
	res, err := r.db.Exec(`
INSERT INTO photos (uploader_id, title, location, taken_on, description, r2_key, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?)`,
		in.UploaderID, in.Title, in.Location, in.TakenOn, in.Description, in.R2Key, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.Photo{
		ID:          id,
		UploaderID:  in.UploaderID,
		Title:       in.Title,
		Location:    in.Location,
		TakenOn:     in.TakenOn,
		Description: in.Description,
		R2Key:       in.R2Key,
		CreatedAt:   now,
		IsNew:       true,
	}, nil
}

func (r *Photos) Search(query string, limit, offset int) ([]models.SearchHit, int, error) {
	q := strings.TrimSpace(query)
	pattern := "%" + q + "%"
	where := ""
	args := []any{}
	if q != "" {
		where = `WHERE title LIKE ? OR location LIKE ? OR taken_on LIKE ?`
		args = append(args, pattern, pattern, pattern)
	}
	countSQL := `SELECT COUNT(*) FROM photos ` + where
	var total int
	if err := r.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	listSQL := `
SELECT id, title, location, taken_on, description, r2_key, created_at
FROM photos ` + where + `
ORDER BY created_at DESC
LIMIT ? OFFSET ?`
	listArgs := append(append([]any{}, args...), limit, offset)
	rows, err := r.db.Query(listSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	hits := []models.SearchHit{}
	for rows.Next() {
		var h models.SearchHit
		h.Kind = "photo"
		if err := rows.Scan(&h.ID, &h.Title, &h.Location, &h.TakenOn, &h.Description, &h.R2Key, &h.CreatedAt); err != nil {
			return nil, 0, err
		}
		hits = append(hits, h)
	}
	return hits, total, rows.Err()
}

func scanPhotos(rows *sql.Rows) ([]models.Photo, error) {
	out := []models.Photo{}
	for rows.Next() {
		var p models.Photo
		if err := rows.Scan(&p.ID, &p.UploaderID, &p.Title, &p.Location, &p.TakenOn, &p.Description, &p.R2Key, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func PhotoImagePath(id int64) string {
	return fmt.Sprintf("/photos/%d/image", id)
}

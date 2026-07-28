package db

import (
	"database/sql"
	"strings"
	"time"

	"citizen_archive/internal/models"
)

type Videos struct {
	db *sql.DB
}

func NewVideos(db *sql.DB) *Videos {
	return &Videos{db: db}
}

func (r *Videos) ByID(id int64) (*models.Video, error) {
	row := r.db.QueryRow(`
SELECT id, uploader_id, title, location, taken_on, description, stream_uid, stream_status, created_at
FROM videos WHERE id = ?`, id)
	var v models.Video
	err := row.Scan(&v.ID, &v.UploaderID, &v.Title, &v.Location, &v.TakenOn, &v.Description, &v.StreamUID, &v.StreamStatus, &v.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *Videos) ListReady(limit int) ([]models.Video, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query(`
SELECT id, uploader_id, title, location, taken_on, description, stream_uid, stream_status, created_at
FROM videos
WHERE stream_status = 'ready'
ORDER BY created_at DESC
LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanVideos(rows)
}

func (r *Videos) ByStreamUID(uid string) (*models.Video, error) {
	row := r.db.QueryRow(`
SELECT id, uploader_id, title, location, taken_on, description, stream_uid, stream_status, created_at
FROM videos WHERE stream_uid = ?`, uid)
	var v models.Video
	err := row.Scan(&v.ID, &v.UploaderID, &v.Title, &v.Location, &v.TakenOn, &v.Description, &v.StreamUID, &v.StreamStatus, &v.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

type VideoInsert struct {
	UploaderID  int64
	Title       string
	Location    string
	TakenOn     string
	Description string
	StreamUID   string
}

func (r *Videos) InsertPending(in VideoInsert) (*models.Video, error) {
	now := time.Now().Unix()
	res, err := r.db.Exec(`
INSERT INTO videos (uploader_id, title, location, taken_on, description, stream_uid, stream_status, created_at)
VALUES (?, ?, ?, ?, ?, ?, 'pending', ?)`,
		in.UploaderID, in.Title, in.Location, in.TakenOn, in.Description, in.StreamUID, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &models.Video{
		ID:           id,
		UploaderID:   in.UploaderID,
		Title:        in.Title,
		Location:     in.Location,
		TakenOn:      in.TakenOn,
		Description:  in.Description,
		StreamUID:    in.StreamUID,
		StreamStatus: "pending",
		CreatedAt:    now,
		IsNew:        true,
	}, nil
}

func (r *Videos) SetStreamStatus(uid, status string) error {
	_, err := r.db.Exec(`UPDATE videos SET stream_status = ? WHERE stream_uid = ?`, status, uid)
	return err
}

func (r *Videos) Search(query string, limit, offset int) ([]models.SearchHit, int, error) {
	q := strings.TrimSpace(query)
	pattern := "%" + q + "%"
	where := `WHERE stream_status = 'ready'`
	args := []any{}
	if q != "" {
		where += ` AND (title LIKE ? OR location LIKE ? OR taken_on LIKE ?)`
		args = append(args, pattern, pattern, pattern)
	}
	countSQL := `SELECT COUNT(*) FROM videos ` + where
	var total int
	if err := r.db.QueryRow(countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	listSQL := `
SELECT id, title, location, taken_on, description, stream_uid, created_at
FROM videos ` + where + `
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
		h.Kind = "video"
		if err := rows.Scan(&h.ID, &h.Title, &h.Location, &h.TakenOn, &h.Description, &h.StreamUID, &h.CreatedAt); err != nil {
			return nil, 0, err
		}
		hits = append(hits, h)
	}
	return hits, total, rows.Err()
}

func scanVideos(rows *sql.Rows) ([]models.Video, error) {
	out := []models.Video{}
	for rows.Next() {
		var v models.Video
		if err := rows.Scan(&v.ID, &v.UploaderID, &v.Title, &v.Location, &v.TakenOn, &v.Description, &v.StreamUID, &v.StreamStatus, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

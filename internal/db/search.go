package db

import (
	"database/sql"
	"strings"

	"citizen_archive/internal/models"
)

type Search struct {
	db *sql.DB
}

func NewSearch(db *sql.DB) *Search {
	return &Search{db: db}
}

func (r *Search) Combined(query string, limit, offset int) ([]models.SearchHit, int, error) {
	q := strings.TrimSpace(query)
	pattern := "%" + q + "%"
	filter := ""
	args := []any{}
	if q != "" {
		filter = `WHERE title LIKE ? OR location LIKE ? OR taken_on LIKE ?`
		args = append(args, pattern, pattern, pattern)
	}

	photoWhere := filter
	videoWhere := `WHERE stream_status = 'ready'`
	videoArgs := []any{}
	if q != "" {
		videoWhere += ` AND (title LIKE ? OR location LIKE ? OR taken_on LIKE ?)`
		videoArgs = append(videoArgs, pattern, pattern, pattern)
	}

	countSQL := `
SELECT COUNT(*) FROM (
  SELECT id FROM photos ` + photoWhere + `
  UNION ALL
  SELECT id FROM videos ` + videoWhere + `
)`
	countArgs := append(append([]any{}, args...), videoArgs...)
	var total int
	if err := r.db.QueryRow(countSQL, countArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	unionSQL := `
SELECT kind, id, title, location, taken_on, description, r2_key, stream_uid, created_at FROM (
  SELECT 'photo' AS kind, id, title, location, taken_on, description, r2_key, '' AS stream_uid, created_at
  FROM photos ` + photoWhere + `
  UNION ALL
  SELECT 'video' AS kind, id, title, location, taken_on, description, '' AS r2_key, stream_uid, created_at
  FROM videos ` + videoWhere + `
)
ORDER BY created_at DESC
LIMIT ? OFFSET ?`
	listArgs := append(append(append([]any{}, args...), videoArgs...), limit, offset)
	rows, err := r.db.Query(unionSQL, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	hits := []models.SearchHit{}
	for rows.Next() {
		var h models.SearchHit
		if err := rows.Scan(&h.Kind, &h.ID, &h.Title, &h.Location, &h.TakenOn, &h.Description, &h.R2Key, &h.StreamUID, &h.CreatedAt); err != nil {
			return nil, 0, err
		}
		hits = append(hits, h)
	}
	return hits, total, rows.Err()
}

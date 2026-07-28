package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"citizen_archive/internal/models"
)

func (a *App) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	pageSize := parsePageSize(r.URL.Query().Get("size"))
	page := parsePage(r.URL.Query().Get("page"))
	offset := (page - 1) * pageSize

	hits, total, err := a.search.Combined(q, pageSize, offset)
	if err != nil {
		http.Error(w, "search failed", http.StatusInternalServerError)
		return
	}
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}
	pageData := a.basePageData(r)
	pageData.SearchQuery = q
	pageData.SearchPage = &models.SearchPage{
		Query:      q,
		Hits:       enrichSearchHits(a, hits),
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
	if r.Header.Get("HX-Request") == "true" {
		a.renderFragment(w, "search-results.html", pageData)
		return
	}
	a.render(w, "layout.html", pageData)
}

func parsePageSize(raw string) int {
	n, _ := strconv.Atoi(raw)
	switch n {
	case 50, 100, 150, 200:
		return n
	default:
		return 50
	}
}

func parsePage(raw string) int {
	n, _ := strconv.Atoi(raw)
	if n < 1 {
		return 1
	}
	return n
}

func enrichSearchHits(a *App, hits []models.SearchHit) []models.SearchHit {
	for i := range hits {
		switch hits[i].Kind {
		case "photo":
			hits[i].ImageURL = "/photos/" + strconv.FormatInt(hits[i].ID, 10) + "/image"
		case "video":
			hits[i].ImageURL = a.stream.ThumbnailPosterURL(hits[i].StreamUID)
		}
	}
	return hits
}

func (a *App) SearchSyntax(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"syntax": "Search matches title, location, and date fields using substring matching.",
	})
}

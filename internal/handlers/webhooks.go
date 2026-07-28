package handlers

import (
	"io"
	"net/http"

	"citizen_archive/internal/stream"
)

func (a *App) StreamWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	sig := r.Header.Get("Webhook-Signature")
	if sig == "" {
		sig = r.Header.Get("Cf-Webhook-Signature")
	}
	if !a.stream.VerifyWebhookSignature(sig, body) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}
	payload, err := a.stream.ParseWebhook(body)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	status := stream.MapWebhookStatus(payload.Status.State)
	if status != "ready" && status != "error" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if payload.UID == "" {
		http.Error(w, "missing uid", http.StatusBadRequest)
		return
	}
	if err := a.videos.SetStreamStatus(payload.UID, status); err != nil {
		http.Error(w, "update failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

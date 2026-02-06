package server

import (
	"encoding/json"
	"net/http"
	"strconv"

	"com.tomerab1.mclawdog/internal/app"
	"github.com/go-chi/chi/v5"
)

func getSessionLogs(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "sessionId")

		search := r.URL.Query().Get("search")
		limitStr := r.URL.Query().Get("limit")

		limit := 0
		if limitStr != "" {
			if parsed, err := strconv.Atoi(limitStr); err == nil {
				limit = parsed
			}
		}

		logs, err := a.SessionService.GetLogs(sessionID, search, limit)
		if err != nil {
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to get logs")
			return
		}

		a.WriteSuccess(w, http.StatusOK, logs)
	}
}

func streamSessionLogs(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID := chi.URLParam(r, "sessionId")

		rc := http.NewResponseController(w)

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		// Write an SSE comment to establish the chunked stream
		// (prevents Go from sending Content-Length: 0)
		if _, err := w.Write([]byte(": connected\n\n")); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			a.Logger.Error("flush not supported", "err", err)
			return
		}

		broker := a.SessionService.Broker()
		ch := broker.Subscribe(sessionID)
		defer broker.Unsubscribe(sessionID, ch)

		for {
			select {
			case <-r.Context().Done():
				return
			case entry := <-ch:
				data, err := json.Marshal(entry)
				if err != nil {
					continue
				}
				_, writeErr := w.Write([]byte("data: " + string(data) + "\n\n"))
				if writeErr != nil {
					return
				}
				if err := rc.Flush(); err != nil {
					return
				}
			}
		}
	}
}

package server

import (
	"net/http"

	"com.tomerab1.mclawdog/internal/app"
)

func handleHealtz(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.WriteSuccess(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

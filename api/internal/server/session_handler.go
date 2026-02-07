package server

import (
	"errors"
	"net/http"

	"com.tomerab1.mclawdog/internal/app"
	"com.tomerab1.mclawdog/internal/contracts"
	"com.tomerab1.mclawdog/internal/server/middlewares"
	"github.com/dgraph-io/badger/v4"
	"github.com/go-chi/chi/v5"
)

func getSessions(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessions, err := a.SessionService.List()
		if err != nil {
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to list sessions")
			return
		}

		a.WriteSuccess(w, http.StatusOK, sessions)
	}
}

func getSession(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "sessionId")

		session, err := a.SessionService.GetByID(id)
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				a.WriteError(w, http.StatusNotFound, app.ErrNotFound, "session not found")
				return
			}
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to get session")
			return
		}

		a.WriteSuccess(w, http.StatusOK, session)
	}
}

func addSession(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dto, ok := middlewares.GetPayload[contracts.CreateSessionReq](r)
		if !ok {
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to retrieve validated payload")
			return
		}

		session, err := a.SessionService.Create(dto.Command, dto.Dir, dto.Matcher, dto.Interactive)
		if err != nil {
			a.Logger.Error("failed to create session", "err", err, "command", dto.Command, "interactive", dto.Interactive)
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to create session")
			return
		}

		a.WriteSuccess(w, http.StatusCreated, session)
	}
}

func killSession(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "sessionId")

		session, err := a.SessionService.Kill(id)
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				a.WriteError(w, http.StatusNotFound, app.ErrNotFound, "session not found")
				return
			}
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to kill session")
			return
		}

		a.WriteSuccess(w, http.StatusOK, session)
	}
}

func delSession(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "sessionId")

		err := a.SessionService.Delete(id)
		if err != nil {
			if errors.Is(err, badger.ErrKeyNotFound) {
				a.WriteError(w, http.StatusNotFound, app.ErrNotFound, "session not found")
				return
			}
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to delete session")
			return
		}

		a.WriteSuccess(w, http.StatusOK, nil)
	}
}

func sendSessionInput(a *app.App) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "sessionId")

		dto, ok := middlewares.GetPayload[contracts.SendInputReq](r)
		if !ok {
			a.WriteError(w, http.StatusInternalServerError, app.ErrInternal, "failed to retrieve validated payload")
			return
		}

		if err := a.SessionService.WriteStdin(id, dto.Data); err != nil {
			a.WriteError(w, http.StatusUnprocessableEntity, app.ErrBadRequest, "stdin unavailable: "+err.Error())
			return
		}

		a.WriteSuccess(w, http.StatusOK, nil)
	}
}

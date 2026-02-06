package middlewares

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"com.tomerab1.mclawdog/internal/app"
	"github.com/go-playground/validator/v10"
)

type contextKey string

const payloadKey contextKey = "validatedPayload"

var pValidator = validator.New()

func PayloadValidator[T any](a *app.App) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var payload T

			bytes, err := io.ReadAll(r.Body)
			defer r.Body.Close()

			if err != nil {
				a.Logger.Error("failed to validate request body", "err", err, "middleware", "PayloadValidator")
				a.WriteError(w, http.StatusBadRequest, app.ErrBodyRead, "failed to read the request body")
				return
			}

			if err := json.Unmarshal(bytes, &payload); err != nil {
				a.Logger.Error("failed to validate request body", "err", err, "middleware", "PayloadValidator")
				a.WriteError(w, http.StatusBadRequest, app.ErrBodyParse, "failed to parse the request body")
				return
			}

			if err := pValidator.Struct(payload); err != nil {
				if validationErrors, ok := err.(validator.ValidationErrors); ok {
					fields := make(map[string]string)
					for _, e := range validationErrors {
						fields[e.Field()] = e.Tag()
					}

					a.Logger.Error("failed to validate request body", "fields", fields, "middleware", "PayloadValidator")
					a.WriteValidationError(w, fields)
					return
				}
				a.WriteError(w, http.StatusBadRequest, app.ErrValidation, err.Error())
				return
			}

			ctx := context.WithValue(r.Context(), payloadKey, payload)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetPayload[T any](r *http.Request) (T, bool) {
	payload, ok := r.Context().Value(payloadKey).(T)
	return payload, ok
}

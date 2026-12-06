package main

import (
	"net/http"
	"strings"

	"github.com/andres085/real-time-event-processing-system/internal/apikey/data"
	"github.com/andres085/real-time-event-processing-system/internal/apikey/validator"
)

func (app *application) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKeyHeader := r.Header.Get("X-API-Key")

		if apiKeyHeader == "" {
			app.invalidCredentialsResponse(w, r)
			return
		}

		headerParts := strings.SplitN(apiKeyHeader, "_", 3)
		if len(headerParts) != 3 || headerParts[0] != "pk" {
			app.invalidCredentialsResponse(w, r)
			return
		}

		env := headerParts[1]

		token := headerParts[2]

		v := validator.New()

		if data.ValidateTokenEnvironment(v, env); !v.Valid() {
			app.invalidAuthenticationTokenResponse(w, r)
			return
		}

		if data.ValidateTokenPlaintext(v, token); !v.Valid() {
			app.invalidAuthenticationTokenResponse(w, r)
			return
		}

		hashedKey := data.HashKey([]byte(app.config.pepper), []byte(apiKeyHeader))

		exists, err := app.apiKeyModels.APIKeys.GetByHash(hashedKey)
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
		if !exists {
			app.invalidAuthenticationTokenResponse(w, r)
			return
		}

		next.ServeHTTP(w, r)
	})
}

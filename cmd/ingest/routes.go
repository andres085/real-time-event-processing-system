package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/ingest/healthcheck", app.healthcheckHandler)
	router.Handler(http.MethodPost, "/v1/ingest", app.authenticate(http.HandlerFunc(app.ingestHandler)))

	return router
}

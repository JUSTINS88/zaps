package main

import (
	"fmt"
	"net/http"
)

func (app *Application) errLogger(r *http.Request, err error) {
	var (
		uri    = r.URL.RequestURI()
		method = r.Method
	)
	app.logger.Error(err.Error(), "method", method, "uri", uri)
}

func (app *Application) errResponse(w http.ResponseWriter, r *http.Request, status int, messages any) {
	err := app.WriteJSON(w, status, envelope{"error": messages}, nil)
	if err != nil {
		app.errLogger(r, err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

func (app *Application) serverErrorResponse(w http.ResponseWriter, r *http.Request, err error) {
	app.errLogger(r, err)
	app.errResponse(w, r, http.StatusInternalServerError, "Internal Server Error")
}

func (app *Application) notFoundResponse(w http.ResponseWriter, r *http.Request, messages string) {
	app.errResponse(w, r, http.StatusNotFound, messages)
}

func (app *Application) conflictResponse(w http.ResponseWriter, r *http.Request, messages string) {
	app.errResponse(w, r, http.StatusConflict, messages)
}

func (app *Application) methodNotAllowedResponse(w http.ResponseWriter, r *http.Request) {
	msg := fmt.Sprintf("The %s method is not supported for this resource.", r.Method)
	app.errResponse(w, r, http.StatusMethodNotAllowed, msg)
}

func (app *Application) rateLimitExceededResponse(w http.ResponseWriter, r *http.Request) {
	app.errResponse(w, r, http.StatusTooManyRequests, "Rate limit exceeded.")
}

func (app *Application) badRequestResponse(w http.ResponseWriter, r *http.Request, messages string) {
	app.errResponse(w, r, http.StatusBadRequest, messages)
}

func (app *Application) unauthorizedResponse(w http.ResponseWriter, r *http.Request) {
	app.errResponse(w, r, http.StatusUnauthorized, "Invalid authentication credentials.")
}

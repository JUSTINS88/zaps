package main

import (
	"net/http"

	"github.com/JUSTINS88/zaps/internal/server/middleware"
)

func (app *Application) SetUserAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		app.unauthorizedResponse(w, r)
		return
	}

	apiKey, err := app.authService.CreateAPIKey(r.Context(), userID)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.WriteJSON(w, http.StatusCreated, envelope{"api_key": apiKey}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

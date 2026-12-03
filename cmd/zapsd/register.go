package main

import (
	"encoding/json"
	"net/http"
)

type RegisterParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (app *Application) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var data RegisterParams

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		app.badRequestResponse(w, r, "invalid json")
		return
	}

	if err := app.authService.CreateUser(r.Context(), data.Email, data.Password); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

package main

import (
	"encoding/json"
	"net/http"
)

type loginParams struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (app *Application) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var loginData loginParams
	if err := json.NewDecoder(r.Body).Decode(&loginData); err != nil {
		app.badRequestResponse(w, r, err.Error())
		return
	}

	loginResponse, err := app.authService.Login(r.Context(), loginData.Email, loginData.Password, app.config.jwtSecretKey)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "Login-Session",
		Value:    loginResponse.RefreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	})

	if err := app.WriteJSON(w, http.StatusOK, envelope{"access_token": loginResponse.AccessToken}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

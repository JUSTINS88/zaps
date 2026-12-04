package main

import (
	"net/http"
)

func (app *Application) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := r.Cookie("Login-Session")
	if err != nil {
		app.unauthorizedResponse(w, r)
		return
	}

	accessToken, err := app.authService.CheckUserRefreshToken(r.Context(), refreshToken.Value, app.config.jwtSecretKey)
	if err != nil {
		app.unauthorizedResponse(w, r)
		return
	}

	app.WriteJSON(w, http.StatusOK, envelope{
		"access_token": accessToken,
	}, nil)
}

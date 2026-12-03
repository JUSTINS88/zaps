package main

import (
	"net/http"

	"github.com/JUSTINS88/zaps/internal/server/middleware"
	"github.com/google/uuid"
)

func (app *Application) GetUserLinksHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := middleware.GetUserID(r.Context())
	if err != nil {
		app.unauthorizedResponse(w, r)
		return
	}

	click := r.URL.Query().Get("clicks")

	var history envelope

	// DEFAULT BY CREATED AT
	history, err = app.analyticsService.GetUserLinksHistoryByCreatedAt(r.Context(), uuid.NullUUID{UUID: userID, Valid: true})
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if click != "" {
		history, err = app.analyticsService.GetUserLinksHistoryByTotalClicks(r.Context(), uuid.NullUUID{UUID: userID, Valid: true})
		if err != nil {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	if err := app.WriteJSON(w, http.StatusOK, history, nil); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}
}

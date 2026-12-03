package main

import (
	"errors"
	"net/http"

	"github.com/JUSTINS88/zaps/internal/link"
	"github.com/JUSTINS88/zaps/internal/server/middleware"
	"github.com/google/uuid"
)

func (app *Application) GetLinksStats(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	var uid uuid.NullUUID
	userID, err := middleware.GetUserID(r.Context())
	if err == nil {
		uid = uuid.NullUUID{UUID: userID, Valid: true}
	}

	clicks, err := app.links.LinksStats(r.Context(), slug, uid)
	if err != nil {
		if errors.Is(err, link.ErrSlugNotFound) {
			app.notFoundResponse(w, r, "Slug not found")
			return
		}
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.WriteJSON(w, http.StatusOK, envelope{
		"original_link": clicks.OriginalLink,
		"slug":          clicks.Slug,
		"clicks":        int(clicks.Clicks),
		"created_at":    clicks.CreatedAt,
	}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

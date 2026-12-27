package main

import (
	"errors"
	"net/http"

	"github.com/JUSTINS88/zaps/internal/link"
)

func (app *Application) ContinueTo(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	originalLink, err := app.links.GetOriginalLink(r.Context(), slug)
	if err != nil {
		if errors.Is(err, link.ErrLinkNotFound) {
			app.notFoundResponse(w, r, err.Error())
			return
		} else {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	go app.links.TrackClicks(slug)

	http.Redirect(w, r, originalLink, http.StatusFound)
}

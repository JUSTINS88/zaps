package main

import (
	"net/http"
)

func (app *Application) GetLinksCount(w http.ResponseWriter, r *http.Request) {
	counts, err := app.links.LinksCount(r.Context())
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if err := app.WriteJSON(w, http.StatusOK, envelope{"total_links": counts}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

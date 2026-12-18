package main

import "net/http"

func (app *Application) IncrementClick(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")

	app.links.TrackClicks(slug)
}

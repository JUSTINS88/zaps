package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/JUSTINS88/zaps/internal/link"
	"github.com/JUSTINS88/zaps/internal/server/middleware"
	"github.com/google/uuid"
)

type CreateLinkParams struct {
	OriginalLink   string     `json:"original_link"`
	Slug           string     `json:"slug"`
	ExpirationTime *time.Time `json:"expiration_time"`
}

func (app *Application) CreateNewLink(w http.ResponseWriter, r *http.Request) {
	var createLink CreateLinkParams
	if err := json.NewDecoder(r.Body).Decode(&createLink); err != nil {
		app.badRequestResponse(w, r, err.Error())
		return
	}

	var uid uuid.NullUUID
	if id, err := middleware.GetUserID(r.Context()); err == nil {
		uid = uuid.NullUUID{UUID: id, Valid: true}
	}

	var expTime sql.NullTime
	if createLink.ExpirationTime != nil {
		expTime = sql.NullTime{Time: *createLink.ExpirationTime, Valid: true}
	}

	createLinkRes, err := app.links.Create(r.Context(), createLink.OriginalLink, createLink.Slug, r.Host, uid, expTime)
	if err != nil {
		if errors.Is(err, link.ErrInvalidInput) {
			app.badRequestResponse(w, r, err.Error())
			return
		} else if errors.Is(err, link.ErrSlugConflict) {
			app.conflictResponse(w, r, err.Error())
			return
		} else if errors.Is(err, link.ErrSlugNotFound) {
			app.notFoundResponse(w, r, err.Error())
			return
		} else {
			app.serverErrorResponse(w, r, err)
			return
		}
	}

	// Shorten Link Success
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	shortURL := fmt.Sprintf("%s://%s/%s", scheme, r.Host, createLinkRes)

	headers := make(http.Header)
	headers.Set("Location", shortURL)

	if err := app.WriteJSON(w, http.StatusCreated, envelope{
		"short_url": shortURL,
	}, headers); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"

	"github.com/JUSTINS88/zaps/internal/web"
)

type envelope map[string]any

var previewTmpl = template.Must(template.ParseFS(web.Assets, "preview.html"))

func RespondWithPreview(w http.ResponseWriter, slug, originalLink string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if err := previewTmpl.Execute(w, struct {
		Slug         string
		OriginalLink string
	}{
		Slug:         slug,
		OriginalLink: originalLink,
	}); err != nil {
		log.Printf("Error rendering preview page: %v", err)
	}
}

func (app *Application) WriteJSON(w http.ResponseWriter, code int, message envelope, headers http.Header) error {
	msg, err := json.Marshal(message)
	if err != nil {
		return err
	}

	msg = append(msg, '\n')

	for key, val := range headers {
		w.Header()[key] = val
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(msg)
	return nil
}

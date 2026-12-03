package main

import (
	sql2 "database/sql"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/JUSTINS88/zaps/internal/auth"
	"github.com/JUSTINS88/zaps/internal/link"
	"github.com/JUSTINS88/zaps/internal/store"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const version = "v1.1.0"

type config struct {
	port         string
	database     dbConfig
	jwtSecretKey string
}

type dbConfig struct {
	url         string
	maxIdleTime time.Duration
}

type Application struct {
	config      config
	logger      *slog.Logger
	links       *link.Service
	authService *auth.Service
}

func main() {
	Serve()
}

func Serve() {
	_ = godotenv.Load("./.env")

	// Database Config
	dbURL := os.Getenv("DB_URL")
	dbConn, err := sql2.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	dbConn.SetMaxOpenConns(25)
	dbConn.SetMaxIdleConns(25)
	dbConn.SetConnMaxLifetime(5 * time.Minute)
	defer dbConn.Close()

	if err := dbConn.Ping(); err != nil {
		log.Fatal("Failed Connect to Database:", err)
	}

	// Port Config
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtKey := os.Getenv("JWT_SECRET_KEY")

	// App Config
	app := &Application{
		config: config{
			port: port,
			database: dbConfig{
				url:         dbURL,
				maxIdleTime: 5 * time.Minute,
			},
			jwtSecretKey: jwtKey,
		},
		logger:      slog.New(slog.NewTextHandler(os.Stdout, nil)),
		links:       link.NewService(store.New(dbConn), link.NewLinkCache(), slog.New(slog.NewTextHandler(os.Stdout, nil))),
		authService: auth.NewService(store.New(dbConn), slog.New(slog.NewTextHandler(os.Stdout, nil))),
	}

	srv := &http.Server{
		Addr:         ":" + app.config.port,
		Handler:      app.Routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Minute,
		WriteTimeout: 10 * time.Minute,
	}

	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}
}

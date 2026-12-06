// Command ingest starts the HTTP server that receives raw events
// and writes them to the database for further processing.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	apikeydata "github.com/andres085/real-time-event-processing-system/internal/apikey/data"
	"github.com/andres085/real-time-event-processing-system/internal/ingest/data"
	_ "github.com/lib/pq"
)

const version = "1.0.0"

var errMissingPepper = errors.New("missing pepper token")
var errShortPepper = errors.New("short pepper token")
var errMissingDSN = errors.New("missing or wrong DSN")

type config struct {
	port   int
	env    string
	pepper string
	db     struct {
		dsn          string
		maxOpenConns int
		maxIdleConns int
		maxIdletime  time.Duration
	}
}

type application struct {
	config         config
	logger         *slog.Logger
	rawEventModels data.Models
	apiKeyModels   apikeydata.Models
}

func main() {
	var cfg config

	flag.IntVar(&cfg.port, "port", 4000, "Ingest server port")
	flag.StringVar(&cfg.env, "env", "development", "Environment (development | staging | production)")

	flag.StringVar(&cfg.db.dsn, "db-dsn", os.Getenv("REALTIMEPROCESSOR_DB_DSN"), "PosgreSQL DSN")
	flag.IntVar(&cfg.db.maxOpenConns, "db-max-open-conns", 25, "PostgreSQL max open connections")
	flag.IntVar(&cfg.db.maxIdleConns, "db-max-idle-conns", 25, "PostgreSQL max idle connections")
	flag.DurationVar(&cfg.db.maxIdletime, "db-max-idle-time", 15*time.Minute, "PostgreSQL max connections idle time")

	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	err := cfg.Load()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	db, err := openDB(cfg)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	defer db.Close()

	logger.Info("database connection pool stablished")

	app := &application{
		config:         cfg,
		logger:         logger,
		rawEventModels: data.NewModels(db),
		apiKeyModels:   apikeydata.NewModels(db),
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	logger.Info("starting server", "addr", srv.Addr, "env", cfg.env)

	err = srv.ListenAndServe()
	logger.Error(err.Error())
	os.Exit(1)
}

func (c *config) Load() error {
	pepper := os.Getenv("TOKEN_PEPPER")
	if len(pepper) == 0 {
		return errMissingPepper
	}
	if len(pepper) < 32 {
		return errShortPepper
	}

	c.pepper = pepper

	dsn := c.db.dsn
	if dsn == "" {
		return errMissingDSN
	}

	return nil
}

func openDB(cfg config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.db.dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.db.maxOpenConns)
	db.SetMaxIdleConns(cfg.db.maxIdleConns)
	db.SetConnMaxIdleTime(cfg.db.maxIdletime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"treevia.com/api/internal/db"
	"treevia.com/api/internal/identity"
	"treevia.com/api/internal/identity/repository"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

type config struct {
	dbHost     string
	dbPort     int
	dbUser     string
	dbPass     string
	dbName     string
	dbSSL      string
	serverPort int
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "application error: %v\n", err)
		os.Exit(1)
	}
}

// v1Routes isolates all endpoints for Version 1
func v1Routes(pool *pgxpool.Pool) http.Handler {
	mux := http.NewServeMux()

	transactor := db.NewPgxTransactor(pool)

	dbclient := db.NewClient(pool)

	companyRepo := repository.NewCompanyRepository(dbclient)
	userRepo := repository.NewUserRepository(dbclient)
	userProfileRepo := repository.NewUserProfileRepository(dbclient)
	companyMembershipRepo := repository.NewCompanyMembershipRepository(dbclient)
	companySettingsRepo := repository.NewCompanySettingsRepository(dbclient)

	registerCompanyService := identity.NewRegisterServiceCompany(
		transactor, companyRepo, userRepo, userProfileRepo,
		companyMembershipRepo, companySettingsRepo)

	identityHandler := identity.NewHandler(registerCompanyService)

	mux.HandleFunc("POST /register", identityHandler.RegisterCompany)

	return mux
}

func run() error {
	ctx := context.Background()

	// 1. Parse configuration
	cfg := parseConfig()

	// 2. Initialize Database
	dbpool, err := initDB(ctx, cfg)
	if err != nil {
		return fmt.Errorf("init db: %w", err)
	}
	defer dbpool.Close()

	// 3. Run Migrations
	if err := runMigrations(dbpool); err != nil {
		return fmt.Errorf("run migrations: %w", err)
	}

	// 4. Build HTTP Router
	mux := http.NewServeMux()
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", v1Routes(dbpool)))

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.serverPort),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  10 * time.Second,
	}

	log.Printf("Server running on :%d...", cfg.serverPort)
	return server.ListenAndServe()
}

func parseConfig() config {
	var cfg config
	flag.StringVar(&cfg.dbHost, "db-host", "localhost", "Database host")
	flag.IntVar(&cfg.dbPort, "db-port", 5433, "Database port")
	flag.StringVar(&cfg.dbUser, "db-user", "postgres", "Database user")
	flag.StringVar(&cfg.dbPass, "db-pass", "mysecretpassword", "Database password")
	flag.StringVar(&cfg.dbName, "db-name", "postgres", "Database name")
	flag.StringVar(&cfg.dbSSL, "db-ssl", "disable", "SSL mode")
	flag.IntVar(&cfg.serverPort, "port", 8080, "HTTP server port")
	flag.Parse()
	return cfg
}

func initDB(ctx context.Context, cfg config) (*pgxpool.Pool, error) {
	connStr := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.dbUser, cfg.dbPass, cfg.dbHost, cfg.dbPort, cfg.dbName, cfg.dbSSL,
	)

	dbpool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}

	if err := dbpool.Ping(ctx); err != nil {
		dbpool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return dbpool, nil
}

func runMigrations(dbpool *pgxpool.Pool) error {
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	stdlibDB := stdlib.OpenDBFromPool(dbpool)
	// Do NOT defer stdlibDB.Close() here as it closes the underlying pgxpool!

	if err := goose.Up(stdlibDB, "migrations"); err != nil {
		return err
	}

	log.Println("Migrations applied successfully!")
	return nil
}

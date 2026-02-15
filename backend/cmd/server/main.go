package main

import (
	"net/http"
	"strconv"

	"portfolio/backend/internal/common/config"
	"portfolio/backend/internal/common/database"
	"portfolio/backend/internal/common/logger"
	"portfolio/backend/internal/common/middleware"
	"portfolio/backend/internal/common/migration"
	"portfolio/backend/internal/services/portfolio"
)

func main() {
	cfg := config.Load()
	logger.Init(cfg.Server.Environment)
	logger.Info("starting server", "env", cfg.Server.Environment, "port", cfg.Server.Port)

	if err := migration.Run(&cfg.Database); err != nil {
		logger.Error("migration failed", "error", err)
		panic(err)
	}

	db, err := database.Connect(&cfg.Database)
	if err != nil {
		logger.Error("database connection failed", "error", err)
		panic(err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	portfolio.RegisterRoutes(mux, db)

	var handler http.Handler = mux
	handler = middleware.Logging(handler)
	handler = middleware.CORS(cfg.Server.FrontendURL)(handler)

	addr := ":" + strconv.Itoa(cfg.Server.Port)
	logger.Info("server listening", "address", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Error("server error", "error", err)
		panic(err)
	}
}

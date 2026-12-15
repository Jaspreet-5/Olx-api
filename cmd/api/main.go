package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Jaspreet-5/go-journey/internal/config"
	"github.com/Jaspreet-5/go-journey/internal/database"
	"github.com/Jaspreet-5/go-journey/internal/handlers"
	"github.com/Jaspreet-5/go-journey/internal/middleware"
)

func main() {

	fmt.Println("Starting server...")
	config := config.MustLoad()

	db, err := database.Connect(config.DatabaseUrl)
	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}
	defer db.Close()

	fmt.Println("Database connected.")

	// ------ Logging configuration -----
	logHandler := slog.NewJSONHandler(os.Stdout, nil)
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	// ----- Dependency Injection -----
	lh := handlers.NewListingHandler(db, logger)

	//mux is router in go
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Healthz)
	mux.HandleFunc("GET /listings", lh.List)
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete)
	mux.HandleFunc("POST /listings", lh.Upload)

	handler := middleware.RequestId(mux)

	srv := &http.Server{
		Addr:         ":" + config.Port,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
		Handler:      handler,
	}

	log.Printf("Server listening on port %v", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server Crashed! %v", err)
	}

}

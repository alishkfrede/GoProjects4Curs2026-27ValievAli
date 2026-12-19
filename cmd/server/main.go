package main

import (
	"log"
	"net/http"
	"obsidian-clone/internal/api"
	"obsidian-clone/internal/auth"
	"obsidian-clone/internal/config"
	"obsidian-clone/internal/database"
)

func main() {
	cfg := config.LoadConfig()
	
	db, err := database.NewConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()
	
	authService := auth.NewAuthService(db, cfg)
	handler := api.NewHandler(authService)
	
	http.HandleFunc("/register", handler.Register)
	// Здесь будут другие роуты: /login, /notes, /sync
	
	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
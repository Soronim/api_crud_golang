package main

import (
    "log"
    "net/http"
    "go-crud-api/database"
    "go-crud-api/handlers"
    "github.com/gorilla/mux"
)

func main() {
    
    if err := database.InitDB(); err != nil {
        log.Fatal("Error initializing database:", err)
    }
    defer database.DB.Close()

    
    r := mux.NewRouter()

    // User routes
    r.HandleFunc("/users", handlers.GetUsers(database.DB)).Methods("GET")
    r.HandleFunc("/users", handlers.CreateUser(database.DB)).Methods("POST")
    r.HandleFunc("/users/{id}", handlers.GetUser(database.DB)).Methods("GET")
    r.HandleFunc("/users/{id}", handlers.UpdateUser(database.DB)).Methods("PUT")
    r.HandleFunc("/users/{id}", handlers.DeleteUser(database.DB)).Methods("DELETE")

    // Game routes
    r.HandleFunc("/games", handlers.GetGames(database.DB)).Methods("GET")
    r.HandleFunc("/games", handlers.CreateGame(database.DB)).Methods("POST")
    r.HandleFunc("/games/{id}", handlers.GetGame(database.DB)).Methods("GET")
    r.HandleFunc("/games/{id}", handlers.UpdateGame(database.DB)).Methods("PUT")
    r.HandleFunc("/games/{id}", handlers.DeleteGame(database.DB)).Methods("DELETE")

    // Health check
    r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        w.Write([]byte(`{"status": "ok"}`))
    }).Methods("GET")

    log.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
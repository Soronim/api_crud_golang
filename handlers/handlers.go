package handlers

import (
    "database/sql"
    "encoding/json"
    "net/http"
    "strconv"
    "go-crud-api/models"
	"time"
    "github.com/gorilla/mux"
)

// User handlers
func GetUsers(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        rows, err := db.Query("SELECT user_id, first_name, last_name, middle_name, email, password FROM users")
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        defer rows.Close()

        var users []models.User
        for rows.Next() {
            var u models.User
            err := rows.Scan(&u.UserID, &u.FirstName, &u.LastName, &u.MiddleName, &u.Email, &u.Password)
            if err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            users = append(users, u)
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(users)
    }
}

func GetUser(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        params := mux.Vars(r)
        id, err := strconv.Atoi(params["id"])
        if err != nil {
            http.Error(w, "Invalid user ID", http.StatusBadRequest)
            return
        }

        var user models.User
        err = db.QueryRow(
            "SELECT user_id, first_name, last_name, middle_name, email, password FROM users WHERE user_id = ?",
            id,
        ).Scan(&user.UserID, &user.FirstName, &user.LastName, &user.MiddleName, &user.Email, &user.Password)

        if err != nil {
            if err == sql.ErrNoRows {
                http.Error(w, "User not found", http.StatusNotFound)
                return
            }
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(user)
    }
}

func CreateUser(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var user models.User
        if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        result, err := db.Exec(
            "INSERT INTO users (first_name, last_name, middle_name, email, password) VALUES (?, ?, ?, ?, ?)",
            user.FirstName, user.LastName, user.MiddleName, user.Email, user.Password,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        id, err := result.LastInsertId()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        user.UserID = int(id)
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(user)
    }
}

func UpdateUser(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        params := mux.Vars(r)
        id, err := strconv.Atoi(params["id"])
        if err != nil {
            http.Error(w, "Invalid user ID", http.StatusBadRequest)
            return
        }

        var user models.User
        if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        _, err = db.Exec(
            "UPDATE users SET first_name = ?, last_name = ?, middle_name = ?, email = ?, password = ? WHERE user_id = ?",
            user.FirstName, user.LastName, user.MiddleName, user.Email, user.Password, id,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        user.UserID = id
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(user)
    }
}

func DeleteUser(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        params := mux.Vars(r)
        id, err := strconv.Atoi(params["id"])
        if err != nil {
            http.Error(w, "Invalid user ID", http.StatusBadRequest)
            return
        }

        result, err := db.Exec("DELETE FROM users WHERE user_id = ?", id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        rowsAffected, err := result.RowsAffected()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        if rowsAffected == 0 {
            http.Error(w, "User not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

// Game handlers (similar pattern for other entities)
func GetGames(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        rows, err := db.Query("SELECT game_id, title, description, release_date FROM game_pages")
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        defer rows.Close()

        var games []models.GamePage
        for rows.Next() {
            var g models.GamePage
            var dateStr string
            err := rows.Scan(&g.GameID, &g.Title, &g.Description, &dateStr)
            if err != nil {
                http.Error(w, err.Error(), http.StatusInternalServerError)
                return
            }
            g.ReleaseDate, _ = parseDate(dateStr)
            games = append(games, g)
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(games)
    }
}

func GetGame(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        params := mux.Vars(r)
        id, err := strconv.Atoi(params["id"])
        if err != nil {
            http.Error(w, "Invalid game ID", http.StatusBadRequest)
            return
        }

        var game models.GamePage
        var dateStr string
        err = db.QueryRow(
            "SELECT game_id, title, description, release_date FROM game_pages WHERE game_id = ?",
            id,
        ).Scan(&game.GameID, &game.Title, &game.Description, &dateStr)

        if err != nil {
            if err == sql.ErrNoRows {
                http.Error(w, "Game not found", http.StatusNotFound)
                return
            }
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        game.ReleaseDate, _ = parseDate(dateStr)
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(game)
    }
}

func CreateGame(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var game models.GamePage
        if err := json.NewDecoder(r.Body).Decode(&game); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        result, err := db.Exec(
            "INSERT INTO game_pages (title, description, release_date) VALUES (?, ?, ?)",
            game.Title, game.Description, game.ReleaseDate.Format("2006-01-02"),
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        id, err := result.LastInsertId()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        game.GameID = int(id)
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(game)
    }
}

func UpdateGame(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        params := mux.Vars(r)
        id, err := strconv.Atoi(params["id"])
        if err != nil {
            http.Error(w, "Invalid game ID", http.StatusBadRequest)
            return
        }

        var game models.GamePage
        if err := json.NewDecoder(r.Body).Decode(&game); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }

        _, err = db.Exec(
            "UPDATE game_pages SET title = ?, description = ?, release_date = ? WHERE game_id = ?",
            game.Title, game.Description, game.ReleaseDate.Format("2006-01-02"), id,
        )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        game.GameID = id
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(game)
    }
}

func DeleteGame(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        params := mux.Vars(r)
        id, err := strconv.Atoi(params["id"])
        if err != nil {
            http.Error(w, "Invalid game ID", http.StatusBadRequest)
            return
        }

        result, err := db.Exec("DELETE FROM game_pages WHERE game_id = ?", id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        rowsAffected, err := result.RowsAffected()
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        if rowsAffected == 0 {
            http.Error(w, "Game not found", http.StatusNotFound)
            return
        }

        w.WriteHeader(http.StatusNoContent)
    }
}

func parseDate(dateStr string) (time.Time, error) {
    return time.Parse("2006-01-02", dateStr)
}
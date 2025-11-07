package database

import (
	"database/sql"
	"fmt"
	"go-crud-api/models"

	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() error {
    var err error
    DB, err = sql.Open("sqlite3", "./game_store.db")
    if err != nil {
        return err
    }

    if err = DB.Ping(); err != nil {
        return err
    }

    fmt.Println("Connected to SQLite database")
    return createTables()
}

func createTables() error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS users (
            user_id INTEGER PRIMARY KEY AUTOINCREMENT,
            first_name TEXT NOT NULL,
            last_name TEXT NOT NULL,
            middle_name TEXT,
            email TEXT UNIQUE NOT NULL,
            password TEXT NOT NULL
        )`,

        `CREATE TABLE IF NOT EXISTS game_pages (
            game_id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            description TEXT,
            release_date DATE NOT NULL
        )`,

        `CREATE TABLE IF NOT EXISTS companies (
            company_id INTEGER PRIMARY KEY AUTOINCREMENT,
            company_name TEXT NOT NULL,
            country TEXT NOT NULL
        )`,

        `CREATE TABLE IF NOT EXISTS roles_of_companies (
            role_company_id INTEGER PRIMARY KEY AUTOINCREMENT,
            role_name TEXT NOT NULL
        )`,

        `CREATE TABLE IF NOT EXISTS reviews (
            user_id INTEGER,
            game_id INTEGER,
            rating INTEGER NOT NULL,
            PRIMARY KEY(user_id, game_id),
            FOREIGN KEY(user_id) REFERENCES users(user_id),
            FOREIGN KEY(game_id) REFERENCES game_pages(game_id)
        )`,

        `CREATE TABLE IF NOT EXISTS game_companies (
            game_id INTEGER,
            company_id INTEGER,
            role_company_id INTEGER,
            PRIMARY KEY(game_id, company_id, role_company_id),
            FOREIGN KEY(game_id) REFERENCES game_pages(game_id),
            FOREIGN KEY(company_id) REFERENCES companies(company_id),
            FOREIGN KEY(role_company_id) REFERENCES roles_of_companies(role_company_id)
        )`,
    }

    for _, query := range queries {
        _, err := DB.Exec(query)
        if err != nil {
            return fmt.Errorf("error creating table: %v, query: %s", err, query)
        }
    }

    fmt.Println("Tables created successfully")
    return populateData()
}

func populateData() error {
    // Check if data already exists
    var count int
    err := DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
    if err != nil {
        return err
    }

    if count > 0 {
        fmt.Println("Database already populated")
        return nil
    }

    // Insert users
    users := []models.User{
        {FirstName: "Иван", LastName: "Иванов", Email: "ivan@example.com", Password: "Password123!"},
        {FirstName: "Петр", LastName: "Петров", Email: "petr@example.com", Password: "SecurePass#2023"},
        {FirstName: "Анна", LastName: "Сидорова", Email: "anna@example.com", Password: "AnnaPass$777"},
        {FirstName: "Мария", LastName: "Кузнецова", Email: "maria@example.com", Password: "MariaKuz@2024"},
        {FirstName: "Алексей", LastName: "Смирнов", Email: "alex@example.com", Password: "AlexSm!rnov99"},
    }

    for _, user := range users {
        _, err := DB.Exec(
            "INSERT INTO users (first_name, last_name, email, password) VALUES (?, ?, ?, ?)",
            user.FirstName, user.LastName, user.Email, user.Password,
        )
        if err != nil {
            return err
        }
    }

    // Insert roles
    roles := []string{"Разработчик", "Издатель"}
    for _, role := range roles {
        _, err := DB.Exec("INSERT INTO roles_of_companies (role_name) VALUES (?)", role)
        if err != nil {
            return err
        }
    }

    // Insert companies
    companies := []models.Company{
        {CompanyName: "CD Projekt Red", Country: "Польша"},
        {CompanyName: "Naughty Dog", Country: "США"},
        {CompanyName: "Ubisoft", Country: "Франция"},
        {CompanyName: "Electronic Arts", Country: "США"},
        {CompanyName: "miHoYo", Country: "Китай"},
    }

    for _, company := range companies {
        _, err := DB.Exec(
            "INSERT INTO companies (company_name, country) VALUES (?, ?)",
            company.CompanyName, company.Country,
        )
        if err != nil {
            return err
        }
    }

    // Insert games
    games := []models.GamePage{
        {Title: "The Witcher 3", Description: "Ролевая игра в открытом мире", ReleaseDate: parseDate("2015-05-19")},
        {Title: "Cyberpunk 2077", Description: "Футуристическая RPG", ReleaseDate: parseDate("2020-12-10")},
        {Title: "The Last of Us Part 2", Description: "Постапокалиптический экшен", ReleaseDate: parseDate("2020-06-19")},
        {Title: "Assassin's Creed Valhalla", Description: "Исторический экшен", ReleaseDate: parseDate("2020-11-10")},
        {Title: "Genshin Impact", Description: "Гача-игра с открытым миром", ReleaseDate: parseDate("2020-09-28")},
    }

    for _, game := range games {
        _, err := DB.Exec(
            "INSERT INTO game_pages (title, description, release_date) VALUES (?, ?, ?)",
            game.Title, game.Description, game.ReleaseDate.Format("2006-01-02"),
        )
        if err != nil {
            return err
        }
    }

    // Insert reviews
    reviews := []models.Review{
        {UserID: 1, GameID: 1, Rating: 10},
        {UserID: 1, GameID: 2, Rating: 8},
        {UserID: 2, GameID: 1, Rating: 9},
        {UserID: 2, GameID: 3, Rating: 10},
        {UserID: 3, GameID: 4, Rating: 8},
    }

    for _, review := range reviews {
        _, err := DB.Exec(
            "INSERT INTO reviews (user_id, game_id, rating) VALUES (?, ?, ?)",
            review.UserID, review.GameID, review.Rating,
        )
        if err != nil {
            return err
        }
    }

    // Insert game companies
    gameCompanies := []models.GameCompany{
        {GameID: 1, CompanyID: 1, RoleCompanyID: 1},
        {GameID: 1, CompanyID: 1, RoleCompanyID: 2},
        {GameID: 2, CompanyID: 1, RoleCompanyID: 1},
        {GameID: 3, CompanyID: 2, RoleCompanyID: 1},
        {GameID: 5, CompanyID: 5, RoleCompanyID: 1},
    }

    for _, gc := range gameCompanies {
        _, err := DB.Exec(
            "INSERT INTO game_companies (game_id, company_id, role_company_id) VALUES (?, ?, ?)",
            gc.GameID, gc.CompanyID, gc.RoleCompanyID,
        )
        if err != nil {
            return err
        }
    }

    fmt.Println("Sample data populated successfully")
    return nil
}

func parseDate(dateStr string) time.Time {
    t, _ := time.Parse("2006-01-02", dateStr)
    return t
}
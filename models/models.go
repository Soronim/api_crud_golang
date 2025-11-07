package models

import "time"

type User struct {
    UserID      int    `json:"user_id"`
    FirstName   string `json:"first_name"`
    LastName    string `json:"last_name"`
    MiddleName  string `json:"middle_name,omitempty"`
    Email       string `json:"email"`
    Password    string `json:"password"`
}

type GamePage struct {
    GameID      int       `json:"game_id"`
    Title       string    `json:"title"`
    Description string    `json:"description,omitempty"`
    ReleaseDate time.Time `json:"release_date"`
}

type Company struct {
    CompanyID   int    `json:"company_id"`
    CompanyName string `json:"company_name"`
    Country     string `json:"country"`
}

type RoleOfCompany struct {
    RoleCompanyID int    `json:"role_company_id"`
    RoleName      string `json:"role_name"`
}

type Review struct {
    UserID  int `json:"user_id"`
    GameID  int `json:"game_id"`
    Rating  int `json:"rating"`
}

type GameCompany struct {
    GameID        int `json:"game_id"`
    CompanyID     int `json:"company_id"`
    RoleCompanyID int `json:"role_company_id"`
}
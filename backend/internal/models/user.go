package models

import (
	"time"
	
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Username  string    `json:"username" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"` // Never return password in JSON
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	LastLogin *time.Time `json:"last_login,omitempty"`
	
	// Relationships
	GameSessions []GameSession `json:"-" gorm:"foreignKey:UserID"`
	Stats        []UserStats   `json:"-" gorm:"foreignKey:UserID"`
}

// GameSession tracks user's game sessions
type GameSession struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	SessionID string    `json:"session_id" gorm:"not null"`
	CreatedAt time.Time `json:"created_at"`
	ExpiredAt time.Time `json:"expired_at"`
	IsActive  bool      `json:"is_active"`
}

// UserStats tracks user statistics
type UserStats struct {
	ID              uint `json:"id" gorm:"primaryKey"`
	UserID          uint `json:"user_id" gorm:"not null;unique"`
	TotalGames      int  `json:"total_games"`
	TotalWins       int  `json:"total_wins"`
	TotalLosses     int  `json:"total_losses"`
	WinRate         float64 `json:"win_rate"`
	TotalBelote     int  `json:"total_belote"`
	TotalCoinche    int  `json:"total_coinche"`
	TotalPoints     int  `json:"total_points"`
	CurrentStreak   int  `json:"current_streak"`
	BestStreak      int  `json:"best_streak"`
	LastPlayed      *time.Time `json:"last_played,omitempty"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// HashPassword hashes the password using bcrypt
func (u *User) HashPassword(password string) error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(bytes)
	return nil
}

// CheckPassword checks if the provided password is correct
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// BeforeCreate hook to hash password before saving
func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.Password != "" {
		return u.HashPassword(u.Password)
	}
	return nil
}

// BeforeUpdate hook to hash password if it's being updated
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// Only hash if password is being changed
	if tx.Statement.Changed("Password") {
		return u.HashPassword(u.Password)
	}
	return nil
}

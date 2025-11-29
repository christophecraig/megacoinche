package database

import (
	"errors"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService provides methods for user-related database operations
type UserService struct {
	DB *gorm.DB
}

// NewUserService creates a new UserService with the provided database connection
func NewUserService(db *gorm.DB) *UserService {
	return &UserService{DB: db}
}

// CreateUser creates a new user in the database
func (s *UserService) CreateUser(user *models.User) error {
	// Check if email or username already exists
	var existingUser models.User
	err := s.DB.Where("email = ? OR username = ?", user.Email, user.Username).First(&existingUser).Error
	if err == nil {
		// User already exists
		return errors.New("email or username already exists")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Unexpected error occurred
		return err
	}

	// Create the user (password hashing will be handled by BeforeCreate hook in the model)
	return s.DB.Create(user).Error
}

// GetUserByEmail retrieves a user by their email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID retrieves a user by their ID
func (s *UserService) GetUserByID(id uint) (*models.User, error) {
	var user models.User
	err := s.DB.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(user *models.User) error {
	return s.DB.Save(user).Error
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(id uint) error {
	return s.DB.Delete(&models.User{}, id).Error
}

// HashAndSetPassword hashes the password and sets it on the user
// This method is useful for creating users directly without relying on the BeforeCreate hook
func (s *UserService) HashAndSetPassword(user *models.User, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(hashedPassword)
	return nil
}

// VerifyPassword checks if the provided password matches the user's password
func (s *UserService) VerifyPassword(user *models.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}


package database

import (
	"testing"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		panic("failed to connect to test database")
	}

	// Run auto migration for all models
	err = db.AutoMigrate(
		&models.User{},
		&models.UserStats{},
		&models.GameSession{},
		&models.Game{},
		&models.GamePlayer{},
		&models.Round{},
		&models.Trick{},
		&models.GameChat{},
		&models.GameHistory{},
		&models.GameHistoryPlayer{},
	)
	if err != nil {
		panic("failed to migrate test database")
	}
	
	return db
}

func TestUserServiceCreateUser(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	user := &models.User{
		Email:    "test1@example.com",
		Username: "testuser1",
		Password: "password123",
	}
	
	err := userService.CreateUser(user)
	assert.NoError(t, err)
	assert.NotEqual(t, "", user.Password) // Password should be hashed
	assert.NotEqual(t, "password123", user.Password) // Password should be hashed by model's BeforeCreate hook
	
	// Verify user was created in DB
	var retrievedUser models.User
	result := db.First(&retrievedUser, "email = ?", "test1@example.com")
	assert.NoError(t, result.Error)
	assert.Equal(t, "test1@example.com", retrievedUser.Email)
	assert.Equal(t, "testuser1", retrievedUser.Username)
	assert.NotEqual(t, "password123", retrievedUser.Password) // Should be hashed
}

func TestUserServiceCreateUserDuplicate(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	// Create first user
	user1 := &models.User{
		Email:    "test2@example.com",
		Username: "testuser2",
		Password: "password123",
	}
	err := userService.CreateUser(user1)
	assert.NoError(t, err)
	
	// Try to create user with same email - this should fail
	user2 := &models.User{
		Email:    "test2@example.com", // Same email as user1
		Username: "anotheruser2",
		Password: "password123",
	}
	err = userService.CreateUser(user2)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "email or username already exists")
	
	// Try to create user with same username - this should also fail
	user3 := &models.User{
		Email:    "another2@example.com",
		Username: "testuser2", // Same username as user1
		Password: "password123",
	}
	err = userService.CreateUser(user3)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "email or username already exists")
}

func TestUserServiceGetUserByEmail(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	// Create a user first
	user := &models.User{
		Email:    "test3@example.com",
		Username: "testuser3",
		Password: "password123",
	}
	err := userService.CreateUser(user)
	assert.NoError(t, err)
	
	// Get the user by email
	retrievedUser, err := userService.GetUserByEmail("test3@example.com")
	assert.NoError(t, err)
	assert.Equal(t, "test3@example.com", retrievedUser.Email)
	assert.Equal(t, "testuser3", retrievedUser.Username)
	assert.NotEqual(t, "password123", retrievedUser.Password) // Should be hashed
}

func TestUserServiceGetUserByID(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	// Create a user first
	user := &models.User{
		Email:    "test4@example.com",
		Username: "testuser4",
		Password: "password123",
	}
	err := userService.CreateUser(user)
	assert.NoError(t, err)
	
	// Verify the user has a valid ID after creation
	assert.NotZero(t, user.ID)
	
	// Get the user by ID
	retrievedUser, err := userService.GetUserByID(user.ID)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, retrievedUser.ID)
	assert.Equal(t, "test4@example.com", retrievedUser.Email)
	assert.Equal(t, "testuser4", retrievedUser.Username)
}

func TestUserServiceUpdateUser(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	// Create a user first
	user := &models.User{
		Email:    "test5@example.com",
		Username: "testuser5",
		Password: "password123",
	}
	err := userService.CreateUser(user)
	assert.NoError(t, err)
	
	// Update the user
	user.Username = "updateduser5"
	err = userService.UpdateUser(user)
	assert.NoError(t, err)
	
	// Verify the update
	var updatedUser models.User
	result := db.First(&updatedUser, user.ID)
	assert.NoError(t, result.Error)
	assert.Equal(t, "updateduser5", updatedUser.Username)
}

func TestUserServiceDeleteUser(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	// Create a user first
	user := &models.User{
		Email:    "test6@example.com",
		Username: "testuser6",
		Password: "password123",
	}
	err := userService.CreateUser(user)
	assert.NoError(t, err)
	
	// Delete the user
	err = userService.DeleteUser(user.ID)
	assert.NoError(t, err)
	
	// Verify the user was deleted
	var deletedUser models.User
	result := db.First(&deletedUser, user.ID)
	assert.Error(t, result.Error)
}

func TestUserServiceVerifyPassword(t *testing.T) {
	db := setupTestDB()
	userService := NewUserService(db)
	
	user := &models.User{
		Email:    "test7@example.com",
		Username: "testuser7",
		Password: "password123",
	}
	
	// Since password will be hashed by the BeforeCreate hook, 
	// we need to create the user first then verify
	err := userService.CreateUser(user)
	assert.NoError(t, err)
	
	// The password is now hashed, so we can use the VerifyPassword method
	result := userService.VerifyPassword(user, "password123")
	assert.True(t, result)
	
	// Verify wrong password
	result = userService.VerifyPassword(user, "wrongpassword")
	assert.False(t, result)
}


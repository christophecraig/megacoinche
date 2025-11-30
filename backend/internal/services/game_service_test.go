package services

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

func TestCreateGame(t *testing.T) {
	db := setupTestDB()
	gameService := NewGameService(db)

	game := &models.Game{
		GameType: "belote",
		Status:   "waiting",
		HostID:   1,
		Settings: models.GameSettings{
			TargetScore: 501,
		},
	}

	err := gameService.CreateGame(game)
	assert.NoError(t, err)
	assert.NotZero(t, game.ID)
}

func TestGetGame(t *testing.T) {
	db := setupTestDB()
	gameService := NewGameService(db)

	// Create a game first
	game := &models.Game{
		GameType: "coinche",
		Status:   "waiting",
		HostID:   1,
		Settings: models.GameSettings{
			TargetScore: 1000,
		},
	}
	err := gameService.CreateGame(game)
	assert.NoError(t, err)

	// Get the game
	retrievedGame, err := gameService.GetGame(game.ID)
	assert.NoError(t, err)
	assert.Equal(t, game.ID, retrievedGame.ID)
	assert.Equal(t, "coinche", retrievedGame.GameType)
	assert.Equal(t, "waiting", retrievedGame.Status)
	assert.Equal(t, uint(1), retrievedGame.HostID)
	assert.Equal(t, 1000, retrievedGame.Settings.TargetScore)
}

func TestJoinGame(t *testing.T) {
	db := setupTestDB()
	gameService := NewGameService(db)

	// Create a user first
	user := &models.User{
		Email:    "player@example.com",
		Username: "testplayer",
		Password: "password123",
	}
	err := db.Create(user).Error
	assert.NoError(t, err)

	// Create a game
	game := &models.Game{
		GameType: "belote",
		HostID:   1,
		Settings: models.GameSettings{
			TargetScore: 501,
		},
	}
	err = db.Create(game).Error
	assert.NoError(t, err)

	// Join the game
	err = gameService.JoinGame(game.ID, user.ID, 1) // Seat 1
	assert.NoError(t, err)

	// Verify the player was added
	var player models.GamePlayer
	err = db.Where("game_id = ? AND user_id = ?", game.ID, user.ID).First(&player).Error
	assert.NoError(t, err)
	assert.Equal(t, game.ID, player.GameID)
	assert.Equal(t, user.ID, player.UserID)
	assert.Equal(t, 1, player.SeatNumber)
	assert.Equal(t, 1, player.Team) // Even seat numbers (2,4) are team 2, odd (1,3) are team 1
	assert.False(t, player.IsReady)
}

func TestStartGame(t *testing.T) {
	db := setupTestDB()
	gameService := NewGameService(db)

	// Create users
	users := []*models.User{
		{
			Email:    "startplayer1@example.com",
			Username: "player1",
			Password: "password123",
		},
		{
			Email:    "startplayer2@example.com",
			Username: "player2",
			Password: "password123",
		},
		{
			Email:    "startplayer3@example.com",
			Username: "player3",
			Password: "password123",
		},
		{
			Email:    "startplayer4@example.com",
			Username: "player4",
			Password: "password123",
		},
	}
	
	for _, user := range users {
		err := db.Create(user).Error
		assert.NoError(t, err)
	}

	// Create a game
	game := &models.Game{
		GameType:   "belote",
		MinPlayers: 4, // Need 4 players for this test
		MaxPlayers: 4,
		HostID:     1,
		Settings:   models.GameSettings{
			TargetScore: 501,
		},
	}
	err := db.Create(game).Error
	assert.NoError(t, err)

	// Add players to the game
	for i, user := range users {
		player := &models.GamePlayer{
			GameID:     game.ID,
			UserID:     user.ID,
			SeatNumber: i + 1,
			IsReady:    true,
		}
		err = db.Create(player).Error
		assert.NoError(t, err)
	}

	// Start the game
	err = gameService.StartGame(game.ID)
	assert.NoError(t, err)

	// Get the game again and verify status
	updatedGame, err := gameService.GetGame(game.ID)
	assert.NoError(t, err)
	assert.Equal(t, "in_progress", updatedGame.Status)
	assert.NotNil(t, updatedGame.StartedAt)
}

func TestCreateDeck(t *testing.T) {
	db := setupTestDB()
	gameService := NewGameService(db)

	deck := gameService.createDeck()
	assert.Len(t, deck, 32) // Standard belote/coinche deck has 32 cards

	// Verify some specific cards exist
	sevenOfHeartsFound := false
	aceOfSpadesFound := false
	for _, card := range deck {
		if card.Suit == "hearts" && card.Rank == "7" {
			sevenOfHeartsFound = true
		}
		if card.Suit == "spades" && card.Rank == "A" {
			aceOfSpadesFound = true
		}
	}
	
	assert.True(t, sevenOfHeartsFound, "Seven of hearts should be in the deck")
	assert.True(t, aceOfSpadesFound, "Ace of spades should be in the deck")
}

func TestGetCardValue(t *testing.T) {
	db := setupTestDB()
	gameService := NewGameService(db)

	// Test non-trump value
	value := gameService.getCardValue("J", "spades", "hearts") // Jack of spades, hearts is trump
	assert.Equal(t, 2, value) // Jack of non-trump should have value 2

	// Test trump value for Jack
	trumpValue := gameService.getTrumpValue("J")
	assert.Equal(t, 20, trumpValue) // Jack of trump should have value 20
}


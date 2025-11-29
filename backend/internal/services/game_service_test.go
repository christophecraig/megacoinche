package services

import (
	"testing"
	"time"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupGameServiceTestDB() *gorm.DB {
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
	db := setupGameServiceTestDB()
	service := NewGameService(db)

	game := &models.Game{
		GameType: "belote",
		Status:   "waiting",
		HostID:   1,
		Settings: models.GameSettings{
			TargetScore: 501,
		},
	}

	err := service.CreateGame(game)
	assert.NoError(t, err)
	assert.NotZero(t, game.ID)
}

func TestJoinGame(t *testing.T) {
	db := setupGameServiceTestDB()
	service := NewGameService(db)

	// Create a user first
	user := &models.User{
		Email:    "joinplayer@example.com",
		Username: "testjoiner",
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
	err = service.JoinGame(game.ID, user.ID, 1) // Seat 1
	assert.NoError(t, err)

	// Check if player is in the game
	var player models.GamePlayer
	err = db.Where("game_id = ? AND user_id = ?", game.ID, user.ID).First(&player).Error
	assert.NoError(t, err)
	assert.Equal(t, game.ID, player.GameID)
	assert.Equal(t, user.ID, player.UserID)
	assert.Equal(t, 1, player.SeatNumber)
}

func TestDealCards(t *testing.T) {
	db := setupGameServiceTestDB()
	service := NewGameService(db)

	// Create users with unique names
	users := []*models.User{
		{
			Email:    "dealplayer1@example.com",
			Username: "dealtester1",
			Password: "password123",
		},
		{
			Email:    "dealplayer2@example.com",
			Username: "dealtester2",
			Password: "password123",
		},
		{
			Email:    "dealplayer3@example.com",
			Username: "dealtester3",
			Password: "password123",
		},
		{
			Email:    "dealplayer4@example.com",
			Username: "dealtester4",
			Password: "password123",
		},
	}
	
	for _, user := range users {
		err := db.Create(user).Error
		assert.NoError(t, err)
	}

	// Create a game
	game := &models.Game{
		GameType:    "belote",
		HostID:      1,
		MinPlayers:  4, // Need 4 players for a complete game
		MaxPlayers:  4,
		Settings:    models.GameSettings{
			TargetScore:         501,
			DistributionPattern: "3-2-3",
		},
		CreatedAt: time.Now(),
	}
	err := db.Create(game).Error
	assert.NoError(t, err)

	// Add players to the game
	for i, user := range users {
		player := &models.GamePlayer{
			GameID:     game.ID,
			UserID:     user.ID,
			SeatNumber: i + 1, // Seats 1, 2, 3, 4
			IsReady:    true,
		}
		err = db.Create(player).Error
		assert.NoError(t, err)
	}

	// Now try to deal cards
	err = service.DealCards(game.ID)
	assert.NoError(t, err)
	
	// Check if all players have the correct number of cards (8 in 3-2-3 pattern)
	var players []models.GamePlayer
	err = db.Where("game_id = ?", game.ID).Find(&players).Error
	assert.NoError(t, err)
	assert.Len(t, players, 4) // We expect 4 players
	
	for _, player := range players {
		assert.Len(t, player.Hand, 8) // Each player should have 8 cards after dealing
	}
}

func TestCreateDeck(t *testing.T) {
	service := &GameService{}

	deck := service.createDeck()
	assert.Len(t, deck, 32) // Standard belote/coinche deck has 32 cards

	// Check for some specific cards
	sevenOfSpadesFound := false
	aceOfHeartsFound := false
	for _, card := range deck {
		if card.Suit == "spades" && card.Rank == "7" {
			sevenOfSpadesFound = true
		}
		if card.Suit == "hearts" && card.Rank == "A" {
			aceOfHeartsFound = true
		}
	}
	
	assert.True(t, sevenOfSpadesFound, "Seven of spades should be in the deck")
	assert.True(t, aceOfHeartsFound, "Ace of hearts should be in the deck")
}

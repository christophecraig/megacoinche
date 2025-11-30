package handlers

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Global DB instance
var DB *gorm.DB

// SetDB sets the global database instance
func SetDB(db *gorm.DB) {
	DB = db
}

// CreateGame handles creating a new game
func CreateGame(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"error": "User not authenticated",
		})
		return
	}
	userID := userIDInterface.(uint)

	var req struct {
		GameType      string             `json:"game_type"`
		MinPlayers    int                `json:"min_players"`
		MaxPlayers    int                `json:"max_players"`
		Password      string             `json:"password"`
		Settings      models.GameSettings `json:"settings"`
		TargetScore   int                `json:"target_score"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Validate game type
	validTypes := map[string]bool{
		"belote":        true,
		"coinche":       true,
		"modern_coinche": true,
	}
	if !validTypes[req.GameType] {
		c.JSON(400, gin.H{
			"error": "Invalid game type",
			"details": "Supported types: belote, coinche, modern_coinche",
		})
		return
	}
	
	// Create the game
	game := &models.Game{
		GameType:    req.GameType,
		Status:      "waiting", // Start in waiting state
		MaxPlayers:  req.MaxPlayers,
		MinPlayers:  req.MinPlayers,
		Password:    req.Password,
		Settings:    req.Settings,
		HostID:      userID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	result := DB.Create(game)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create game",
			"details": result.Error.Error(),
		})
		return
	}
	
	// Add host as first player
	player := &models.GamePlayer{
		GameID:        game.ID,
		UserID:        userID,
		SeatNumber:    1, // Host gets seat 1
		IsReady:       false,
		Team:          1, // Seats 1 and 3 are team 1, 2 and 4 are team 2
		JoinedAt:      time.Now(),
		Hand:          []models.Card{}, // Initially empty hand
		Score:         0,
		Belote:        "",
		Announcements: "",
	}
	
	DB.Create(player)
	
	c.JSON(201, gin.H{
		"message": "Game created successfully",
		"game":    game,
		"player":  player,
	})
}

// GetGame handles retrieving a specific game by ID
func GetGame(c *gin.Context) {
	gameID := c.Param("id")
	
	var game models.Game
	err := DB.Preload("Players.User").Preload("Rounds").First(&game, gameID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{
				"error": "Game not found",
			})
			return
		}
		c.JSON(500, gin.H{
			"error": "Database error",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"game": game,
	})
}

// GetAvailableGames handles retrieving available games
func GetAvailableGames(c *gin.Context) {
	var games []models.Game
	err := DB.Where("status = ?", "waiting").Preload("Players.User").Find(&games).Error
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to retrieve games",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"games": games,
	})
}

// JoinGame handles a player joining a game
func JoinGame(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"error": "User not authenticated",
		})
		return
	}
	userID := userIDInterface.(uint)
	
	gameID := c.Param("id")
	
	var game models.Game
	err := DB.First(&game, gameID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{
				"error": "Game not found",
			})
			return
		}
		c.JSON(500, gin.H{
			"error": "Database error",
			"details": err.Error(),
		})
		return
	}
	
	// Check if game is full
	var playerCount int64
	DB.Model(&models.GamePlayer{}).Where("game_id = ?", gameID).Count(&playerCount)
	if int(playerCount) >= game.MaxPlayers {
		c.JSON(409, gin.H{
			"error": "Game is already full",
		})
		return
	}
	
	// Check if this user is already in the game
	var existingPlayer models.GamePlayer
	err = DB.Where("game_id = ? AND user_id = ?", gameID, userID).First(&existingPlayer).Error
	if err == nil {
		c.JSON(409, gin.H{
			"error": "User already in this game",
		})
		return
	}
	
	// Find the next available seat number (1-4)
	var gamePlayers []models.GamePlayer
	DB.Where("game_id = ?", gameID).Find(&gamePlayers)
	
	usedSeats := make(map[int]bool)
	for _, player := range gamePlayers {
		usedSeats[player.SeatNumber] = true
	}
	
	// Find first available seat
	seatNumber := 1
	for usedSeats[seatNumber] && seatNumber <= 4 {
		seatNumber++
	}
	
	if seatNumber > 4 {
		c.JSON(500, gin.H{
			"error": "Failed to find available seat",
		})
		return
	}
	
	// Add player to the game
	newPlayer := &models.GamePlayer{
		GameID:        game.ID,
		UserID:        userID,
		SeatNumber:    seatNumber,
		IsReady:       false,
		Team:          (seatNumber-1)%2 + 1, // Alternate teams (1,2,1,2)
		JoinedAt:      time.Now(),
		Hand:          []models.Card{}, // Initially empty hand
		Score:         0,
		Belote:        "",
		Announcements: "",
	}
	
	err = DB.Create(newPlayer).Error
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to join game",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"message": "Successfully joined game",
		"game_id": game.ID,
		"player":  newPlayer,
	})
}

// StartGame handles starting a game
func StartGame(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id") 
	if !exists {
		c.JSON(401, gin.H{
			"error": "User not authenticated",
		})
		return
	}
	hostID := userIDInterface.(uint)
	
	gameID := c.Param("id")
	
	var game models.Game
	err := DB.First(&game, gameID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{
				"error": "Game not found",
			})
			return
		}
		c.JSON(500, gin.H{
			"error": "Database error",
			"details": err.Error(),
		})
		return
	}
	
	// Only the host can start the game
	if game.HostID != hostID {
		c.JSON(403, gin.H{
			"error": "Only the host can start the game",
		})
		return
	}
	
	// Check if we have enough players
	var players []models.GamePlayer
	DB.Where("game_id = ?", gameID).Find(&players)
	
	if len(players) < game.MinPlayers {
		c.JSON(400, gin.H{
			"error": "Not enough players to start game",
			"required": game.MinPlayers,
			"actual": len(players),
		})
		return
	}
	
	// Update game status
	game.Status = "in_progress"
	now := time.Now()
	game.StartedAt = &now
	game.UpdatedAt = now
	
	result := DB.Save(&game)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to start game",
			"details": result.Error.Error(),
		})
		return
	}
	
	// Create the first round
	firstRound := &models.Round{
		GameID:      game.ID,
		RoundNumber: 1,
		Status:      "play", // Default to play status for now
		Tricks:      []models.Trick{}, // Initially no tricks
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	
	DB.Create(firstRound)
	
	// Deal cards to players
	dealCardsToPlayers(gameID)
	
	c.JSON(200, gin.H{
		"message": "Game started successfully",
		"game_id": game.ID,
		"round":   firstRound,
	})
}

// PlayCard handles a card being played in a game
func PlayCard(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"error": "User not authenticated",
		})
		return
	}
	userID := userIDInterface.(uint)
	
	gameID := c.Param("id")
	
	var req struct {
		Card models.Card `json:"card"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Get the game
	var game models.Game
	err := DB.First(&game, gameID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{
				"error": "Game not found",
			})
			return
		}
		c.JSON(500, gin.H{
			"error": "Database error",
			"details": err.Error(),
		})
		return
	}
	
	// Check if game is in progress
	if game.Status != "in_progress" {
		c.JSON(400, gin.H{
			"error": "Game is not in progress",
		})
		return
	}
	
	// Find the player
	var player models.GamePlayer
	err = DB.Where("game_id = ? AND user_id = ?", gameID, userID).First(&player).Error
	if err != nil {
		c.JSON(401, gin.H{
			"error": "Player not in this game",
		})
		return
	}
	
	// Verify player has the card (deserialize player's hand and verify)
	var playerHand []models.Card
	err = json.Unmarshal([]byte("[]"), &playerHand) // In a real impl, this would deserialize the hand from DB
	if err != nil {
		playerHand = []models.Card{} // Default to empty hand on error
	}
	
	hasCard := false
	remainingCards := []models.Card{}
	for _, handCard := range playerHand {
		if handCard.Suit == req.Card.Suit && handCard.Rank == req.Card.Rank {
			hasCard = true
		} else {
			remainingCards = append(remainingCards, handCard)
		}
	}
	
	if !hasCard {
		c.JSON(400, gin.H{
			"error": "Player does not have this card",
		})
		return
	}
	
	// Update player's hand (serialize and save)
	updatedHandBytes, err := json.Marshal(remainingCards)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to serialize player hand",
		})
		return
	}
	
	DB.Model(&models.GamePlayer{}).Where("id = ?", player.ID).Update("hand", string(updatedHandBytes))
	
	// Get current round
	var round models.Round
	err = DB.Where("game_id = ? AND status = ?", gameID, "play").First(&round).Error
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to get current round",
			"details": err.Error(),
		})
		return
	}
	
	// Get or create current trick
	var currentTrick *models.Trick
	var tricks []models.Trick
	DB.Where("round_id = ?", round.ID).Order("trick_number DESC").Find(&tricks)
	
	if len(tricks) == 0 || len(tricks[0].PlayedCards) == 4 {
		// Create new trick if no tricks exist or last trick is full
		newTrick := &models.Trick{
			RoundID:     round.ID,
			TrickNumber: len(tricks) + 1,
			LeadPlayerID: player.ID,
			PlayedCards: []models.PlayedCard{
				{
					PlayerID: userID,
					Card:     req.Card,
				},
			},
			CreatedAt: time.Now(),
		}
		
		DB.Create(newTrick)
		currentTrick = newTrick
	} else {
		// Add to existing trick
		DB.Model(&tricks[0]).
			Update("played_cards", append(tricks[0].PlayedCards, models.PlayedCard{
				PlayerID: userID,
				Card:     req.Card,
			}))
	}
	
	c.JSON(200, gin.H{
		"message": "Card played successfully",
		"game_id": gameID,
		"card":    req.Card,
	})
}

// MakeBid handles bidding in coinche
func MakeBid(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"error": "User not authenticated",
		})
		return
	}
	userID := userIDInterface.(uint)
	
	gameID := c.Param("id")
	
	var req struct {
		Amount    int    `json:"amount"`
		Suit      string `json:"suit"`
		IsCoinche *bool  `json:"is_coinche"`  // nil=not coinche, true=surcoinche, false=coinche
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Validate bid suit if provided
	if req.Suit != "" {
		validSuits := map[string]bool{
			"hearts":    true,
			"diamonds":  true,
			"clubs":     true,
			"spades":    true,
			"no_trump":  true,
			"all_trump": true,
		}
		
		if !validSuits[req.Suit] {
			c.JSON(400, gin.H{
				"error": "Invalid suit",
				"details": "Supported suits: hearts, diamonds, clubs, spades, no_trump, all_trump",
			})
			return
		}
	}
	
	// For now, just return success (real implementation would validate and process bids)
	c.JSON(200, gin.H{
		"message": "Bid processed",
		"game_id": gameID,
		"bid": gin.H{
			"amount": req.Amount,
			"suit":   req.Suit,
			"is_coinche": req.IsCoinche,
			"player_id": userID,
		},
	})
}

// DeclareTrump handles trump declaration in belote
func DeclareTrump(c *gin.Context) {
	userIDInterface, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, gin.H{
			"error": "User not authenticated",
		})
		return
	}
	userID := userIDInterface.(uint)
	
	gameID := c.Param("id")
	
	var req struct {
		Suit     string `json:"suit"`
		Contract int    `json:"contract"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Validate trump suit
	validSuits := map[string]bool{
		"hearts":    true,
		"diamonds":  true,
		"clubs":     true,
		"spades":    true,
		"no_trump":  true,
		"all_trump": true,
	}
	
	if !validSuits[req.Suit] {
		c.JSON(400, gin.H{
			"error": "Invalid trump suit",
			"details": "Supported suits: hearts, diamonds, clubs, spades, no_trump, all_trump",
		})
		return
	}
	
	// For now, just return success (real implementation would validate game state)
	var game models.Game
	err := DB.First(&game, gameID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(404, gin.H{
				"error": "Game not found",
			})
			return
		}
		c.JSON(500, gin.H{
			"error": "Database error",
			"details": err.Error(),
		})
		return
	}
	
	c.JSON(200, gin.H{
		"message": "Trump declared successfully",
		"game_id": gameID,
		"trump": gin.H{
			"suit": req.Suit,
			"contract": req.Contract,
			"declared_by": userID,
		},
	})
}

// dealCardsToPlayers distributes cards to all players in the game
func dealCardsToPlayers(gameID uint) {
	// Create a deck of cards
	deck := createDeck()
	
	// Shuffle the deck
	rand.Seed(time.Now().UnixNano())
	for i := len(deck) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
	
	// Get all players in the game
	var players []models.GamePlayer
	DB.Where("game_id = ?", gameID).Find(&players)
	
	// Distribute cards according to the game's distribution pattern
	game := models.Game{}
	DB.First(&game, gameID)
	
	pattern := game.Settings.DistributionPattern
	cardIndex := 0
	
	switch pattern {
	case "3-2-3": // 3 cards, then 2 cards, then 3 cards
		// Deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Then deal 2 cards to each player
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Finally deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	case "2-3-3": // 2 cards, then 3 cards, then 3 cards
		// Deal 2 cards to each player
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Then deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Finally deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	case "3-3-2": // 3 cards, then 3 cards, then 2 cards
		// Deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Then deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Finally deal 2 cards to each player
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	default: // Default to 3-2-3
		// Deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Then deal 2 cards to each player
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		// Finally deal 3 cards to each player
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	}
	
	// Update each player's hand in the database
	for i := range players {
		handBytes, _ := json.Marshal(players[i].Hand)
		DB.Model(&models.GamePlayer{}).Where("id = ?", players[i].ID).Update("hand", string(handBytes))
	}
}

// createDeck creates a standard 32-card belote/coinche deck
func createDeck() []models.Card {
	suits := []string{"hearts", "diamonds", "clubs", "spades"}
	ranks := []string{"7", "8", "9", "10", "J", "Q", "K", "A"}
	
	var deck []models.Card
	for _, suit := range suits {
		for _, rank := range ranks {
			deck = append(deck, models.Card{
				Suit:  suit,
				Rank:  rank,
				Value: 0, // This would be calculated based on trump/non-trump in real game
			})
		}
	}
	
	return deck
}


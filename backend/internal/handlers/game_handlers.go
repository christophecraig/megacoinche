package handlers

import (
	"encoding/json"
	"math/rand"
	"strconv"
	"time"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// DB holds the database connection
var DB *gorm.DB

// SetDB sets the database connection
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
	
	game := &models.Game{
		GameType:    req.GameType,
		Status:      "waiting",
		MaxPlayers:  req.MaxPlayers,
		MinPlayers:  req.MinPlayers,
		Password:    req.Password,
		Settings:    req.Settings,
		HostID:      userID,
		CreatedAt:   time.Now(),
	}
	
	result := DB.Create(game)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to create game",
			"details": result.Error.Error(),
		})
		return
	}
	
	player := &models.GamePlayer{
		GameID:     game.ID,
		UserID:     userID,
		SeatNumber: 1,
		IsReady:    false,
		Team:       1,
		JoinedAt:   time.Now(),
		Hand:       []models.Card{},
		Score:      0,
		Belote:     "",
		Announcements: "",
	}
	
	DB.Create(player)
	
	c.JSON(201, gin.H{
		"message": "Game created successfully",
		"game":    game,
		"player":  player,
	})
}

// GetGame retrieves a specific game by ID
func GetGame(c *gin.Context) {
	gameID := c.Param("id")
	
	id, err := strconv.ParseUint(gameID, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid game ID",
		})
		return
	}
	
	var game models.Game
	err = DB.Preload("Players.User").Preload("Rounds").First(&game, uint(id)).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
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

// GetAvailableGames retrieves available games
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

// JoinGame adds a player to a game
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
	
	id, err := strconv.ParseUint(gameID, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid game ID",
		})
		return
	}
	
	var game models.Game
	err = DB.First(&game, uint(id)).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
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
	
	var playerCount int64
	DB.Model(&models.GamePlayer{}).Where("game_id = ?", id).Count(&playerCount)
	if int(playerCount) >= game.MaxPlayers {
		c.JSON(409, gin.H{
			"error": "Game is already full",
		})
		return
	}
	
	var existingPlayer models.GamePlayer
	err = DB.Where("game_id = ? AND user_id = ?", id, userID).First(&existingPlayer).Error
	if err == nil {
		c.JSON(409, gin.H{
			"error": "User already in this game",
		})
		return
	}
	
	var gamePlayers []models.GamePlayer
	DB.Where("game_id = ?", id).Find(&gamePlayers)
	
	usedSeats := make(map[int]bool)
	for _, player := range gamePlayers {
		usedSeats[player.SeatNumber] = true
	}
	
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
	
	newPlayer := &models.GamePlayer{
		GameID:     game.ID,
		UserID:     userID,
		SeatNumber: seatNumber,
		IsReady:    false,
		Team:       (seatNumber-1)%2 + 1,
		JoinedAt:   time.Now(),
		Hand:       []models.Card{},
		Score:      0,
		Belote:     "",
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

// StartGame starts a game if it has enough players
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
	
	id, err := strconv.ParseUint(gameID, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid game ID",
		})
		return
	}
	
	var game models.Game
	err = DB.First(&game, uint(id)).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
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
	
	if game.HostID != hostID {
		c.JSON(403, gin.H{
			"error": "Only the host can start the game",
		})
		return
	}
	
	var players []models.GamePlayer
	DB.Where("game_id = ?", id).Find(&players)
	
	if len(players) < game.MinPlayers {
		c.JSON(400, gin.H{
			"error": "Not enough players to start game",
			"required": game.MinPlayers,
			"actual": len(players),
		})
		return
	}
	
	game.Status = "in_progress"
	now := time.Now()
	game.StartedAt = &now
	
	result := DB.Save(&game)
	if result.Error != nil {
		c.JSON(500, gin.H{
			"error": "Failed to start game",
			"details": result.Error.Error(),
		})
		return
	}
	
	firstRound := &models.Round{
		GameID:      game.ID,
		RoundNumber: 1,
		Status:      "play",
	}
	
	DB.Create(firstRound)
	
	gameIDUint, _ := strconv.ParseUint(gameID, 10, 32)
	dealCardsToPlayers(uint(gameIDUint))
	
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
	
	id, err := strconv.ParseUint(gameID, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid game ID",
		})
		return
	}
	
	var game models.Game
	err = DB.First(&game, uint(id)).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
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
	
	if game.Status != "in_progress" {
		c.JSON(400, gin.H{
			"error": "Game is not in progress",
		})
		return
	}
	
	var player models.GamePlayer
	err = DB.Where("game_id = ? AND user_id = ?", id, userID).First(&player).Error
	if err != nil {
		c.JSON(401, gin.H{
			"error": "Player not in this game",
		})
		return
	}
	
	cardIndex := -1
	for i, handCard := range player.Hand {
		if handCard.Suit == req.Card.Suit && handCard.Rank == req.Card.Rank {
			cardIndex = i
			break
		}
	}
	
	if cardIndex == -1 {
		c.JSON(400, gin.H{
			"error": "Player does not have this card",
		})
		return
	}
	
	remainingCards := append(player.Hand[:cardIndex], player.Hand[cardIndex+1:]...)
	player.Hand = remainingCards
	DB.Save(&player)
	
	var round models.Round
	err = DB.Where("game_id = ? AND status = ?", id, "play").First(&round).Error
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Failed to get current round",
			"details": err.Error(),
		})
		return
	}
	
	var tricks []models.Trick
	DB.Where("round_id = ?", round.ID).Order("trick_number DESC").Find(&tricks)
	
	if len(tricks) == 0 || len(tricks[0].PlayedCards) == 4 {
		newTrick := models.Trick{
			RoundID:     round.ID,
			TrickNumber: len(tricks) + 1,
			LeadPlayer:  userID, // Using correct field name
			WinnerID:    0,
			PlayedCards: []models.PlayedCard{{PlayerID: userID, Card: req.Card, IsWinner: false}}, // Using correct type
			CreatedAt:   time.Now(),
		}
		
		DB.Create(&newTrick)
	} else {
		updatedCards := append(tricks[0].PlayedCards, models.PlayedCard{PlayerID: userID, Card: req.Card, IsWinner: false})
		DB.Model(&tricks[0]).Update("played_cards", updatedCards)
	}
	
	c.JSON(200, gin.H{
		"message": "Card played successfully",
		"game_id": id,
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
		IsCoinche *bool  `json:"is_coinche"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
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
	
	id, err := strconv.ParseUint(gameID, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid game ID",
		})
		return
	}
	
	c.JSON(200, gin.H{
		"message": "Bid processed",
		"game_id": id,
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
	
	id, err := strconv.ParseUint(gameID, 10, 32)
	if err != nil {
		c.JSON(400, gin.H{
			"error": "Invalid game ID",
		})
		return
	}
	
	var game models.Game
	err = DB.First(&game, uint(id)).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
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
		"game_id": id,
		"trump": gin.H{
			"suit": req.Suit,
			"contract": req.Contract,
			"declared_by": userID,
		},
	})
}

// dealCardsToPlayers distributes cards to all players in the game
func dealCardsToPlayers(gameID uint) {
	deck := createDeck()
	
	rand.Seed(time.Now().UnixNano())
	for i := len(deck) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
	
	var players []models.GamePlayer
	DB.Where("game_id = ?", gameID).Find(&players)
	
	game := models.Game{}
	DB.First(&game, gameID)
	
	pattern := game.Settings.DistributionPattern
	cardIndex := 0
	
	switch pattern {
	case "3-2-3":
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	case "2-3-3":
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	case "3-3-2":
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	default:
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 2; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
		for i := 0; i < 3; i++ {
			for j := range players {
				if cardIndex < len(deck) {
					players[j].Hand = append(players[j].Hand, deck[cardIndex])
					cardIndex++
				}
			}
		}
	}
	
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
				Value: getCardValue(rank),
			})
		}
	}
	
	return deck
}

// getCardValue returns the value of a card based on game rules
func getCardValue(rank string) int {
	values := map[string]int{
		"7": 0,
		"8": 0,
		"9": 0,
		"10": 10,
		"J": 2,
		"Q": 3,
		"K": 4,
		"A": 11,
	}
	
	return values[rank]
}

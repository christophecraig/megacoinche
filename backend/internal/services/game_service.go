package services

import (
	"encoding/json"
	"errors"
	"math/rand"
	"time"

	"github.com/christophecraig/megacoinche/backend/internal/models"
	"gorm.io/gorm"
)

// GameService provides methods for game-related operations
type GameService struct {
	DB *gorm.DB
}

// NewGameService creates a new GameService with the provided database connection
func NewGameService(db *gorm.DB) *GameService {
	return &GameService{DB: db}
}

// CreateGame creates a new game in the database
func (s *GameService) CreateGame(game *models.Game) error {
	return s.DB.Create(game).Error
}

// GetGame retrieves a game by its ID
func (s *GameService) GetGame(id uint) (*models.Game, error) {
	var game models.Game
	err := s.DB.Preload("Players.User").Preload("Rounds").First(&game, id).Error
	if err != nil {
		return nil, err
	}
	return &game, nil
}

// JoinGame adds a player to a game
func (s *GameService) JoinGame(gameID uint, userID uint, seatNumber int) error {
	game, err := s.GetGame(gameID)
	if err != nil {
		return err
	}

	// Check if game already has 4 players
	if len(game.Players) >= 4 {
		return errors.New("game is already full")
	}

	// Add player to game
	player := &models.GamePlayer{
		GameID:     gameID,
		UserID:     userID,
		SeatNumber: seatNumber,
		IsReady:    false,
		// Determine team based on seat number (1 and 3 are team 1, 2 and 4 are team 2)
		Team: seatNumber%2 + 1,
	}
	
	return s.DB.Create(player).Error
}

// StartGame starts a game if it has enough players
func (s *GameService) StartGame(gameID uint) error {
	game, err := s.GetGame(gameID)
	if err != nil {
		return err
	}

	// Check if there are enough players
	if len(game.Players) < game.MinPlayers {
		return errors.New("not enough players to start game")
	}

	// Set game status to in progress
	game.Status = "in_progress"
	now := time.Now()
	game.StartedAt = &now
	
	return s.DB.Save(game).Error
}

// DealCards deals cards to players according to the specified pattern
func (s *GameService) DealCards(gameID uint) error {
	game, err := s.GetGame(gameID)
	if err != nil {
		return err
	}

	// Create a deck of cards
	deck := s.createDeck()
	s.shuffleDeck(deck)

	// Distribute cards based on the game's distribution pattern
	pattern := game.Settings.DistributionPattern
	cardIndex := 0
	
	switch pattern {
	case "3-2-3":
		cardIndex = s.dealWithPattern323(game, deck, cardIndex)
	case "2-3-3":
		cardIndex = s.dealWithPattern233(game, deck, cardIndex)
	case "3-3-2":
		cardIndex = s.dealWithPattern332(game, deck, cardIndex)
	default:
		// Default to 3-2-3
		cardIndex = s.dealWithPattern323(game, deck, cardIndex)
	}

	// Update player hands in the database - serialize before saving
	for i := range game.Players {
		serializedHand, err := json.Marshal(game.Players[i].Hand)
		if err != nil {
			return err
		}
		// Update the specific player's hand using their ID
		result := s.DB.Model(&models.GamePlayer{}).
			Where("id = ?", game.Players[i].ID).
			Update("hand", string(serializedHand))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			// If update didn't affect any rows, try to find and update the player
			var player models.GamePlayer
			err := s.DB.First(&player, game.Players[i].ID).Error
			if err != nil {
				return err
			}
			player.Hand = game.Players[i].Hand
			serializedHand, err := json.Marshal(player.Hand)
			if err != nil {
				return err
			}
			if err := s.DB.Model(&player).Update("hand", string(serializedHand)).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// createDeck creates a standard deck of 32 belote/coinche cards
func (s *GameService) createDeck() []models.Card {
	suits := []string{"hearts", "diamonds", "clubs", "spades"}
	ranks := []string{"7", "8", "9", "10", "J", "Q", "K", "A"}
	
	var deck []models.Card
	for _, suit := range suits {
		for _, rank := range ranks {
			deck = append(deck, models.Card{
				Suit: suit,
				Rank: rank,
				Value: s.getCardValue(rank, suit),
			})
		}
	}
	
	return deck
}

// shuffleDeck shuffles the deck using Fisher-Yates algorithm
func (s *GameService) shuffleDeck(deck []models.Card) {
	rand.Seed(time.Now().UnixNano())
	for i := len(deck) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
}

// getCardValue returns the value of a card for game logic
func (s *GameService) getCardValue(rank, suit string) int {
	// In belote/coinche, values can vary depending on trump
	// This is the non-trump value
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

// getTrumpValue returns the value of a card when it's a trump
func (s *GameService) getTrumpValue(rank string) int {
	trumpValues := map[string]int{
		"7": 0,
		"8": 0,
		"9": 14, // 9 becomes stronger in trump
		"10": 10,
		"J": 20, // Jack becomes strongest in trump
		"Q": 3,
		"K": 4,
		"A": 11,
	}
	
	return trumpValues[rank]
}

// dealWithPattern323 deals cards in 3-2-3 distribution
func (s *GameService) dealWithPattern323(game *models.Game, deck []models.Card, startIdx int) int {
	currentIdx := startIdx
	// First deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	// Then deal 2 cards to each player
	for i := 0; i < 2; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	// Finally deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	return currentIdx
}

// dealWithPattern233 deals cards in 2-3-3 distribution
func (s *GameService) dealWithPattern233(game *models.Game, deck []models.Card, startIdx int) int {
	currentIdx := startIdx
	// First deal 2 cards to each player
	for i := 0; i < 2; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	// Then deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	// Finally deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	return currentIdx
}

// dealWithPattern332 deals cards in 3-3-2 distribution
func (s *GameService) dealWithPattern332(game *models.Game, deck []models.Card, startIdx int) int {
	currentIdx := startIdx
	// First deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	// Then deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	// Finally deal 2 cards to each player
	for i := 0; i < 2; i++ {
		for j := range game.Players {
			card := deck[currentIdx]
			game.Players[j].Hand = append(game.Players[j].Hand, card)
			currentIdx++
		}
	}
	
	return currentIdx
}

// PlayCard records a player playing a card in the current trick
func (s *GameService) PlayCard(gameID, userID uint, card models.Card) error {
	game, err := s.GetGame(gameID)
	if err != nil {
		return err
	}

	// Find the current round
	var currentRound *models.Round
	for _, r := range game.Rounds {
		if r.Status == "play" { // Assuming "play" means the round is active
			currentRound = &r
			break
		}
	}
	
	if currentRound == nil {
		return errors.New("no active round found")
	}

	// Find the player
	var currentPlayer *models.GamePlayer
	for i := range game.Players {
		if game.Players[i].UserID == userID {
			currentPlayer = &game.Players[i]
			break
		}
	}
	
	if currentPlayer == nil {
		return errors.New("player not found in this game")
	}

	// Verify the player has the card
	hasCard := false
	remainingCards := []models.Card{}
	for _, handCard := range currentPlayer.Hand {
		if handCard.Suit == card.Suit && handCard.Rank == card.Rank {
			hasCard = true
		} else {
			remainingCards = append(remainingCards, handCard)
		}
	}
	
	if !hasCard {
		return errors.New("player does not have this card")
	}
	
	// Update player's hand - serialize before saving
	serializedHand, err := json.Marshal(remainingCards)
	if err != nil {
		return err
	}
	
	result := s.DB.Model(&models.GamePlayer{}).
		Where("id = ?", currentPlayer.ID).
		Update("hand", string(serializedHand))
	if result.Error != nil {
		return result.Error
	}

	// Add card to the current trick
	if len(currentRound.Tricks) == 0 {
		// Create a new trick if none exist
		newTrick := &models.Trick{
			RoundID:     currentRound.ID,
			TrickNumber: 1,
			PlayedCards: []models.Card{card},
			CreatedAt:   time.Now(),
		}
		
		if err := s.DB.Create(newTrick).Error; err != nil {
			return err
		}
	} else {
		// Add to the last trick if it has less than 4 cards
		lastTrick := &currentRound.Tricks[len(currentRound.Tricks)-1]
		if len(lastTrick.PlayedCards) < 4 {
			lastTrick.PlayedCards = append(lastTrick.PlayedCards, card)
			// Update the trick in database
			if err := s.DB.Save(lastTrick).Error; err != nil {
				return err
			}
		} else {
			// Create a new trick
			newTrickNum := len(currentRound.Tricks) + 1
			newTrick := &models.Trick{
				RoundID:     currentRound.ID,
				TrickNumber: newTrickNum,
				PlayedCards: []models.Card{card},
				CreatedAt:   time.Now(),
			}
			
			if err := s.DB.Create(newTrick).Error; err != nil {
				return err
			}
		}
	}

	return nil
}


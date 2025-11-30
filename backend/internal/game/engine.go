package game

// GameEngine handles the core game logic for Belote/Coinche
type GameEngine struct {
	DB *gorm.DB
	CurrentGame *GameState
}

// GameState represents a game in progress
type GameState struct {
	GameID        uint               `json:"game_id"`
	Status        string             `json:"status"`              // waiting, trump_selection, bidding, play, completed
	Players       []GameStatePlayer  `json:"players"`
	CurrentRound  *RoundState        `json:"current_round,omitempty"`
	CurrentTrick  *TrickState        `json:"current_trick,omitempty"`
	TrumpSuit     string             `json:"trump_suit,omitempty"`
	DeclarerID    uint               `json:"declarer_id,omitempty"`  // Player ID of the declarer
	Contract      int                `json:"contract,omitempty"`   // Contract value (e.g., 80, 90, etc.)
	IsCoinche     *bool              `json:"is_coinche,omitempty"` // nil=not coinche, true=surcoinche, false=coinche
	Team1Score    int                `json:"team1_score"`
	Team2Score    int                `json:"team2_score"`
	TargetScore   int                `json:"target_score"`
	CreatedAt     time.Time          `json:"created_at"`
	StartedAt     *time.Time         `json:"started_at,omitempty"`
	UpdatedAt     time.Time          `json:"updated_at"`
}

// GameStatePlayer represents a player in the game state
type GameStatePlayer struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	GameID      uint         `json:"game_id" gorm:"not null"`
	UserID      uint         `json:"user_id" gorm:"not null"`
	SeatNumber  int          `json:"seat_number"`  // 1-4 representing N, E, S, W
	IsReady     bool         `json:"is_ready"`
	Team        int          `json:"team"`         // 1 or 2 (North/South vs East/West)
	JoinedAt    time.Time    `json:"joined_at"`
	
	// Game state tracking
	Hand         []models.Card `json:"-" gorm:"type:text;serializer:json"` // Player's current hand serialized
	Score        int          `json:"score"`
	IsDeclarer   bool         `json:"is_declarer"`
	Belote       string       `json:"belote" gorm:"type:text"` // Belote announcements as JSON array string
	Announcements string      `json:"announcements" gorm:"type:text"` // Announcements as JSON string
	
	// Relationship
	User        models.User  `json:"user" gorm:"foreignKey:UserID"`
}

// RoundState represents the state of the current round
type RoundState struct {
	ID            uint         `json:"id" gorm:"primaryKey"`
	GameID        uint         `json:"game_id" gorm:"not null"`
	RoundNumber   int          `json:"round_number"`
	Status        string       `json:"status"`     // trump_selection, bidding, play, completed
	TrumpSuit     string       `json:"trump_suit,omitempty"`
	DeclarerID    uint         `json:"declarer_id,omitempty"` // Player who became declarer
	Contract      int          `json:"contract,omitempty"`    // Contract value (e.g., 80, 90, etc.)
	IsCoinche     *bool        `json:"is_coinche,omitempty"` // nil=not coinche, true=surcoinche, false=coinche
	Tricks        []TrickState `json:"tricks" gorm:"serializer:json"`
	CurrentTrickID *uint       `json:"current_trick_id,omitempty"`
	CreatedAt     time.Time    `json:"created_at"`
}

// TrickState represents the state of a single trick
type TrickState struct {
	ID           uint         `json:"id" gorm:"primaryKey"`
	RoundID      uint         `json:"round_id" gorm:"not null"`
	TrickNumber  int          `json:"trick_number"`
	WinnerID     uint         `json:"winner_id,omitempty"`  // Player who won the trick
	LeadPlayerID uint         `json:"lead_player_id"`       // Player who led the trick
	PlayedCards  []PlayedCard `json:"played_cards" gorm:"serializer:json"`
	Points       int          `json:"points"`               // Points accumulated in this trick
	CreatedAt    time.Time    `json:"created_at"`
}

// PlayedCard represents a card played in a trick with associated metadata
type PlayedCard struct {
	PlayerID uint         `json:"player_id"`  // Player who played this card
	Card     models.Card  `json:"card"`       // The card played
	IsWinner bool         `json:"is_winner"`  // Whether this card won the trick
}

// NewGameEngine creates a new game engine instance with database connection
func NewGameEngine(db *gorm.DB) *GameEngine {
	return &GameEngine{
		DB: db,
		// We'll initialize CurrentGame separately when starting a game
	}
}

// InitializeGame sets up a new game state
func (ge *GameEngine) InitializeGame(gameID uint, players []models.GamePlayer, targetScore int) error {
	gameStatePlayers := make([]GameStatePlayer, len(players))
	for i, p := range players {
		gameStatePlayers[i] = GameStatePlayer{
			ID:         p.ID,
			GameID:     p.GameID,
			UserID:     p.UserID,
			SeatNumber: p.SeatNumber,
			IsReady:    p.IsReady,
			Team:       p.Team,
			Score:      0,
			IsDeclarer: false,
			Belote:     "",
			Announcements: "",
			Hand:       []models.Card{},
			JoinedAt:   p.JoinedAt,
			User:       p.User,
		}
	}
	
	ge.CurrentGame = &GameState{
		GameID:      gameID,
		Status:      "waiting", // Start in waiting state
		Players:     gameStatePlayers,
		Team1Score:  0,
		Team2Score:  0,
		TargetScore: targetScore,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	return nil
}

// StartGame begins a new game
func (ge *GameEngine) StartGame() error {
	if ge.CurrentGame == nil {
		return errors.New("game state not initialized")
	}
	
	// Change status to in progress
	ge.CurrentGame.Status = "in_progress"
	now := time.Now()
	ge.CurrentGame.StartedAt = &now
	ge.CurrentGame.UpdatedAt = now
	
	// Initialize the first round
	ge.CurrentGame.CurrentRound = &RoundState{
		GameID:      ge.CurrentGame.GameID,
		RoundNumber: 1,
		Status:      "trump_selection", // Start with trump selection phase
		Tricks:      []TrickState{},
		CreatedAt:   now,
	}
	
	return nil
}

// SelectTrump allows a player to select the trump suit
func (ge *GameEngine) SelectTrump(playerID uint, trumpSuit string, contract int) error {
	if ge.CurrentGame.CurrentRound == nil {
		return errors.New("no active round")
	}
	
	if ge.CurrentGame.CurrentRound.Status != "trump_selection" {
		return errors.New("not in trump selection phase")
	}
	
	// Validate trump suit
	validSuits := []string{"hearts", "diamonds", "clubs", "spades", "no_trump", "all_trump"}
	isValidSuit := false
	for _, suit := range validSuits {
		if trumpSuit == suit {
			isValidSuit = true
			break
		}
	}
	
	if !isValidSuit {
		return errors.New("invalid trump suit")
	}
	
	// Set trump and declarer
	ge.CurrentGame.CurrentRound.TrumpSuit = trumpSuit
	ge.CurrentGame.CurrentRound.DeclarerID = playerID
	ge.CurrentGame.CurrentRound.Contract = contract
	ge.CurrentGame.CurrentRound.Status = "play" // Move directly to play phase for this example
	
	// Mark the player as declarer
	for i := range ge.CurrentGame.Players {
		if ge.CurrentGame.Players[i].UserID == playerID {
			ge.CurrentGame.Players[i].IsDeclarer = true
		} else {
			ge.CurrentGame.Players[i].IsDeclarer = false
		}
	}
	
	// Deal cards after trump is selected
	if err := ge.DealCards(); err != nil {
		return err
	}
	
	return nil
}

// PlayCard processes a card played by a player
func (ge *GameEngine) PlayCard(playerID uint, card models.Card) error {
	if ge.CurrentGame.CurrentRound == nil {
		return errors.New("no active round")
	}
	
	if ge.CurrentGame.CurrentRound.Status != "play" {
		return errors.New("not in play phase")
	}
	
	// Find the player
	playerIndex := -1
	var player *GameStatePlayer
	for i := range ge.CurrentGame.Players {
		if ge.CurrentGame.Players[i].UserID == playerID {
			playerIndex = i
			player = &ge.CurrentGame.Players[i]
			break
		}
	}
	
	if player == nil {
		return errors.New("player not found in game")
	}
	
	// Verify the player has the card
	cardIndex := -1
	for i, handCard := range player.Hand {
		if handCard.Suit == card.Suit && handCard.Rank == card.Rank {
			cardIndex = i
			break
		}
	}
	
	if cardIndex == -1 {
		return errors.New("player does not have this card")
	}
	
	// Verify the card play follows game rules
	if err := ge.validateCardPlay(card, player, ge.CurrentGame.CurrentRound); err != nil {
		return err
	}
	
	// Remove card from player's hand
	newHand := []models.Card{}
	for i, handCard := range player.Hand {
		if i != cardIndex {
			newHand = append(newHand, handCard)
		}
	}
	ge.CurrentGame.Players[playerIndex].Hand = newHand
	
	// Add card to current trick
	currentTrick := ge.getCurrentIncompleteTrick()
	if currentTrick == nil {
		// Create a new trick if none exists or all are complete
		trickNumber := len(ge.CurrentGame.CurrentRound.Tricks) + 1
		newTrick := TrickState{
			ID:           0, // Will be set by DB on creation
			RoundID:      ge.CurrentGame.CurrentRound.ID,
			TrickNumber:  trickNumber,
			LeadPlayerID: playerID,
			PlayedCards:  []PlayedCard{{PlayerID: playerID, Card: card}},
			CreatedAt:    time.Now(),
		}
		ge.CurrentGame.CurrentRound.Tricks = append(ge.CurrentGame.CurrentRound.Tricks, newTrick)
	} else {
		// Add to existing trick
		playedCard := PlayedCard{
			PlayerID: playerID,
			Card:     card,
		}
		// Find the current trick in the slice and update it
		for i := range ge.CurrentGame.CurrentRound.Tricks {
			if ge.CurrentGame.CurrentRound.Tricks[i].TrickNumber == currentTrick.TrickNumber {
				ge.CurrentGame.CurrentRound.Tricks[i].PlayedCards = append(ge.CurrentGame.CurrentRound.Tricks[i].PlayedCards, playedCard)
				break
			}
		}
	}
	
	// Check if the trick is complete (4 cards played)
	completedTrick := ge.getCurrentIncompleteTrick()
	if completedTrick != nil && len(completedTrick.PlayedCards) == 4 {
		// Determine trick winner
		winnerID, _ := ge.determineTrickWinner(*completedTrick, ge.CurrentGame.CurrentRound.TrumpSuit)
		
		// Update the completed trick with winner information
		for i := range ge.CurrentGame.CurrentRound.Tricks {
			if ge.CurrentGame.CurrentRound.Tricks[i].TrickNumber == completedTrick.TrickNumber {
				ge.CurrentGame.CurrentRound.Tricks[i].WinnerID = winnerID
				// Calculate points for the trick
				points := ge.calculateTrickPoints(ge.CurrentGame.CurrentRound.Tricks[i].PlayedCards, ge.CurrentGame.CurrentRound.TrumpSuit)
				ge.CurrentGame.CurrentRound.Tricks[i].Points = points
				
				// Add points to the winning team
				for _, p := range ge.CurrentGame.Players {
					if p.UserID == winnerID {
						if p.Team == 1 {
							ge.CurrentGame.Team1Score += points
						} else {
							ge.CurrentGame.Team2Score += points
						}
						break
					}
				}
				break
			}
		}
	}
	
	return nil
}

// validateCardPlay checks if a card play is valid according to game rules
func (ge *GameEngine) validateCardPlay(card models.Card, player *GameStatePlayer, round *RoundState) error {
	currentTrick := ge.getCurrentIncompleteTrick()
	if currentTrick == nil || len(currentTrick.PlayedCards) == 0 {
		// Leading player can play any card
		return nil
	}
	
	// Get the lead card to determine required suit
	leadCard := currentTrick.PlayedCards[0].Card
	trumpSuit := round.TrumpSuit
	
	// If player has cards in the lead suit, they must follow suit
	// (unless lead suit was trump, in which case trump rules apply)
	if leadCard.Suit != trumpSuit {  // Only enforce following suit if lead wasn't trump
		hasLeadSuit := false
		for _, handCard := range player.Hand {
			if handCard.Suit == leadCard.Suit && handCard.Suit != trumpSuit {
				hasLeadSuit = true
				break
			}
		}
		
		if hasLeadSuit && card.Suit != leadCard.Suit {
			return errors.New("must follow suit")
		}
	}
	
	return nil
}

// determineTrickWinner determines which player wins the current trick
func (ge *GameEngine) determineTrickWinner(trick TrickState, trumpSuit string) (uint, models.Card) {
	if len(trick.PlayedCards) == 0 {
		return 0, models.Card{}
	}

	// Check if there are trumps in the trick
	hasTrumps := false
	for _, playedCard := range trick.PlayedCards {
		if playedCard.Card.Suit == trumpSuit {
			hasTrumps = true
			break
		}
	}

	if hasTrumps {
		// If there are trumps, the highest trump wins
		winnerID := uint(0)
		winCard := models.Card{}
		maxValue := -1
		
		for _, playedCard := range trick.PlayedCards {
			if playedCard.Card.Suit == trumpSuit {
				cardValue := ge.getCardValue(playedCard.Card.Rank, playedCard.Card.Suit, trumpSuit)
				if cardValue > maxValue {
					maxValue = cardValue
					winCard = playedCard.Card
					winnerID = playedCard.PlayerID
				}
			}
		}
		
		if winnerID != 0 {
			return winnerID, winCard
		}
	}
	
	// No trumps or no trump cards won - follow suit
	leadCard := trick.PlayedCards[0].Card
	leadSuit := leadCard.Suit
	winCard := leadCard
	winnerID := trick.PlayedCards[0].PlayerID
	maxValue := ge.getCardValue(leadCard.Rank, leadCard.Suit, trumpSuit)
	
	for _, playedCard := range trick.PlayedCards {
		if playedCard.Card.Suit == leadSuit { // Must follow suit
			cardValue := ge.getCardValue(playedCard.Card.Rank, playedCard.Card.Suit, trumpSuit)
			if cardValue > maxValue {
				maxValue = cardValue
				winCard = playedCard.Card
				winnerID = playedCard.PlayerID
			}
		}
	}
	
	return winnerID, winCard
}

// calculateTrickPoints calculates the total points accumulated in a trick
func (ge *GameEngine) calculateTrickPoints(playedCards []PlayedCard, trumpSuit string) int {
	totalPoints := 0
	for _, playedCard := range playedCards {
		pointValue := ge.getCardValue(playedCard.Card.Rank, playedCard.Card.Suit, trumpSuit)
		totalPoints += pointValue
	}
	return totalPoints
}

// getCardValue returns the value of a card based on game rules and trump
func (ge *GameEngine) getCardValue(rank, suit, trumpSuit string) int {
	// Standard non-trump values
	standardValues := map[string]int{
		"7": 0,
		"8": 0, 
		"9": 0,
		"10": 10,
		"J": 2,
		"Q": 3,
		"K": 4,
		"A": 11,
	}
	
	// Trump values (for coinche - different from belote)
	trumpValues := map[string]int{
		"7": 0,
		"8": 0,
		"9": 14, // 9 becomes stronger in trump in coinche
		"10": 10,
		"J": 20, // Jack becomes strongest in trump in coinche
		"Q": 3,
		"K": 4,
		"A": 11,
	}
	
	if suit == trumpSuit {
		return trumpValues[rank]
	}
	
	return standardValues[rank]
}

// getCurrentIncompleteTrick returns the current trick if it is incomplete
func (ge *GameEngine) getCurrentIncompleteTrick() *TrickState {
	if len(ge.CurrentGame.CurrentRound.Tricks) == 0 {
		return nil
	}
	
	lastIndex := len(ge.CurrentGame.CurrentRound.Tricks) - 1
	lastTrick := &ge.CurrentGame.CurrentRound.Tricks[lastIndex]
	
	if len(lastTrick.PlayedCards) < 4 {
		return lastTrick
	}
	
	return nil // Last trick is complete
}

// DealCards distributes cards to all players
func (ge *GameEngine) DealCards() error {
	if ge.CurrentGame.CurrentRound == nil {
		return errors.New("no active round")
	}
	
	// Create deck
	deck := ge.createDeck()
	
	// Shuffle deck
	ge.shuffleDeck(deck)
	
	// Distribute cards according to pattern
	pattern := "3-2-3" // Default pattern
	cardIndex := 0
	
	switch pattern {
	case "3-2-3":
		cardIndex = ge.dealCards323(deck, cardIndex)
	case "2-3-3":
		cardIndex = ge.dealCards233(deck, cardIndex)
	case "3-3-2":
		cardIndex = ge.dealCards332(deck, cardIndex)
	default:
		cardIndex = ge.dealCards323(deck, cardIndex) // Default to 3-2-3
	}
	
	return nil
}

// createDeck creates a standard 32-card belote/coinche deck
func (ge *GameEngine) createDeck() []models.Card {
	suits := []string{"hearts", "diamonds", "clubs", "spades"}
	ranks := []string{"7", "8", "9", "10", "J", "Q", "K", "A"}
	
	var deck []models.Card
	for _, suit := range suits {
		for _, rank := range ranks {
			deck = append(deck, models.Card{
				Suit:  suit,
				Rank:  rank,
				Value: ge.getCardValue(rank, suit, ""), // Non-trump value initially
			})
		}
	}
	
	return deck
}

// shuffleDeck shuffles the deck using Fisher-Yates algorithm
func (ge *GameEngine) shuffleDeck(deck []models.Card) {
	rand.Seed(time.Now().UnixNano())
	for i := len(deck) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
}

// dealCards323 distributes cards in 3-2-3 pattern
func (ge *GameEngine) dealCards323(deck []models.Card, startIdx int) int {
	cardIndex := startIdx
	
	// Deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	// Deal 2 cards to each player
	for i := 0; i < 2; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	// Deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	return cardIndex
}

// dealCards233 distributes cards in 2-3-3 pattern
func (ge *GameEngine) dealCards233(deck []models.Card, startIdx int) int {
	cardIndex := startIdx
	
	// Deal 2 cards to each player
	for i := 0; i < 2; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	// Deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	// Deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	return cardIndex
}

// dealCards332 distributes cards in 3-3-2 pattern
func (ge *GameEngine) dealCards332(deck []models.Card, startIdx int) int {
	cardIndex := startIdx
	
	// Deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	// Deal 3 cards to each player
	for i := 0; i < 3; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	// Deal 2 cards to each player
	for i := 0; i < 2; i++ {
		for j := range ge.CurrentGame.Players {
			if cardIndex < len(deck) {
				ge.CurrentGame.Players[j].Hand = append(ge.CurrentGame.Players[j].Hand, deck[cardIndex])
				cardIndex++
			}
		}
	}
	
	return cardIndex
}


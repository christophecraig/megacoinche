package models

import (
	"time"
)

// Game represents a game session
type Game struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	GameType    string    `json:"game_type" gorm:"not null"` // "belote", "coinche", etc.
	Status      string    `json:"status" gorm:"not null"`   // "waiting", "in_progress", "completed"
	MaxPlayers  int       `json:"max_players" gorm:"default:4"`
	MinPlayers  int       `json:"min_players" gorm:"default:4"`
	Password    string    `json:"-" gorm:"default:''"`         // For private games
	CreatedAt   time.Time `json:"created_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
	
	// Game-specific settings
	Settings    GameSettings `json:"settings" gorm:"serializer:json"`
	HostID      uint        `json:"host_id" gorm:"not null"`
	
	// Relationships
	Players     []GamePlayer `json:"-" gorm:"foreignKey:GameID"`
	Rounds      []Round      `json:"-" gorm:"foreignKey:GameID"`
	ChatHistory []GameChat   `json:"-" gorm:"foreignKey:GameID"`
}

// GameSettings contains game-specific configuration
type GameSettings struct {
	TargetScore           int    `json:"target_score" default:"501"`
	DistributionPattern   string `json:"distribution_pattern" default:"3-2-3"` // "3-2-3", "2-3-3", "3-3-2"
	AllowCoincheInBelote  bool   `json:"allow_coinche_in_belote" default:"false"`
	AllowAnnouncements    bool   `json:"allow_announcements" default:"true"`
	TiebreakRule          string `json:"tiebreak_rule" default:"defender_wins"` // "defender_wins", "points_deferred"
	TiebreakMode          string `json:"tiebreak_mode" default:"highest_score"` // "highest_score", "extra_round"
	CoinchePointsMode     string `json:"coinche_points_mode" default:"contract_only"` // "contract_only", "cumulative"
	OpenHands             bool   `json:"open_hands" default:"false"`
	FalseAnnouncementPenalty int `json:"false_announcement_penalty" default:"50"`
	ReconnectionTimeout   int    `json:"reconnection_timeout" default:"120"` // seconds
}

// GamePlayer represents a player in a specific game
type GamePlayer struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	GameID     uint      `json:"game_id" gorm:"not null"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	SeatNumber int       `json:"seat_number"` // 1-4 representing N, E, S, W
	IsBot      bool      `json:"is_bot"`
	IsReady    bool      `json:"is_ready"`
	Team       int       `json:"team"` // 1 or 2 (North/South vs East/West)
	JoinedAt   time.Time `json:"joined_at"`
	
	// Game state tracking
	Hand       []Card     `json:"-" gorm:"type:text;serializer:json"` // Player's current hand
	Score      int       `json:"score"`
	Belote     string    `json:"belote" gorm:"default:''"` // Belote announcements stored as JSON string: "[\"hearts\", \"spades\"]"
	Announcements string `json:"announcements" gorm:"default:''"` // Stored as JSON string
	
	// Relationships
	User       User       `json:"user" gorm:"foreignKey:UserID"`
}

// Card represents a playing card
type Card struct {
	Suit  string `json:"suit"`  // "hearts", "diamonds", "clubs", "spades"
	Rank  string `json:"rank"`  // "7", "8", "9", "10", "J", "Q", "K", "A"
	Value int    `json:"value"` // For game logic
}

// Round represents a single round of play (8 tricks in belote/coinche)
type Round struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	GameID    uint      `json:"game_id" gorm:"not null"`
	RoundNumber int     `json:"round_number"`
	Status    string    `json:"status"` // "trump_selection", "bidding", "play", "completed"
	TrumpSuit string    `json:"trump_suit,omitempty"`
	Declarer  uint      `json:"declarer,omitempty"` // Player ID of the declarer
	Contract  int       `json:"contract,omitempty"` // Contract value (e.g., 80, 90, etc.)
	IsCoinche *bool     `json:"is_coinche,omitempty"` // nil=not coinche, true=surcoinche, false=coinche
	Tricks    []Trick   `json:"-" gorm:"foreignKey:RoundID;serializer:json"`
	
	CurrentTrickID *uint  `json:"current_trick_id,omitempty"`
}

// Trick represents a single trick with 4 cards
type Trick struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	RoundID   uint      `json:"round_id" gorm:"not null"`
	TrickNumber int     `json:"trick_number"`
	WinnerID  uint      `json:"winner_id"` // Player who won the trick
	LeadPlayer uint     `json:"lead_player"` // Player who led the trick
	PlayedCards []Card  `json:"played_cards" gorm:"serializer:json"`
	CreatedAt time.Time `json:"created_at"`
}

// GameChat represents chat messages in a game
type GameChat struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	GameID    uint      `json:"game_id" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	
	// Relationships
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

// GameHistory represents a completed game for historical tracking
type GameHistory struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	GameID    uint      `json:"game_id" gorm:"not null"`
	GameType  string    `json:"game_type"`
	WinnerTeam int      `json:"winner_team"` // 1 or 2
	ScoreTeam1 int     `json:"score_team1"`
	ScoreTeam2 int     `json:"score_team2"`
	Duration  int       `json:"duration"` // in seconds
	CreatedAt time.Time `json:"created_at"`
	
	// Relationships
	Players   []GameHistoryPlayer `json:"players" gorm:"foreignKey:GameHistoryID"`
}

// GameHistoryPlayer stores player stats for a completed game
type GameHistoryPlayer struct {
	ID             uint    `json:"id" gorm:"primaryKey"`
	GameHistoryID  uint    `json:"game_history_id" gorm:"not null"`
	UserID         uint    `json:"user_id" gorm:"not null"`
	SeatNumber     int     `json:"seat_number"`
	Team           int     `json:"team"`
	FinalScore     int     `json:"final_score"`
	PointsMade     int     `json:"points_made"`
	PointsContract int     `json:"points_contract,omitempty"`
	WasDeclarer    bool    `json:"was_declarer"`
	WasCoinched    bool    `json:"was_coinched"`
	BelotePoints   int     `json:"belote_points"`
	AnnouncementPoints int `json:"announcement_points"`
	TricksWon      int     `json:"tricks_won"`
}

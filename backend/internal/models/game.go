package models

import (
	"time"
)

type Card struct {
	Suit  string `json:"suit"`
	Rank  string `json:"rank"`
	Value int    `json:"value"`
}

type PlayedCard struct {
	PlayerID uint `json:"player_id"`
	Card     Card `json:"card"`
	IsWinner bool `json:"is_winner"`
}

type Game struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	GameType    string    `json:"game_type" gorm:"not null"`
	Status      string    `json:"status" gorm:"not null"`
	MaxPlayers  int       `json:"max_players" gorm:"default:4"`
	MinPlayers  int       `json:"min_players" gorm:"default:4"`
	Password    string    `json:"-" gorm:"default:"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	StartedAt   *time.Time `json:"started_at,omitempty"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
	Settings    GameSettings `json:"settings" gorm:"serializer:json"`
	HostID      uint        `json:"host_id" gorm:"not null"`
	Players     []GamePlayer `json:"-" gorm:"foreignKey:GameID"`
	Rounds      []Round      `json:"-" gorm:"foreignKey:GameID"`
	ChatHistory []GameChat   `json:"-" gorm:"foreignKey:GameID"`
}

type GameSettings struct {
	TargetScore           int    `json:"target_score" default:"501"`
	DistributionPattern   string `json:"distribution_pattern" default:"3-2-3"`
	AllowCoincheInBelote  bool   `json:"allow_coinche_in_belote" default:"false"`
	AllowAnnouncements    bool   `json:"allow_announcements" default:"true"`
	TiebreakRule          string `json:"tiebreak_rule" default:"defender_wins"`
	TiebreakMode          string `json:"tiebreak_mode" default:"highest_score"`
	CoinchePointsMode     string `json:"coinche_points_mode" default:"contract_only"`
	OpenHands             bool   `json:"open_hands" default:"false"`
	FalseAnnouncementPenalty int `json:"false_announcement_penalty" default:"50"`
	ReconnectionTimeout   int    `json:"reconnection_timeout" default:"120"`
}

type GamePlayer struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	GameID     uint      `json:"game_id" gorm:"not null"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	SeatNumber int       `json:"seat_number"`
	IsBot      bool      `json:"is_bot"`
	IsReady    bool      `json:"is_ready"`
	Team       int       `json:"team"`
	JoinedAt   time.Time `json:"joined_at"`
	Hand       []Card     `json:"-" gorm:"type:text;serializer:json"`
	Score      int       `json:"score"`
	Belote     string    `json:"belote" gorm:"default:"`
	Announcements string `json:"announcements" gorm:"default:"`
	User       User       `json:"user" gorm:"foreignKey:UserID"`
}

type Round struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	GameID    uint      `json:"game_id" gorm:"not null"`
	RoundNumber int     `json:"round_number"`
	Status    string    `json:"status"`
	TrumpSuit string    `json:"trump_suit,omitempty"`
	Declarer  uint      `json:"declarer,omitempty"`
	Contract  int       `json:"contract,omitempty"`
	IsCoinche *bool     `json:"is_coinche,omitempty"`
	Tricks    []Trick   `json:"-" gorm:"foreignKey:RoundID;serializer:json"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CurrentTrickID *uint  `json:"current_trick_id,omitempty"`
}

type Trick struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	RoundID     uint         `json:"round_id" gorm:"not null"`
	TrickNumber int          `json:"trick_number"`
	WinnerID    uint         `json:"winner_id"`
	LeadPlayerID uint        `json:"lead_player_id"`
	LeadPlayer  uint         `json:"lead_player"`
	PlayedCards []PlayedCard `json:"played_cards" gorm:"serializer:json"`
	CreatedAt   time.Time    `json:"created_at"`
}

type GameChat struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	GameID    uint      `json:"game_id" gorm:"not null"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
}

type GameHistory struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	GameID    uint      `json:"game_id" gorm:"not null"`
	GameType  string    `json:"game_type"`
	WinnerTeam int      `json:"winner_team"`
	ScoreTeam1 int     `json:"score_team1"`
	ScoreTeam2 int     `json:"score_team2"`
	Duration  int       `json:"duration"`
	CreatedAt time.Time `json:"created_at"`
	Players   []GameHistoryPlayer `json:"players" gorm:"foreignKey:GameHistoryID"`
}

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

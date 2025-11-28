package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

// NullString is a wrapper around sql.NullString that serializes to JSON properly
type NullString struct {
	sql.NullString
}

func (ns NullString) MarshalJSON() ([]byte, error) {
	if ns.Valid {
		return json.Marshal(ns.String)
	}
	return []byte("null"), nil
}

func (ns *NullString) UnmarshalJSON(data []byte) error {
	var s *string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s != nil {
		ns.Valid = true
		ns.String = *s
	} else {
		ns.Valid = false
	}
	return nil
}

// NullTime is a wrapper around sql.NullTime that serializes to JSON properly
type NullTime struct {
	sql.NullTime
}

func (nt NullTime) MarshalJSON() ([]byte, error) {
	if nt.Valid {
		return json.Marshal(nt.Time)
	}
	return []byte("null"), nil
}

func (nt *NullTime) UnmarshalJSON(data []byte) error {
	var t *time.Time
	if err := json.Unmarshal(data, &t); err != nil {
		return err
	}
	if t != nil {
		nt.Valid = true
		nt.Time = *t
	} else {
		nt.Valid = false
	}
	return nil
}

// Event represents a robot combat tournament event
type Event struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Venue       string    `json:"venue"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	LogoURL     string    `json:"logo_url"`
	Status      string    `json:"status"` // draft, active, completed
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WeightClass represents a weight class/category in an event
type WeightClass struct {
	ID          string    `json:"id"`
	EventID     string    `json:"event_id"`
	Name        string    `json:"name"`
	MinWeight   float64   `json:"min_weight"`
	MaxWeight   float64   `json:"max_weight"`
	Unit        string    `json:"unit"`       // lbs, kg
	MatchTime   int       `json:"match_time"` // seconds
	Description string    `json:"description"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

// Team represents a team of builders
type Team struct {
	ID        string    `json:"id"`
	EventID   string    `json:"event_id"`
	Name      string    `json:"name"`
	Contact   string    `json:"contact"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
}

// Bot represents a robot competitor
type Bot struct {
	ID            string    `json:"id"`
	EventID       string    `json:"event_id"`
	TeamID        string    `json:"team_id"`
	WeightClassID string    `json:"weight_class_id"`
	Name          string    `json:"name"`
	WeaponType    string    `json:"weapon_type"`
	ImageURL      string    `json:"image_url"`
	Wins          int       `json:"wins"`
	Losses        int       `json:"losses"`
	Seed          int       `json:"seed"`
	Notes         string    `json:"notes"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// BotWithDetails includes related data
type BotWithDetails struct {
	Bot
	TeamName        string   `json:"team_name"`
	WeightClassName string   `json:"weight_class_name"`
	CheckInStatus   *CheckIn `json:"check_in_status,omitempty"`
}

// CheckIn represents the safety check status for a bot
type CheckIn struct {
	ID              string    `json:"id"`
	BotID           string    `json:"bot_id"`
	WeaponLock      bool      `json:"weapon_lock"`
	FailsafeTest    bool      `json:"failsafe_test"`
	LinkTest        bool      `json:"link_test"`
	WeightOK        bool      `json:"weight_ok"`
	ActualWeight    float64   `json:"actual_weight"`
	ComplianceNotes string    `json:"compliance_notes"`
	IsEligible      bool      `json:"is_eligible"`
	CheckedInBy     string    `json:"checked_in_by"`
	CheckedInAt     NullTime  `json:"checked_in_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Bracket represents a tournament bracket
type Bracket struct {
	ID            string    `json:"id"`
	EventID       string    `json:"event_id"`
	WeightClassID string    `json:"weight_class_id"`
	Name          string    `json:"name"`
	Type          string    `json:"type"`           // single_elimination, double_elimination, round_robin
	Status        string    `json:"status"`         // draft, active, locked, completed
	SeedingMethod string    `json:"seeding_method"` // manual, random, by_record
	IsLocked      bool      `json:"is_locked"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// BracketEntry represents a bot's position in a bracket
type BracketEntry struct {
	ID           string    `json:"id"`
	BracketID    string    `json:"bracket_id"`
	BotID        string    `json:"bot_id"`
	Seed         int       `json:"seed"`
	Position     int       `json:"position"`
	IsEliminated bool      `json:"is_eliminated"`
	LossBracket  bool      `json:"loss_bracket"` // for double elimination
	CreatedAt    time.Time `json:"created_at"`
}

// Match represents a single match between two bots
type Match struct {
	ID              string     `json:"id"`
	BracketID       string     `json:"bracket_id"`
	WeightClassID   string     `json:"weight_class_id"`
	EventID         string     `json:"event_id"`
	Round           int        `json:"round"`
	MatchNumber     int        `json:"match_number"`
	Bot1ID          NullString `json:"bot1_id"`
	Bot2ID          NullString `json:"bot2_id"`
	WinnerID        NullString `json:"winner_id"`
	LoserID         NullString `json:"loser_id"`
	Outcome         string     `json:"outcome"` // ko, tapout, split_decision, unanimous_decision, forfeit
	Bot1Score       int        `json:"bot1_score"`
	Bot2Score       int        `json:"bot2_score"`
	Status          string     `json:"status"` // pending, queued, on_deck, in_progress, completed, cancelled
	TimerSeconds    int        `json:"timer_seconds"`
	TimerRemaining  int        `json:"timer_remaining"`
	IsLossBracket   bool       `json:"is_loss_bracket"`
	NextMatchID     NullString `json:"next_match_id"`
	NextMatchSlot   int        `json:"next_match_slot"`    // 1 or 2
	LossNextMatchID NullString `json:"loss_next_match_id"` // for double elimination
	FightNotes      string     `json:"fight_notes"`
	ScheduledTime   NullTime   `json:"scheduled_time"`
	StartedAt       NullTime   `json:"started_at"`
	CompletedAt     NullTime   `json:"completed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// MatchWithDetails includes related bot names
type MatchWithDetails struct {
	Match
	Bot1Name        string `json:"bot1_name"`
	Bot2Name        string `json:"bot2_name"`
	WinnerName      string `json:"winner_name"`
	WeightClassName string `json:"weight_class_name"`
	BracketName     string `json:"bracket_name"`
}

// JudgeScore represents a single judge's score for a match
type JudgeScore struct {
	ID             string    `json:"id"`
	MatchID        string    `json:"match_id"`
	JudgeID        string    `json:"judge_id"`
	JudgeName      string    `json:"judge_name"`
	Bot1Aggression int       `json:"bot1_aggression"`
	Bot1Control    int       `json:"bot1_control"`
	Bot1Damage     int       `json:"bot1_damage"`
	Bot2Aggression int       `json:"bot2_aggression"`
	Bot2Control    int       `json:"bot2_control"`
	Bot2Damage     int       `json:"bot2_damage"`
	Bot1Total      int       `json:"bot1_total"`
	Bot2Total      int       `json:"bot2_total"`
	SubmittedAt    time.Time `json:"submitted_at"`
}

// Judge represents a judge account
type Judge struct {
	ID        string    `json:"id"`
	EventID   string    `json:"event_id"`
	Name      string    `json:"name"`
	Pin       string    `json:"pin"` // Simple 4-digit PIN for login
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// ScheduleItem represents an item in the fight schedule
type ScheduleItem struct {
	ID            string    `json:"id"`
	EventID       string    `json:"event_id"`
	MatchID       string    `json:"match_id"`
	SortOrder     int       `json:"sort_order"`
	Status        string    `json:"status"` // queued, on_deck, in_progress, completed, skipped
	EstimatedTime NullTime  `json:"estimated_time"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ScheduleItemWithDetails includes match info
type ScheduleItemWithDetails struct {
	ScheduleItem
	Match MatchWithDetails `json:"match"`
}

// LiveMatchState represents the current state for overlay
type LiveMatchState struct {
	MatchID         string `json:"match_id"`
	EventName       string `json:"event_name"`
	EventLogo       string `json:"event_logo"`
	WeightClassName string `json:"weight_class_name"`
	Bot1Name        string `json:"bot1_name"`
	Bot2Name        string `json:"bot2_name"`
	Bot1Wins        int    `json:"bot1_wins"`
	Bot1Losses      int    `json:"bot1_losses"`
	Bot2Wins        int    `json:"bot2_wins"`
	Bot2Losses      int    `json:"bot2_losses"`
	TimerSeconds    int    `json:"timer_seconds"`
	TimerRemaining  int    `json:"timer_remaining"`
	TimerRunning    bool   `json:"timer_running"`
	Status          string `json:"status"`
	WinnerName      string `json:"winner_name"`
	Outcome         string `json:"outcome"`
	FightNotes      string `json:"fight_notes"`
	ReplayMode      bool   `json:"replay_mode"`
}

// SponsorLogo for audience display
type SponsorLogo struct {
	ID        string    `json:"id"`
	EventID   string    `json:"event_id"`
	Name      string    `json:"name"`
	ImageURL  string    `json:"image_url"`
	SortOrder int       `json:"sort_order"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

// Import models for CSV import
type CSVBotImport struct {
	TeamName    string `json:"team_name"`
	BotName     string `json:"bot_name"`
	WeightClass string `json:"weight_class"`
	WeaponType  string `json:"weapon_type"`
	ContactName string `json:"contact_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
}

// WebSocket message types
type WSMessage struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

const (
	// WebSocket message types
	WSTypeMatchUpdate    = "match_update"
	WSTypeTimerUpdate    = "timer_update"
	WSTypeBracketUpdate  = "bracket_update"
	WSTypeScheduleUpdate = "schedule_update"
	WSTypeScoreUpdate    = "score_update"
	WSTypeCheckInUpdate  = "checkin_update"
	WSTypeEventUpdate    = "event_update"
	WSTypeLiveState      = "live_state"

	// Match statuses
	MatchStatusPending    = "pending"
	MatchStatusQueued     = "queued"
	MatchStatusOnDeck     = "on_deck"
	MatchStatusInProgress = "in_progress"
	MatchStatusCompleted  = "completed"
	MatchStatusCancelled  = "cancelled"

	// Match outcomes
	OutcomeKO                = "ko"
	OutcomeTapout            = "tapout"
	OutcomeSplitDecision     = "split_decision"
	OutcomeUnanimousDecision = "unanimous_decision"
	OutcomeForfeit           = "forfeit"

	// Bracket types
	BracketTypeSingleElim = "single_elimination"
	BracketTypeDoubleElim = "double_elimination"
	BracketTypeRoundRobin = "round_robin"

	// Event statuses
	EventStatusDraft     = "draft"
	EventStatusActive    = "active"
	EventStatusCompleted = "completed"
)

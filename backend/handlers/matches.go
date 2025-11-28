package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"boxwatch/database"
	"boxwatch/logging"
	"boxwatch/models"

	"github.com/gorilla/mux"
)

// Match state management
var (
	activeMatchState *models.LiveMatchState
	timerRunning     bool
	timerMutex       sync.Mutex
	timerStop        chan bool
)

func init() {
	timerStop = make(chan bool, 1)
}

// Match Handlers

func GetMatches(w http.ResponseWriter, r *http.Request) {
	bracketID := r.URL.Query().Get("bracket_id")
	eventID := r.URL.Query().Get("event_id")
	status := r.URL.Query().Get("status")

	query := `
		SELECT m.id, m.bracket_id, m.weight_class_id, m.event_id, m.round, m.match_number,
			   m.bot1_id, m.bot2_id, m.winner_id, m.loser_id, m.outcome, m.bot1_score, m.bot2_score,
			   m.status, m.timer_seconds, m.timer_remaining, m.is_loss_bracket,
			   m.next_match_id, m.next_match_slot, m.loss_next_match_id,
			   m.fight_notes, m.scheduled_time, m.started_at, m.completed_at, m.created_at, m.updated_at,
			   COALESCE(b1.name, '') as bot1_name, COALESCE(b2.name, '') as bot2_name,
			   COALESCE(bw.name, '') as winner_name, COALESCE(wc.name, '') as weight_class_name,
			   COALESCE(br.name, '') as bracket_name
		FROM matches m
		LEFT JOIN bots b1 ON m.bot1_id = b1.id
		LEFT JOIN bots b2 ON m.bot2_id = b2.id
		LEFT JOIN bots bw ON m.winner_id = bw.id
		LEFT JOIN weight_classes wc ON m.weight_class_id = wc.id
		LEFT JOIN brackets br ON m.bracket_id = br.id
		WHERE 1=1
	`

	var args []interface{}

	if bracketID != "" {
		query += " AND m.bracket_id = ?"
		args = append(args, bracketID)
	}
	if eventID != "" {
		query += " AND m.event_id = ?"
		args = append(args, eventID)
	}
	if status != "" {
		query += " AND m.status = ?"
		args = append(args, status)
	}

	query += " ORDER BY m.round, m.match_number"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var matches []models.MatchWithDetails
	for rows.Next() {
		var m models.MatchWithDetails
		err := rows.Scan(
			&m.ID, &m.BracketID, &m.WeightClassID, &m.EventID, &m.Round, &m.MatchNumber,
			&m.Bot1ID, &m.Bot2ID, &m.WinnerID, &m.LoserID, &m.Outcome, &m.Bot1Score, &m.Bot2Score,
			&m.Status, &m.TimerSeconds, &m.TimerRemaining, &m.IsLossBracket,
			&m.NextMatchID, &m.NextMatchSlot, &m.LossNextMatchID,
			&m.FightNotes, &m.ScheduledTime, &m.StartedAt, &m.CompletedAt, &m.CreatedAt, &m.UpdatedAt,
			&m.Bot1Name, &m.Bot2Name, &m.WinnerName, &m.WeightClassName, &m.BracketName,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		matches = append(matches, m)
	}

	if matches == nil {
		matches = []models.MatchWithDetails{}
	}

	json.NewEncoder(w).Encode(matches)
}

func GetMatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var m models.MatchWithDetails
	err := database.DB.QueryRow(`
		SELECT m.id, m.bracket_id, m.weight_class_id, m.event_id, m.round, m.match_number,
			   m.bot1_id, m.bot2_id, m.winner_id, m.loser_id, m.outcome, m.bot1_score, m.bot2_score,
			   m.status, m.timer_seconds, m.timer_remaining, m.is_loss_bracket,
			   m.next_match_id, m.next_match_slot, m.loss_next_match_id,
			   m.fight_notes, m.scheduled_time, m.started_at, m.completed_at, m.created_at, m.updated_at,
			   COALESCE(b1.name, '') as bot1_name, COALESCE(b2.name, '') as bot2_name,
			   COALESCE(bw.name, '') as winner_name, COALESCE(wc.name, '') as weight_class_name,
			   COALESCE(br.name, '') as bracket_name
		FROM matches m
		LEFT JOIN bots b1 ON m.bot1_id = b1.id
		LEFT JOIN bots b2 ON m.bot2_id = b2.id
		LEFT JOIN bots bw ON m.winner_id = bw.id
		LEFT JOIN weight_classes wc ON m.weight_class_id = wc.id
		LEFT JOIN brackets br ON m.bracket_id = br.id
		WHERE m.id = ?
	`, id).Scan(
		&m.ID, &m.BracketID, &m.WeightClassID, &m.EventID, &m.Round, &m.MatchNumber,
		&m.Bot1ID, &m.Bot2ID, &m.WinnerID, &m.LoserID, &m.Outcome, &m.Bot1Score, &m.Bot2Score,
		&m.Status, &m.TimerSeconds, &m.TimerRemaining, &m.IsLossBracket,
		&m.NextMatchID, &m.NextMatchSlot, &m.LossNextMatchID,
		&m.FightNotes, &m.ScheduledTime, &m.StartedAt, &m.CompletedAt, &m.CreatedAt, &m.UpdatedAt,
		&m.Bot1Name, &m.Bot2Name, &m.WinnerName, &m.WeightClassName, &m.BracketName,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Match not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(m)
}

func UpdateMatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var m models.Match
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	m.UpdatedAt = time.Now()

	_, err := database.DB.Exec(`
		UPDATE matches SET bot1_id = ?, bot2_id = ?, winner_id = ?, loser_id = ?, outcome = ?,
						   bot1_score = ?, bot2_score = ?, status = ?, timer_remaining = ?,
						   fight_notes = ?, updated_at = ?
		WHERE id = ?
	`, m.Bot1ID, m.Bot2ID, m.WinnerID, m.LoserID, m.Outcome,
		m.Bot1Score, m.Bot2Score, m.Status, m.TimerRemaining,
		m.FightNotes, m.UpdatedAt, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Broadcast update
	broadcastMatchState(id)

	m.ID = id
	json.NewEncoder(w).Encode(m)
}

// Match Control

type MatchControlRequest struct {
	Action     string `json:"action"` // start, stop, reset, set_winner, set_outcome
	WinnerID   string `json:"winner_id,omitempty"`
	Outcome    string `json:"outcome,omitempty"`
	FightNotes string `json:"fight_notes,omitempty"`
	ReplayMode bool   `json:"replay_mode,omitempty"`
}

func MatchControl(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req MatchControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logging.Error("MatchControl decode error: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	logging.Event("MATCH_CONTROL", "match", id, "action=%s winner=%s outcome=%s", req.Action, req.WinnerID, req.Outcome)

	switch req.Action {
	case "start":
		logging.Info("Starting timer for match %s", id)
		startTimer(id)
	case "stop":
		logging.Info("Stopping timer for match %s", id)
		stopTimer()
	case "reset":
		logging.Info("Resetting timer for match %s", id)
		resetTimer(id)
	case "set_winner":
		logging.Info("Setting winner for match %s: winner=%s outcome=%s", id, req.WinnerID, req.Outcome)
		setMatchWinner(id, req.WinnerID, req.Outcome)
	case "set_outcome":
		logging.Info("Setting outcome for match %s: %s", id, req.Outcome)
		setMatchOutcome(id, req.Outcome, req.FightNotes)
	case "replay_mode":
		logging.Info("Setting replay mode for match %s: %v", id, req.ReplayMode)
		setReplayMode(id, req.ReplayMode)
	default:
		logging.Warn("Unknown match control action: %s", req.Action)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func startTimer(matchID string) {
	timerMutex.Lock()
	if timerRunning {
		logging.Warn("Timer already running, ignoring start request for match %s", matchID)
		timerMutex.Unlock()
		return
	}

	// Update match status
	_, err := database.DB.Exec("UPDATE matches SET status = ?, started_at = ? WHERE id = ?",
		models.MatchStatusInProgress, time.Now(), matchID)
	if err != nil {
		logging.Error("Failed to update match status: %v", err)
	}

	timerRunning = true
	timerMutex.Unlock()

	logging.Success("Timer started for match %s", matchID)

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-timerStop:
				logging.Debug("Timer stop signal received for match %s", matchID)
				return
			case <-ticker.C:
				timerMutex.Lock()
				if !timerRunning {
					timerMutex.Unlock()
					return
				}

				// Decrement timer
				var remaining int
				database.DB.QueryRow("SELECT timer_remaining FROM matches WHERE id = ?", matchID).Scan(&remaining)

				if remaining > 0 {
					remaining--
					database.DB.Exec("UPDATE matches SET timer_remaining = ? WHERE id = ?", remaining, matchID)
					timerMutex.Unlock()
					broadcastMatchState(matchID)
				} else {
					timerRunning = false
					database.DB.Exec("UPDATE matches SET status = ? WHERE id = ?", models.MatchStatusCompleted, matchID)
					timerMutex.Unlock()
					logging.Success("Timer completed for match %s", matchID)
					broadcastMatchState(matchID)
					return
				}
			}
		}
	}()

	broadcastMatchState(matchID)
}

func stopTimer() {
	timerMutex.Lock()
	defer timerMutex.Unlock()

	if timerRunning {
		timerRunning = false
		select {
		case timerStop <- true:
			logging.Debug("Timer stop signal sent")
		default:
			logging.Debug("Timer stop channel full")
		}
	}
}

func resetTimer(matchID string) {
	stopTimer()

	var timerSeconds int
	database.DB.QueryRow("SELECT timer_seconds FROM matches WHERE id = ?", matchID).Scan(&timerSeconds)
	database.DB.Exec("UPDATE matches SET timer_remaining = ?, status = ? WHERE id = ?",
		timerSeconds, models.MatchStatusPending, matchID)

	logging.Debug("Timer reset for match %s to %d seconds", matchID, timerSeconds)
	broadcastMatchState(matchID)
}

func setMatchWinner(matchID, winnerID, outcome string) {
	stopTimer()

	// Get match details
	var bot1ID, bot2ID sql.NullString
	database.DB.QueryRow("SELECT bot1_id, bot2_id FROM matches WHERE id = ?", matchID).Scan(&bot1ID, &bot2ID)

	var loserID string
	if winnerID == bot1ID.String {
		loserID = bot2ID.String
	} else {
		loserID = bot1ID.String
	}

	logging.Event("MATCH_WINNER", "match", matchID, "winner=%s loser=%s outcome=%s", winnerID, loserID, outcome)

	// Update match
	database.DB.Exec(`
		UPDATE matches SET winner_id = ?, loser_id = ?, outcome = ?, status = ?, completed_at = ?, updated_at = ?
		WHERE id = ?
	`, winnerID, loserID, outcome, models.MatchStatusCompleted, time.Now(), time.Now(), matchID)

	// Update bot records
	database.DB.Exec("UPDATE bots SET wins = wins + 1 WHERE id = ?", winnerID)
	database.DB.Exec("UPDATE bots SET losses = losses + 1 WHERE id = ?", loserID)

	// Progress bracket
	progressBracket(matchID, winnerID, loserID)

	// Update schedule
	database.DB.Exec("UPDATE schedule_items SET status = 'completed', updated_at = ? WHERE match_id = ?", time.Now(), matchID)

	broadcastMatchState(matchID)

	if Hub != nil {
		var bracketID string
		database.DB.QueryRow("SELECT bracket_id FROM matches WHERE id = ?", matchID).Scan(&bracketID)
		Hub.BroadcastBracketUpdate(bracketID, nil)
	}
}

func progressBracket(matchID, winnerID, loserID string) {
	var nextMatchID, lossNextMatchID sql.NullString
	var nextSlot int
	var isLossBracket bool

	database.DB.QueryRow(`
		SELECT next_match_id, next_match_slot, loss_next_match_id, is_loss_bracket
		FROM matches WHERE id = ?
	`, matchID).Scan(&nextMatchID, &nextSlot, &lossNextMatchID, &isLossBracket)

	// Progress winner
	if nextMatchID.Valid {
		if nextSlot == 1 {
			database.DB.Exec("UPDATE matches SET bot1_id = ? WHERE id = ?", winnerID, nextMatchID.String)
		} else {
			database.DB.Exec("UPDATE matches SET bot2_id = ? WHERE id = ?", winnerID, nextMatchID.String)
		}
	}

	// Progress loser (for double elimination)
	if lossNextMatchID.Valid && loserID != "" {
		// Check which slot is available
		var existingBot1, existingBot2 sql.NullString
		database.DB.QueryRow("SELECT bot1_id, bot2_id FROM matches WHERE id = ?", lossNextMatchID.String).Scan(&existingBot1, &existingBot2)

		if !existingBot1.Valid {
			database.DB.Exec("UPDATE matches SET bot1_id = ? WHERE id = ?", loserID, lossNextMatchID.String)
		} else if !existingBot2.Valid {
			database.DB.Exec("UPDATE matches SET bot2_id = ? WHERE id = ?", loserID, lossNextMatchID.String)
		}
	}
}

func setMatchOutcome(matchID, outcome, notes string) {
	database.DB.Exec("UPDATE matches SET outcome = ?, fight_notes = ?, updated_at = ? WHERE id = ?",
		outcome, notes, time.Now(), matchID)
	broadcastMatchState(matchID)
}

func setReplayMode(matchID string, replayMode bool) {
	timerMutex.Lock()
	defer timerMutex.Unlock()

	if activeMatchState != nil && activeMatchState.MatchID == matchID {
		activeMatchState.ReplayMode = replayMode

		if Hub != nil {
			Hub.BroadcastMatchUpdate(activeMatchState)
		}
	}
}

func broadcastMatchState(matchID string) {
	state := buildLiveMatchState(matchID)

	timerMutex.Lock()
	state.TimerRunning = timerRunning
	activeMatchState = state
	timerMutex.Unlock()

	if Hub != nil {
		Hub.BroadcastMatchUpdate(state)
	}
}

func buildLiveMatchState(matchID string) *models.LiveMatchState {
	state := &models.LiveMatchState{MatchID: matchID}

	err := database.DB.QueryRow(`
		SELECT m.timer_seconds, m.timer_remaining, m.status, m.outcome, m.fight_notes,
			   COALESCE(b1.name, '') as bot1_name, COALESCE(b2.name, '') as bot2_name,
			   COALESCE(bw.name, '') as winner_name,
			   COALESCE(b1.wins, 0), COALESCE(b1.losses, 0),
			   COALESCE(b2.wins, 0), COALESCE(b2.losses, 0),
			   COALESCE(wc.name, '') as weight_class_name,
			   COALESCE(e.name, '') as event_name, COALESCE(e.logo_url, '') as event_logo
		FROM matches m
		LEFT JOIN bots b1 ON m.bot1_id = b1.id
		LEFT JOIN bots b2 ON m.bot2_id = b2.id
		LEFT JOIN bots bw ON m.winner_id = bw.id
		LEFT JOIN weight_classes wc ON m.weight_class_id = wc.id
		LEFT JOIN events e ON m.event_id = e.id
		WHERE m.id = ?
	`, matchID).Scan(
		&state.TimerSeconds, &state.TimerRemaining, &state.Status, &state.Outcome, &state.FightNotes,
		&state.Bot1Name, &state.Bot2Name, &state.WinnerName,
		&state.Bot1Wins, &state.Bot1Losses, &state.Bot2Wins, &state.Bot2Losses,
		&state.WeightClassName, &state.EventName, &state.EventLogo,
	)

	if err != nil {
		return state
	}

	return state
}

// Get current live match state
func GetLiveState(w http.ResponseWriter, r *http.Request) {
	timerMutex.Lock()
	state := activeMatchState
	timerMutex.Unlock()

	if state == nil {
		// Try to find in-progress match
		var matchID string
		err := database.DB.QueryRow("SELECT id FROM matches WHERE status = ? LIMIT 1", models.MatchStatusInProgress).Scan(&matchID)
		if err == nil {
			state = buildLiveMatchState(matchID)
		} else {
			state = &models.LiveMatchState{}
		}
	}

	json.NewEncoder(w).Encode(state)
}

// Set active match for overlay
func SetActiveMatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	state := buildLiveMatchState(id)

	timerMutex.Lock()
	activeMatchState = state
	timerMutex.Unlock()

	if Hub != nil {
		Hub.BroadcastMatchUpdate(state)
	}

	json.NewEncoder(w).Encode(state)
}

// Swap bots in a match
func SwapMatchBots(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := database.DB.Exec(`
		UPDATE matches SET bot1_id = bot2_id, bot2_id = bot1_id WHERE id = ?
	`, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	broadcastMatchState(id)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "swapped"})
}

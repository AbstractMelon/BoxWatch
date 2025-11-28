package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"boxwatch/database"
	"boxwatch/logging"
	"boxwatch/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Schedule Handlers

func GetSchedule(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")

	if eventID == "" {
		logging.Warn("GetSchedule called without event_id")
		http.Error(w, "event_id required", http.StatusBadRequest)
		return
	}

	logging.Debug("GetSchedule event_id=%s", eventID)

	rows, err := database.DB.Query(`
		SELECT s.id, s.event_id, s.match_id, s.sort_order, s.status, s.estimated_time, s.notes, s.created_at, s.updated_at,
			   m.id, m.bracket_id, m.weight_class_id, m.event_id, m.round, m.match_number,
			   m.bot1_id, m.bot2_id, m.winner_id, m.status, m.timer_seconds, m.timer_remaining,
			   m.is_loss_bracket, m.fight_notes,
			   COALESCE(b1.name, 'TBD') as bot1_name, COALESCE(b2.name, 'TBD') as bot2_name,
			   COALESCE(bw.name, '') as winner_name,
			   COALESCE(wc.name, '') as weight_class_name,
			   COALESCE(br.name, '') as bracket_name
		FROM schedule_items s
		JOIN matches m ON s.match_id = m.id
		LEFT JOIN bots b1 ON m.bot1_id = b1.id
		LEFT JOIN bots b2 ON m.bot2_id = b2.id
		LEFT JOIN bots bw ON m.winner_id = bw.id
		LEFT JOIN weight_classes wc ON m.weight_class_id = wc.id
		LEFT JOIN brackets br ON m.bracket_id = br.id
		WHERE s.event_id = ?
		ORDER BY s.sort_order
	`, eventID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var items []models.ScheduleItemWithDetails
	for rows.Next() {
		var s models.ScheduleItemWithDetails
		var estimatedTime sql.NullTime
		err := rows.Scan(
			&s.ID, &s.EventID, &s.MatchID, &s.SortOrder, &s.Status, &estimatedTime, &s.Notes, &s.CreatedAt, &s.UpdatedAt,
			&s.Match.ID, &s.Match.BracketID, &s.Match.WeightClassID, &s.Match.EventID, &s.Match.Round, &s.Match.MatchNumber,
			&s.Match.Bot1ID, &s.Match.Bot2ID, &s.Match.WinnerID, &s.Match.Status, &s.Match.TimerSeconds, &s.Match.TimerRemaining,
			&s.Match.IsLossBracket, &s.Match.FightNotes,
			&s.Match.Bot1Name, &s.Match.Bot2Name, &s.Match.WinnerName,
			&s.Match.WeightClassName, &s.Match.BracketName,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if estimatedTime.Valid {
			s.EstimatedTime = models.NullTime{NullTime: estimatedTime}
		}
		items = append(items, s)
	}

	if items == nil {
		items = []models.ScheduleItemWithDetails{}
	}

	json.NewEncoder(w).Encode(items)
}

func AddToSchedule(w http.ResponseWriter, r *http.Request) {
	var s models.ScheduleItem
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.ID = uuid.New().String()
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	if s.Status == "" {
		s.Status = "queued"
	}

	// Get max sort order
	var maxOrder int
	database.DB.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM schedule_items WHERE event_id = ?", s.EventID).Scan(&maxOrder)
	s.SortOrder = maxOrder + 1

	_, err := database.DB.Exec(`
		INSERT INTO schedule_items (id, event_id, match_id, sort_order, status, estimated_time, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, s.ID, s.EventID, s.MatchID, s.SortOrder, s.Status, s.EstimatedTime, s.Notes, s.CreatedAt, s.UpdatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	broadcastScheduleUpdate(s.EventID)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func UpdateScheduleItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var s models.ScheduleItem
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.UpdatedAt = time.Now()

	result, err := database.DB.Exec(`
		UPDATE schedule_items SET sort_order = ?, status = ?, estimated_time = ?, notes = ?, updated_at = ?
		WHERE id = ?
	`, s.SortOrder, s.Status, s.EstimatedTime, s.Notes, s.UpdatedAt, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Schedule item not found", http.StatusNotFound)
		return
	}

	// Get event ID for broadcast
	var eventID string
	database.DB.QueryRow("SELECT event_id FROM schedule_items WHERE id = ?", id).Scan(&eventID)
	broadcastScheduleUpdate(eventID)

	s.ID = id
	json.NewEncoder(w).Encode(s)
}

func RemoveFromSchedule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	// Get event ID before delete
	var eventID string
	database.DB.QueryRow("SELECT event_id FROM schedule_items WHERE id = ?", id).Scan(&eventID)

	result, err := database.DB.Exec("DELETE FROM schedule_items WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Schedule item not found", http.StatusNotFound)
		return
	}

	broadcastScheduleUpdate(eventID)
	w.WriteHeader(http.StatusNoContent)
}

// Reorder schedule
type ReorderRequest struct {
	Items []struct {
		ID        string `json:"id"`
		SortOrder int    `json:"sort_order"`
	} `json:"items"`
}

func ReorderSchedule(w http.ResponseWriter, r *http.Request) {
	var req ReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var eventID string

	for _, item := range req.Items {
		database.DB.Exec("UPDATE schedule_items SET sort_order = ?, updated_at = ? WHERE id = ?",
			item.SortOrder, time.Now(), item.ID)

		if eventID == "" {
			database.DB.QueryRow("SELECT event_id FROM schedule_items WHERE id = ?", item.ID).Scan(&eventID)
		}
	}

	broadcastScheduleUpdate(eventID)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "reordered"})
}

// Generate schedule from brackets
func GenerateSchedule(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	if eventID == "" {
		logging.Warn("GenerateSchedule called without event_id")
		http.Error(w, "event_id required", http.StatusBadRequest)
		return
	}

	logging.Info("Generating schedule for event_id=%s", eventID)
	timer := logging.NewTimer("GenerateSchedule")

	// Clear existing schedule
	result, err := database.DB.Exec("DELETE FROM schedule_items WHERE event_id = ?", eventID)
	if err != nil {
		logging.Error("Failed to clear existing schedule: %v", err)
		http.Error(w, "Failed to clear existing schedule: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if deleted, _ := result.RowsAffected(); deleted > 0 {
		logging.Debug("Cleared %d existing schedule items", deleted)
	}

	// Get all pending matches ordered by weight class and round
	logging.Debug("Querying pending matches for event")
	rows, err := database.DB.Query(`
		SELECT m.id, m.bracket_id
		FROM matches m
		JOIN brackets b ON m.bracket_id = b.id
		LEFT JOIN weight_classes wc ON m.weight_class_id = wc.id
		WHERE m.event_id = ? AND m.status IN ('pending', 'queued')
		ORDER BY COALESCE(wc.sort_order, 0), m.round, m.match_number
	`, eventID)

	if err != nil {
		logging.Error("Failed to query matches: %v", err)
		http.Error(w, "Failed to query matches: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Collect all matches first, then close the cursor before inserting
	type matchInfo struct {
		matchID   string
		bracketID string
	}
	var matches []matchInfo

	for rows.Next() {
		var m matchInfo
		if err := rows.Scan(&m.matchID, &m.bracketID); err != nil {
			rows.Close()
			logging.Error("Failed to scan match row: %v", err)
			http.Error(w, "Failed to scan match: "+err.Error(), http.StatusInternalServerError)
			return
		}
		matches = append(matches, m)
	}
	rows.Close() // Close cursor before doing inserts

	if err := rows.Err(); err != nil {
		logging.Error("Error iterating matches: %v", err)
		http.Error(w, "Error iterating matches: "+err.Error(), http.StatusInternalServerError)
		return
	}

	logging.Debug("Found %d matches to schedule", len(matches))

	// Now insert schedule items (cursor is closed, connection is free)
	for i, m := range matches {
		scheduleID := uuid.New().String()
		_, err := database.DB.Exec(`
			INSERT INTO schedule_items (id, event_id, match_id, sort_order, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'queued', ?, ?)
		`, scheduleID, eventID, m.matchID, i+1, time.Now(), time.Now())

		if err != nil {
			logging.Error("Failed to insert schedule item %d: %v", i+1, err)
			http.Error(w, "Failed to insert schedule item: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	timer.Stop()
	logging.Success("Schedule generated with %d matches for event %s", len(matches), eventID)

	broadcastScheduleUpdate(eventID)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "generated",
		"count":  len(matches),
	})
}

// Set schedule item status
type SetStatusRequest struct {
	Status string `json:"status"` // queued, on_deck, in_progress, completed, skipped
}

func SetScheduleStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var req SetStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Update schedule item
	database.DB.Exec("UPDATE schedule_items SET status = ?, updated_at = ? WHERE id = ?",
		req.Status, time.Now(), id)

	// Also update match status if applicable
	var matchID string
	database.DB.QueryRow("SELECT match_id FROM schedule_items WHERE id = ?", id).Scan(&matchID)

	switch req.Status {
	case "queued":
		database.DB.Exec("UPDATE matches SET status = 'queued' WHERE id = ?", matchID)
	case "on_deck":
		database.DB.Exec("UPDATE matches SET status = 'on_deck' WHERE id = ?", matchID)
	case "in_progress":
		database.DB.Exec("UPDATE matches SET status = 'in_progress' WHERE id = ?", matchID)
	case "completed":
		database.DB.Exec("UPDATE matches SET status = 'completed' WHERE id = ?", matchID)
	case "skipped":
		database.DB.Exec("UPDATE matches SET status = 'cancelled' WHERE id = ?", matchID)
	}

	// Get event ID for broadcast
	var eventID string
	database.DB.QueryRow("SELECT event_id FROM schedule_items WHERE id = ?", id).Scan(&eventID)
	broadcastScheduleUpdate(eventID)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": req.Status})
}

func broadcastScheduleUpdate(eventID string) {
	if Hub != nil && eventID != "" {
		Hub.BroadcastScheduleUpdate(eventID, nil)
	}
}

// Get current and upcoming matches for displays
func GetUpcomingMatches(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	limit := r.URL.Query().Get("limit")

	if limit == "" {
		limit = "5"
	}

	rows, err := database.DB.Query(`
		SELECT s.id, s.sort_order, s.status,
			   m.id, m.round, m.match_number,
			   COALESCE(b1.name, 'TBD') as bot1_name, COALESCE(b2.name, 'TBD') as bot2_name,
			   COALESCE(b1.wins, 0), COALESCE(b1.losses, 0),
			   COALESCE(b2.wins, 0), COALESCE(b2.losses, 0),
			   COALESCE(wc.name, '') as weight_class_name
		FROM schedule_items s
		JOIN matches m ON s.match_id = m.id
		LEFT JOIN bots b1 ON m.bot1_id = b1.id
		LEFT JOIN bots b2 ON m.bot2_id = b2.id
		LEFT JOIN weight_classes wc ON m.weight_class_id = wc.id
		WHERE s.event_id = ? AND s.status NOT IN ('completed', 'skipped')
		ORDER BY s.sort_order
		LIMIT ?
	`, eventID, limit)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type UpcomingMatch struct {
		ScheduleID      string `json:"schedule_id"`
		SortOrder       int    `json:"sort_order"`
		Status          string `json:"status"`
		MatchID         string `json:"match_id"`
		Round           int    `json:"round"`
		MatchNumber     int    `json:"match_number"`
		Bot1Name        string `json:"bot1_name"`
		Bot2Name        string `json:"bot2_name"`
		Bot1Wins        int    `json:"bot1_wins"`
		Bot1Losses      int    `json:"bot1_losses"`
		Bot2Wins        int    `json:"bot2_wins"`
		Bot2Losses      int    `json:"bot2_losses"`
		WeightClassName string `json:"weight_class_name"`
	}

	var matches []UpcomingMatch
	for rows.Next() {
		var m UpcomingMatch
		rows.Scan(&m.ScheduleID, &m.SortOrder, &m.Status,
			&m.MatchID, &m.Round, &m.MatchNumber,
			&m.Bot1Name, &m.Bot2Name,
			&m.Bot1Wins, &m.Bot1Losses, &m.Bot2Wins, &m.Bot2Losses,
			&m.WeightClassName)
		matches = append(matches, m)
	}

	if matches == nil {
		matches = []UpcomingMatch{}
	}

	json.NewEncoder(w).Encode(matches)
}

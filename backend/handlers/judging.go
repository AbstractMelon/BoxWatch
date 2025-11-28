package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"boxwatch/database"
	"boxwatch/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Judge Handlers

func GetJudges(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")

	var rows *sql.Rows
	var err error

	if eventID != "" {
		rows, err = database.DB.Query(`
			SELECT id, event_id, name, pin, is_active, created_at 
			FROM judges WHERE event_id = ? ORDER BY name
		`, eventID)
	} else {
		rows, err = database.DB.Query(`
			SELECT id, event_id, name, pin, is_active, created_at 
			FROM judges ORDER BY name
		`)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var judges []models.Judge
	for rows.Next() {
		var j models.Judge
		err := rows.Scan(&j.ID, &j.EventID, &j.Name, &j.Pin, &j.IsActive, &j.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		judges = append(judges, j)
	}

	if judges == nil {
		judges = []models.Judge{}
	}

	json.NewEncoder(w).Encode(judges)
}

func CreateJudge(w http.ResponseWriter, r *http.Request) {
	var j models.Judge
	if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	j.ID = uuid.New().String()
	j.CreatedAt = time.Now()
	j.IsActive = true

	_, err := database.DB.Exec(`
		INSERT INTO judges (id, event_id, name, pin, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, j.ID, j.EventID, j.Name, j.Pin, j.IsActive, j.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(j)
}

func UpdateJudge(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var j models.Judge
	if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		UPDATE judges SET name = ?, pin = ?, is_active = ?
		WHERE id = ?
	`, j.Name, j.Pin, j.IsActive, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Judge not found", http.StatusNotFound)
		return
	}

	j.ID = id
	json.NewEncoder(w).Encode(j)
}

func DeleteJudge(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := database.DB.Exec("DELETE FROM judges WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Judge not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Judge Login
type JudgeLoginRequest struct {
	EventID string `json:"event_id"`
	Name    string `json:"name"`
	Pin     string `json:"pin"`
}

func JudgeLogin(w http.ResponseWriter, r *http.Request) {
	var req JudgeLoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var j models.Judge
	err := database.DB.QueryRow(`
		SELECT id, event_id, name, pin, is_active, created_at
		FROM judges WHERE event_id = ? AND name = ? AND pin = ? AND is_active = 1
	`, req.EventID, req.Name, req.Pin).Scan(&j.ID, &j.EventID, &j.Name, &j.Pin, &j.IsActive, &j.CreatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(j)
}

// Judge Scores

func GetMatchScores(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID := vars["match_id"]

	rows, err := database.DB.Query(`
		SELECT id, match_id, judge_id, judge_name, bot1_aggression, bot1_control, bot1_damage,
			   bot2_aggression, bot2_control, bot2_damage, bot1_total, bot2_total, submitted_at
		FROM judge_scores WHERE match_id = ?
	`, matchID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var scores []models.JudgeScore
	for rows.Next() {
		var s models.JudgeScore
		err := rows.Scan(&s.ID, &s.MatchID, &s.JudgeID, &s.JudgeName, &s.Bot1Aggression, &s.Bot1Control, &s.Bot1Damage,
			&s.Bot2Aggression, &s.Bot2Control, &s.Bot2Damage, &s.Bot1Total, &s.Bot2Total, &s.SubmittedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		scores = append(scores, s)
	}

	if scores == nil {
		scores = []models.JudgeScore{}
	}

	json.NewEncoder(w).Encode(scores)
}

func SubmitScore(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID := vars["match_id"]

	var s models.JudgeScore
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.MatchID = matchID
	s.Bot1Total = s.Bot1Aggression + s.Bot1Control + s.Bot1Damage
	s.Bot2Total = s.Bot2Aggression + s.Bot2Control + s.Bot2Damage
	s.SubmittedAt = time.Now()

	// Check if judge already submitted for this match
	var existingID string
	err := database.DB.QueryRow("SELECT id FROM judge_scores WHERE match_id = ? AND judge_id = ?", matchID, s.JudgeID).Scan(&existingID)

	switch err {
	case sql.ErrNoRows:
		// New submission
		s.ID = uuid.New().String()
		_, err = database.DB.Exec(`
			INSERT INTO judge_scores (id, match_id, judge_id, judge_name, bot1_aggression, bot1_control, bot1_damage,
									  bot2_aggression, bot2_control, bot2_damage, bot1_total, bot2_total, submitted_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, s.ID, s.MatchID, s.JudgeID, s.JudgeName, s.Bot1Aggression, s.Bot1Control, s.Bot1Damage,
			s.Bot2Aggression, s.Bot2Control, s.Bot2Damage, s.Bot1Total, s.Bot2Total, s.SubmittedAt)
	case nil:
		// Update existing
		s.ID = existingID
		_, err = database.DB.Exec(`
			UPDATE judge_scores SET bot1_aggression = ?, bot1_control = ?, bot1_damage = ?,
								   bot2_aggression = ?, bot2_control = ?, bot2_damage = ?,
								   bot1_total = ?, bot2_total = ?, submitted_at = ?
			WHERE id = ?
		`, s.Bot1Aggression, s.Bot1Control, s.Bot1Damage,
			s.Bot2Aggression, s.Bot2Control, s.Bot2Damage,
			s.Bot1Total, s.Bot2Total, s.SubmittedAt, existingID)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Update match scores
	updateMatchScores(matchID)

	// Broadcast update
	if Hub != nil {
		scores := getMatchScoresSummary(matchID)
		Hub.BroadcastScoreUpdate(matchID, scores)
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func updateMatchScores(matchID string) {
	var bot1Total, bot2Total int

	rows, err := database.DB.Query("SELECT bot1_total, bot2_total FROM judge_scores WHERE match_id = ?", matchID)
	if err != nil {
		return
	}

	for rows.Next() {
		var b1, b2 int
		rows.Scan(&b1, &b2)
		bot1Total += b1
		bot2Total += b2
	}
	rows.Close() // Close before doing updates

	database.DB.Exec("UPDATE matches SET bot1_score = ?, bot2_score = ?, updated_at = ? WHERE id = ?",
		bot1Total, bot2Total, time.Now(), matchID)
}

type ScoreSummary struct {
	Scores          []models.JudgeScore `json:"scores"`
	Bot1Total       int                 `json:"bot1_total"`
	Bot2Total       int                 `json:"bot2_total"`
	SuggestedWinner string              `json:"suggested_winner"` // bot1, bot2, or tie
	Bot1Name        string              `json:"bot1_name"`
	Bot2Name        string              `json:"bot2_name"`
}

func getMatchScoresSummary(matchID string) ScoreSummary {
	summary := ScoreSummary{}

	// Get scores
	rows, err := database.DB.Query(`
		SELECT id, match_id, judge_id, judge_name, bot1_aggression, bot1_control, bot1_damage,
			   bot2_aggression, bot2_control, bot2_damage, bot1_total, bot2_total, submitted_at
		FROM judge_scores WHERE match_id = ?
	`, matchID)

	if err != nil {
		return summary
	}

	for rows.Next() {
		var s models.JudgeScore
		rows.Scan(&s.ID, &s.MatchID, &s.JudgeID, &s.JudgeName, &s.Bot1Aggression, &s.Bot1Control, &s.Bot1Damage,
			&s.Bot2Aggression, &s.Bot2Control, &s.Bot2Damage, &s.Bot1Total, &s.Bot2Total, &s.SubmittedAt)
		summary.Scores = append(summary.Scores, s)
		summary.Bot1Total += s.Bot1Total
		summary.Bot2Total += s.Bot2Total
	}
	rows.Close() // Close before doing more queries

	// Get bot names
	database.DB.QueryRow(`
		SELECT COALESCE(b1.name, ''), COALESCE(b2.name, '')
		FROM matches m
		LEFT JOIN bots b1 ON m.bot1_id = b1.id
		LEFT JOIN bots b2 ON m.bot2_id = b2.id
		WHERE m.id = ?
	`, matchID).Scan(&summary.Bot1Name, &summary.Bot2Name)

	// Determine suggested winner
	if summary.Bot1Total > summary.Bot2Total {
		summary.SuggestedWinner = "bot1"
	} else if summary.Bot2Total > summary.Bot1Total {
		summary.SuggestedWinner = "bot2"
	} else {
		summary.SuggestedWinner = "tie"
	}

	return summary
}

func GetScoreSummary(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID := vars["match_id"]

	summary := getMatchScoresSummary(matchID)
	json.NewEncoder(w).Encode(summary)
}

// Clear scores for a match
func ClearMatchScores(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	matchID := vars["match_id"]

	_, err := database.DB.Exec("DELETE FROM judge_scores WHERE match_id = ?", matchID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	database.DB.Exec("UPDATE matches SET bot1_score = 0, bot2_score = 0, updated_at = ? WHERE id = ?",
		time.Now(), matchID)

	if Hub != nil {
		Hub.BroadcastScoreUpdate(matchID, ScoreSummary{})
	}

	w.WriteHeader(http.StatusNoContent)
}

package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"boxwatch/database"
	"boxwatch/models"
	"boxwatch/websocket"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

var Hub *websocket.Hub

func SetHub(h *websocket.Hub) {
	Hub = h
}

// Check-in Handlers

func GetCheckIn(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	botID := vars["bot_id"]

	var c models.CheckIn
	err := database.DB.QueryRow(`
		SELECT id, bot_id, weapon_lock, failsafe_test, link_test, weight_ok, 
			   actual_weight, compliance_notes, is_eligible, checked_in_by, checked_in_at, updated_at
		FROM check_ins WHERE bot_id = ?
	`, botID).Scan(
		&c.ID, &c.BotID, &c.WeaponLock, &c.FailsafeTest, &c.LinkTest, &c.WeightOK,
		&c.ActualWeight, &c.ComplianceNotes, &c.IsEligible, &c.CheckedInBy, &c.CheckedInAt, &c.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Create new check-in record
		c.ID = uuid.New().String()
		c.BotID = botID
		c.UpdatedAt = time.Now()

		_, err = database.DB.Exec(`
			INSERT INTO check_ins (id, bot_id, updated_at)
			VALUES (?, ?, ?)
		`, c.ID, c.BotID, c.UpdatedAt)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(c)
}

func UpdateCheckIn(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	botID := vars["bot_id"]

	var c models.CheckIn
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Calculate eligibility
	c.IsEligible = c.WeaponLock && c.FailsafeTest && c.LinkTest && c.WeightOK
	c.UpdatedAt = time.Now()

	// Check if check-in record exists
	var existingID string
	err := database.DB.QueryRow("SELECT id FROM check_ins WHERE bot_id = ?", botID).Scan(&existingID)

	switch err {
	case sql.ErrNoRows:
		// Create new record
		c.ID = uuid.New().String()
		c.BotID = botID
		if c.IsEligible {
			c.CheckedInAt = models.NullTime{NullTime: sql.NullTime{Time: time.Now(), Valid: true}}
		}

		_, err = database.DB.Exec(`
			INSERT INTO check_ins (id, bot_id, weapon_lock, failsafe_test, link_test, weight_ok, 
								   actual_weight, compliance_notes, is_eligible, checked_in_by, checked_in_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, c.ID, c.BotID, c.WeaponLock, c.FailsafeTest, c.LinkTest, c.WeightOK,
			c.ActualWeight, c.ComplianceNotes, c.IsEligible, c.CheckedInBy, c.CheckedInAt, c.UpdatedAt)
	case nil:
		// Update existing record
		c.ID = existingID
		c.BotID = botID
		if c.IsEligible {
			c.CheckedInAt = models.NullTime{NullTime: sql.NullTime{Time: time.Now(), Valid: true}}
		}

		_, err = database.DB.Exec(`
			UPDATE check_ins SET weapon_lock = ?, failsafe_test = ?, link_test = ?, weight_ok = ?, 
								 actual_weight = ?, compliance_notes = ?, is_eligible = ?, checked_in_by = ?, 
								 checked_in_at = ?, updated_at = ?
			WHERE bot_id = ?
		`, c.WeaponLock, c.FailsafeTest, c.LinkTest, c.WeightOK,
			c.ActualWeight, c.ComplianceNotes, c.IsEligible, c.CheckedInBy, c.CheckedInAt, c.UpdatedAt, botID)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Broadcast update
	if Hub != nil {
		Hub.BroadcastCheckInUpdate(botID, c)
	}

	json.NewEncoder(w).Encode(c)
}

// Get all check-ins for an event
func GetEventCheckIns(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	if eventID == "" {
		http.Error(w, "event_id required", http.StatusBadRequest)
		return
	}

	rows, err := database.DB.Query(`
		SELECT b.id, b.name, b.weapon_type, COALESCE(t.name, '') as team_name, wc.name as weight_class,
			   COALESCE(c.id, '') as check_in_id, COALESCE(c.weapon_lock, 0), COALESCE(c.failsafe_test, 0), 
			   COALESCE(c.link_test, 0), COALESCE(c.weight_ok, 0), COALESCE(c.actual_weight, 0), 
			   COALESCE(c.compliance_notes, ''), COALESCE(c.is_eligible, 0), COALESCE(c.checked_in_by, ''), 
			   c.checked_in_at
		FROM bots b
		LEFT JOIN teams t ON b.team_id = t.id
		LEFT JOIN weight_classes wc ON b.weight_class_id = wc.id
		LEFT JOIN check_ins c ON b.id = c.bot_id
		WHERE b.event_id = ? AND b.is_active = 1
		ORDER BY wc.sort_order, b.name
	`, eventID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type CheckInWithBot struct {
		BotID           string       `json:"bot_id"`
		BotName         string       `json:"bot_name"`
		WeaponType      string       `json:"weapon_type"`
		TeamName        string       `json:"team_name"`
		WeightClass     string       `json:"weight_class"`
		CheckInID       string       `json:"check_in_id"`
		WeaponLock      bool         `json:"weapon_lock"`
		FailsafeTest    bool         `json:"failsafe_test"`
		LinkTest        bool         `json:"link_test"`
		WeightOK        bool         `json:"weight_ok"`
		ActualWeight    float64      `json:"actual_weight"`
		ComplianceNotes string       `json:"compliance_notes"`
		IsEligible      bool         `json:"is_eligible"`
		CheckedInBy     string       `json:"checked_in_by"`
		CheckedInAt     sql.NullTime `json:"checked_in_at"`
	}

	var checkIns []CheckInWithBot
	for rows.Next() {
		var c CheckInWithBot
		err := rows.Scan(
			&c.BotID, &c.BotName, &c.WeaponType, &c.TeamName, &c.WeightClass,
			&c.CheckInID, &c.WeaponLock, &c.FailsafeTest, &c.LinkTest, &c.WeightOK,
			&c.ActualWeight, &c.ComplianceNotes, &c.IsEligible, &c.CheckedInBy, &c.CheckedInAt,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		checkIns = append(checkIns, c)
	}

	if checkIns == nil {
		checkIns = []CheckInWithBot{}
	}

	json.NewEncoder(w).Encode(checkIns)
}

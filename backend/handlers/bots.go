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

// Team Handlers

func GetTeams(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")

	var rows *sql.Rows
	var err error

	if eventID != "" {
		rows, err = database.DB.Query(`
			SELECT id, event_id, name, contact, email, phone, notes, created_at 
			FROM teams WHERE event_id = ? ORDER BY name
		`, eventID)
	} else {
		rows, err = database.DB.Query(`
			SELECT id, event_id, name, contact, email, phone, notes, created_at 
			FROM teams ORDER BY name
		`)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var teams []models.Team
	for rows.Next() {
		var t models.Team
		err := rows.Scan(&t.ID, &t.EventID, &t.Name, &t.Contact, &t.Email, &t.Phone, &t.Notes, &t.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		teams = append(teams, t)
	}

	if teams == nil {
		teams = []models.Team{}
	}

	json.NewEncoder(w).Encode(teams)
}

func CreateTeam(w http.ResponseWriter, r *http.Request) {
	var t models.Team
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	t.ID = uuid.New().String()
	t.CreatedAt = time.Now()

	_, err := database.DB.Exec(`
		INSERT INTO teams (id, event_id, name, contact, email, phone, notes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, t.ID, t.EventID, t.Name, t.Contact, t.Email, t.Phone, t.Notes, t.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func UpdateTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var t models.Team
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		UPDATE teams SET name = ?, contact = ?, email = ?, phone = ?, notes = ?
		WHERE id = ?
	`, t.Name, t.Contact, t.Email, t.Phone, t.Notes, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Team not found", http.StatusNotFound)
		return
	}

	t.ID = id
	json.NewEncoder(w).Encode(t)
}

func DeleteTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := database.DB.Exec("DELETE FROM teams WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Team not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Bot Handlers

func GetBots(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	weightClassID := r.URL.Query().Get("weight_class_id")
	eligibleOnly := r.URL.Query().Get("eligible_only") == "true"

	query := `
		SELECT b.id, b.event_id, b.team_id, b.weight_class_id, b.name, b.weapon_type, 
			   b.image_url, b.wins, b.losses, b.seed, b.notes, b.is_active, b.created_at, b.updated_at,
			   COALESCE(t.name, '') as team_name, COALESCE(wc.name, '') as weight_class_name,
			   c.id, c.weapon_lock, c.failsafe_test, c.link_test, c.weight_ok, 
			   c.actual_weight, c.compliance_notes, c.is_eligible, c.checked_in_by, c.checked_in_at
		FROM bots b
		LEFT JOIN teams t ON b.team_id = t.id
		LEFT JOIN weight_classes wc ON b.weight_class_id = wc.id
		LEFT JOIN check_ins c ON b.id = c.bot_id
		WHERE 1=1
	`

	var args []interface{}

	if eventID != "" {
		query += " AND b.event_id = ?"
		args = append(args, eventID)
	}
	if weightClassID != "" {
		query += " AND b.weight_class_id = ?"
		args = append(args, weightClassID)
	}
	if eligibleOnly {
		query += " AND c.is_eligible = 1"
	}

	query += " ORDER BY b.seed, b.name"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var bots []models.BotWithDetails
	for rows.Next() {
		var b models.BotWithDetails
		var teamID sql.NullString
		var checkInID sql.NullString
		var weaponLock, failsafeTest, linkTest, weightOK, isEligible sql.NullBool
		var actualWeight sql.NullFloat64
		var complianceNotes, checkedInBy sql.NullString
		var checkedInAt sql.NullTime

		err := rows.Scan(
			&b.ID, &b.EventID, &teamID, &b.WeightClassID, &b.Name, &b.WeaponType,
			&b.ImageURL, &b.Wins, &b.Losses, &b.Seed, &b.Notes, &b.IsActive, &b.CreatedAt, &b.UpdatedAt,
			&b.TeamName, &b.WeightClassName,
			&checkInID, &weaponLock, &failsafeTest, &linkTest, &weightOK,
			&actualWeight, &complianceNotes, &isEligible, &checkedInBy, &checkedInAt,
		)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if teamID.Valid {
			b.TeamID = teamID.String
		}

		if checkInID.Valid {
			b.CheckInStatus = &models.CheckIn{
				ID:              checkInID.String,
				BotID:           b.ID,
				WeaponLock:      weaponLock.Bool,
				FailsafeTest:    failsafeTest.Bool,
				LinkTest:        linkTest.Bool,
				WeightOK:        weightOK.Bool,
				ActualWeight:    actualWeight.Float64,
				ComplianceNotes: complianceNotes.String,
				IsEligible:      isEligible.Bool,
				CheckedInBy:     checkedInBy.String,
				CheckedInAt:     models.NullTime{NullTime: checkedInAt},
			}
		}

		bots = append(bots, b)
	}

	if bots == nil {
		bots = []models.BotWithDetails{}
	}

	json.NewEncoder(w).Encode(bots)
}

func GetBot(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var b models.BotWithDetails
	var teamID sql.NullString
	var checkInID sql.NullString
	var weaponLock, failsafeTest, linkTest, weightOK, isEligible sql.NullBool
	var actualWeight sql.NullFloat64
	var complianceNotes, checkedInBy sql.NullString
	var checkedInAt sql.NullTime

	err := database.DB.QueryRow(`
		SELECT b.id, b.event_id, b.team_id, b.weight_class_id, b.name, b.weapon_type, 
			   b.image_url, b.wins, b.losses, b.seed, b.notes, b.is_active, b.created_at, b.updated_at,
			   COALESCE(t.name, '') as team_name, COALESCE(wc.name, '') as weight_class_name,
			   c.id, c.weapon_lock, c.failsafe_test, c.link_test, c.weight_ok, 
			   c.actual_weight, c.compliance_notes, c.is_eligible, c.checked_in_by, c.checked_in_at
		FROM bots b
		LEFT JOIN teams t ON b.team_id = t.id
		LEFT JOIN weight_classes wc ON b.weight_class_id = wc.id
		LEFT JOIN check_ins c ON b.id = c.bot_id
		WHERE b.id = ?
	`, id).Scan(
		&b.ID, &b.EventID, &teamID, &b.WeightClassID, &b.Name, &b.WeaponType,
		&b.ImageURL, &b.Wins, &b.Losses, &b.Seed, &b.Notes, &b.IsActive, &b.CreatedAt, &b.UpdatedAt,
		&b.TeamName, &b.WeightClassName,
		&checkInID, &weaponLock, &failsafeTest, &linkTest, &weightOK,
		&actualWeight, &complianceNotes, &isEligible, &checkedInBy, &checkedInAt,
	)

	if err == sql.ErrNoRows {
		http.Error(w, "Bot not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if teamID.Valid {
		b.TeamID = teamID.String
	}

	if checkInID.Valid {
		b.CheckInStatus = &models.CheckIn{
			ID:              checkInID.String,
			BotID:           b.ID,
			WeaponLock:      weaponLock.Bool,
			FailsafeTest:    failsafeTest.Bool,
			LinkTest:        linkTest.Bool,
			WeightOK:        weightOK.Bool,
			ActualWeight:    actualWeight.Float64,
			ComplianceNotes: complianceNotes.String,
			IsEligible:      isEligible.Bool,
			CheckedInBy:     checkedInBy.String,
			CheckedInAt:     models.NullTime{NullTime: checkedInAt},
		}
	}

	json.NewEncoder(w).Encode(b)
}

func CreateBot(w http.ResponseWriter, r *http.Request) {
	var b models.Bot
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()
	b.IsActive = true

	_, err := database.DB.Exec(`
		INSERT INTO bots (id, event_id, team_id, weight_class_id, name, weapon_type, image_url, wins, losses, seed, notes, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, b.ID, b.EventID, b.TeamID, b.WeightClassID, b.Name, b.WeaponType, b.ImageURL, b.Wins, b.Losses, b.Seed, b.Notes, b.IsActive, b.CreatedAt, b.UpdatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Create initial check-in record
	checkInID := uuid.New().String()
	_, err = database.DB.Exec(`
		INSERT INTO check_ins (id, bot_id, updated_at)
		VALUES (?, ?, ?)
	`, checkInID, b.ID, time.Now())
	if err != nil {
		// Log but don't fail
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(b)
}

func UpdateBot(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var b models.Bot
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b.UpdatedAt = time.Now()

	result, err := database.DB.Exec(`
		UPDATE bots SET team_id = ?, weight_class_id = ?, name = ?, weapon_type = ?, image_url = ?, 
					   wins = ?, losses = ?, seed = ?, notes = ?, is_active = ?, updated_at = ?
		WHERE id = ?
	`, b.TeamID, b.WeightClassID, b.Name, b.WeaponType, b.ImageURL, b.Wins, b.Losses, b.Seed, b.Notes, b.IsActive, b.UpdatedAt, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Bot not found", http.StatusNotFound)
		return
	}

	b.ID = id
	json.NewEncoder(w).Encode(b)
}

func DeleteBot(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := database.DB.Exec("DELETE FROM bots WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Bot not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

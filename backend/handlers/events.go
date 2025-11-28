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

// Event Handlers

func GetEvents(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query(`
		SELECT id, name, description, venue, start_date, end_date, logo_url, status, created_at, updated_at 
		FROM events ORDER BY start_date DESC
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var e models.Event
		var startDate, endDate sql.NullTime
		err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Venue, &startDate, &endDate, &e.LogoURL, &e.Status, &e.CreatedAt, &e.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if startDate.Valid {
			e.StartDate = startDate.Time
		}
		if endDate.Valid {
			e.EndDate = endDate.Time
		}
		events = append(events, e)
	}

	if events == nil {
		events = []models.Event{}
	}

	json.NewEncoder(w).Encode(events)
}

func GetEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var e models.Event
	var startDate, endDate sql.NullTime
	err := database.DB.QueryRow(`
		SELECT id, name, description, venue, start_date, end_date, logo_url, status, created_at, updated_at 
		FROM events WHERE id = ?
	`, id).Scan(&e.ID, &e.Name, &e.Description, &e.Venue, &startDate, &endDate, &e.LogoURL, &e.Status, &e.CreatedAt, &e.UpdatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if startDate.Valid {
		e.StartDate = startDate.Time
	}
	if endDate.Valid {
		e.EndDate = endDate.Time
	}

	json.NewEncoder(w).Encode(e)
}

func CreateEvent(w http.ResponseWriter, r *http.Request) {
	var e models.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	e.ID = uuid.New().String()
	e.CreatedAt = time.Now()
	e.UpdatedAt = time.Now()
	if e.Status == "" {
		e.Status = models.EventStatusDraft
	}

	_, err := database.DB.Exec(`
		INSERT INTO events (id, name, description, venue, start_date, end_date, logo_url, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, e.ID, e.Name, e.Description, e.Venue, e.StartDate, e.EndDate, e.LogoURL, e.Status, e.CreatedAt, e.UpdatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(e)
}

func UpdateEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var e models.Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	e.UpdatedAt = time.Now()

	result, err := database.DB.Exec(`
		UPDATE events SET name = ?, description = ?, venue = ?, start_date = ?, end_date = ?, logo_url = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, e.Name, e.Description, e.Venue, e.StartDate, e.EndDate, e.LogoURL, e.Status, e.UpdatedAt, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	e.ID = id
	json.NewEncoder(w).Encode(e)
}

func DeleteEvent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := database.DB.Exec("DELETE FROM events WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Event not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Weight Class Handlers

func GetWeightClasses(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")

	var rows *sql.Rows
	var err error

	if eventID != "" {
		rows, err = database.DB.Query(`
			SELECT id, event_id, name, min_weight, max_weight, unit, match_time, description, sort_order, created_at 
			FROM weight_classes WHERE event_id = ? ORDER BY sort_order, name
		`, eventID)
	} else {
		rows, err = database.DB.Query(`
			SELECT id, event_id, name, min_weight, max_weight, unit, match_time, description, sort_order, created_at 
			FROM weight_classes ORDER BY sort_order, name
		`)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var classes []models.WeightClass
	for rows.Next() {
		var wc models.WeightClass
		err := rows.Scan(&wc.ID, &wc.EventID, &wc.Name, &wc.MinWeight, &wc.MaxWeight, &wc.Unit, &wc.MatchTime, &wc.Description, &wc.SortOrder, &wc.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		classes = append(classes, wc)
	}

	if classes == nil {
		classes = []models.WeightClass{}
	}

	json.NewEncoder(w).Encode(classes)
}

func CreateWeightClass(w http.ResponseWriter, r *http.Request) {
	var wc models.WeightClass
	if err := json.NewDecoder(r.Body).Decode(&wc); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	wc.ID = uuid.New().String()
	wc.CreatedAt = time.Now()
	if wc.Unit == "" {
		wc.Unit = "lbs"
	}
	if wc.MatchTime == 0 {
		wc.MatchTime = 180
	}

	_, err := database.DB.Exec(`
		INSERT INTO weight_classes (id, event_id, name, min_weight, max_weight, unit, match_time, description, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, wc.ID, wc.EventID, wc.Name, wc.MinWeight, wc.MaxWeight, wc.Unit, wc.MatchTime, wc.Description, wc.SortOrder, wc.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(wc)
}

func UpdateWeightClass(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var wc models.WeightClass
	if err := json.NewDecoder(r.Body).Decode(&wc); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := database.DB.Exec(`
		UPDATE weight_classes SET name = ?, min_weight = ?, max_weight = ?, unit = ?, match_time = ?, description = ?, sort_order = ?
		WHERE id = ?
	`, wc.Name, wc.MinWeight, wc.MaxWeight, wc.Unit, wc.MatchTime, wc.Description, wc.SortOrder, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Weight class not found", http.StatusNotFound)
		return
	}

	wc.ID = id
	json.NewEncoder(w).Encode(wc)
}

func DeleteWeightClass(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := database.DB.Exec("DELETE FROM weight_classes WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Weight class not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

package handlers

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"boxwatch/database"
	"boxwatch/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// CSV Import

func ImportCSV(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	eventID := vars["event_id"]

	// Parse multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Read header
	header, err := reader.Read()
	if err != nil {
		http.Error(w, "Failed to read CSV header", http.StatusBadRequest)
		return
	}

	// Map header columns
	colMap := make(map[string]int)
	for i, col := range header {
		colMap[col] = i
	}

	// Ensure required columns exist
	requiredCols := []string{"bot_name", "weight_class"}
	for _, col := range requiredCols {
		if _, ok := colMap[col]; !ok {
			http.Error(w, "Missing required column: "+col, http.StatusBadRequest)
			return
		}
	}

	// Cache for teams and weight classes
	teamCache := make(map[string]string)
	classCache := make(map[string]string)

	imported := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		// Extract data
		botName := getCSVField(record, colMap, "bot_name")
		weightClass := getCSVField(record, colMap, "weight_class")
		teamName := getCSVField(record, colMap, "team_name")
		weaponType := getCSVField(record, colMap, "weapon_type")
		contactName := getCSVField(record, colMap, "contact_name")
		email := getCSVField(record, colMap, "email")
		phone := getCSVField(record, colMap, "phone")

		if botName == "" || weightClass == "" {
			continue
		}

		// Get or create weight class
		classID, ok := classCache[weightClass]
		if !ok {
			err := database.DB.QueryRow("SELECT id FROM weight_classes WHERE event_id = ? AND name = ?", eventID, weightClass).Scan(&classID)
			if err == sql.ErrNoRows {
				// Create weight class
				classID = uuid.New().String()
				database.DB.Exec(`
					INSERT INTO weight_classes (id, event_id, name, max_weight, created_at)
					VALUES (?, ?, ?, 0, ?)
				`, classID, eventID, weightClass, time.Now())
			}
			classCache[weightClass] = classID
		}

		// Get or create team
		var teamID string
		if teamName != "" {
			teamID, ok = teamCache[teamName]
			if !ok {
				err := database.DB.QueryRow("SELECT id FROM teams WHERE event_id = ? AND name = ?", eventID, teamName).Scan(&teamID)
				if err == sql.ErrNoRows {
					// Create team
					teamID = uuid.New().String()
					database.DB.Exec(`
						INSERT INTO teams (id, event_id, name, contact, email, phone, created_at)
						VALUES (?, ?, ?, ?, ?, ?, ?)
					`, teamID, eventID, teamName, contactName, email, phone, time.Now())
				}
				teamCache[teamName] = teamID
			}
		}

		// Create bot
		botID := uuid.New().String()
		_, err = database.DB.Exec(`
			INSERT INTO bots (id, event_id, team_id, weight_class_id, name, weapon_type, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)
		`, botID, eventID, teamID, classID, botName, weaponType, time.Now(), time.Now())

		if err != nil {
			continue
		}

		// Create check-in record
		checkInID := uuid.New().String()
		database.DB.Exec(`
			INSERT INTO check_ins (id, bot_id, updated_at)
			VALUES (?, ?, ?)
		`, checkInID, botID, time.Now())

		imported++
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "imported",
		"imported": imported,
	})
}

func getCSVField(record []string, colMap map[string]int, field string) string {
	if idx, ok := colMap[field]; ok && idx < len(record) {
		return record[idx]
	}
	return ""
}

// Export CSV

func ExportBots(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")

	rows, err := database.DB.Query(`
		SELECT b.name, COALESCE(t.name, '') as team_name, wc.name as weight_class, 
			   b.weapon_type, COALESCE(t.contact, ''), COALESCE(t.email, ''), COALESCE(t.phone, ''),
			   b.wins, b.losses
		FROM bots b
		LEFT JOIN teams t ON b.team_id = t.id
		LEFT JOIN weight_classes wc ON b.weight_class_id = wc.id
		WHERE b.event_id = ?
		ORDER BY wc.sort_order, b.name
	`, eventID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=bots.csv")

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	writer.Write([]string{"bot_name", "team_name", "weight_class", "weapon_type", "contact_name", "email", "phone", "wins", "losses"})

	for rows.Next() {
		var botName, teamName, weightClass, weaponType, contact, email, phone string
		var wins, losses int
		rows.Scan(&botName, &teamName, &weightClass, &weaponType, &contact, &email, &phone, &wins, &losses)
		writer.Write([]string{botName, teamName, weightClass, weaponType, contact, email, phone, string(rune(wins)), string(rune(losses))})
	}
}

// Sponsor Logo Handlers

func GetSponsors(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")

	rows, err := database.DB.Query(`
		SELECT id, event_id, name, image_url, sort_order, is_active, created_at 
		FROM sponsor_logos WHERE event_id = ? AND is_active = 1 ORDER BY sort_order
	`, eventID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var sponsors []models.SponsorLogo
	for rows.Next() {
		var s models.SponsorLogo
		rows.Scan(&s.ID, &s.EventID, &s.Name, &s.ImageURL, &s.SortOrder, &s.IsActive, &s.CreatedAt)
		sponsors = append(sponsors, s)
	}

	if sponsors == nil {
		sponsors = []models.SponsorLogo{}
	}

	json.NewEncoder(w).Encode(sponsors)
}

func CreateSponsor(w http.ResponseWriter, r *http.Request) {
	var s models.SponsorLogo
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.ID = uuid.New().String()
	s.CreatedAt = time.Now()
	s.IsActive = true

	// Get max sort order
	var maxOrder int
	database.DB.QueryRow("SELECT COALESCE(MAX(sort_order), 0) FROM sponsor_logos WHERE event_id = ?", s.EventID).Scan(&maxOrder)
	s.SortOrder = maxOrder + 1

	_, err := database.DB.Exec(`
		INSERT INTO sponsor_logos (id, event_id, name, image_url, sort_order, is_active, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, s.ID, s.EventID, s.Name, s.ImageURL, s.SortOrder, s.IsActive, s.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func UpdateSponsor(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var s models.SponsorLogo
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec(`
		UPDATE sponsor_logos SET name = ?, image_url = ?, sort_order = ?, is_active = ?
		WHERE id = ?
	`, s.Name, s.ImageURL, s.SortOrder, s.IsActive, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	s.ID = id
	json.NewEncoder(w).Encode(s)
}

func DeleteSponsor(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	database.DB.Exec("DELETE FROM sponsor_logos WHERE id = ?", id)
	w.WriteHeader(http.StatusNoContent)
}

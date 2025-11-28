package handlers

import (
	"database/sql"
	"encoding/json"
	"math"
	"math/rand"
	"net/http"
	"sort"
	"time"

	"boxwatch/database"
	"boxwatch/logging"
	"boxwatch/models"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// Bracket Handlers

func GetBrackets(w http.ResponseWriter, r *http.Request) {
	eventID := r.URL.Query().Get("event_id")
	weightClassID := r.URL.Query().Get("weight_class_id")

	query := `
		SELECT id, event_id, weight_class_id, name, type, status, seeding_method, is_locked, created_at, updated_at 
		FROM brackets WHERE 1=1
	`
	var args []interface{}

	if eventID != "" {
		query += " AND event_id = ?"
		args = append(args, eventID)
	}
	if weightClassID != "" {
		query += " AND weight_class_id = ?"
		args = append(args, weightClassID)
	}

	query += " ORDER BY created_at DESC"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var brackets []models.Bracket
	for rows.Next() {
		var b models.Bracket
		err := rows.Scan(&b.ID, &b.EventID, &b.WeightClassID, &b.Name, &b.Type, &b.Status, &b.SeedingMethod, &b.IsLocked, &b.CreatedAt, &b.UpdatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		brackets = append(brackets, b)
	}

	if brackets == nil {
		brackets = []models.Bracket{}
	}

	json.NewEncoder(w).Encode(brackets)
}

func GetBracket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var b models.Bracket
	err := database.DB.QueryRow(`
		SELECT id, event_id, weight_class_id, name, type, status, seeding_method, is_locked, created_at, updated_at 
		FROM brackets WHERE id = ?
	`, id).Scan(&b.ID, &b.EventID, &b.WeightClassID, &b.Name, &b.Type, &b.Status, &b.SeedingMethod, &b.IsLocked, &b.CreatedAt, &b.UpdatedAt)

	if err == sql.ErrNoRows {
		http.Error(w, "Bracket not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(b)
}

func CreateBracket(w http.ResponseWriter, r *http.Request) {
	var b models.Bracket
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()
	if b.Status == "" {
		b.Status = "draft"
	}
	if b.SeedingMethod == "" {
		b.SeedingMethod = "manual"
	}

	_, err := database.DB.Exec(`
		INSERT INTO brackets (id, event_id, weight_class_id, name, type, status, seeding_method, is_locked, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, b.ID, b.EventID, b.WeightClassID, b.Name, b.Type, b.Status, b.SeedingMethod, b.IsLocked, b.CreatedAt, b.UpdatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(b)
}

func UpdateBracket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var b models.Bracket
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	b.UpdatedAt = time.Now()

	result, err := database.DB.Exec(`
		UPDATE brackets SET name = ?, type = ?, status = ?, seeding_method = ?, is_locked = ?, updated_at = ?
		WHERE id = ?
	`, b.Name, b.Type, b.Status, b.SeedingMethod, b.IsLocked, b.UpdatedAt, id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Bracket not found", http.StatusNotFound)
		return
	}

	b.ID = id

	if Hub != nil {
		Hub.BroadcastBracketUpdate(id, b)
	}

	json.NewEncoder(w).Encode(b)
}

func DeleteBracket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	result, err := database.DB.Exec("DELETE FROM brackets WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Bracket not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Bracket Entries

func GetBracketEntries(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bracketID := vars["id"]

	rows, err := database.DB.Query(`
		SELECT be.id, be.bracket_id, be.bot_id, be.seed, be.position, be.is_eliminated, be.loss_bracket, be.created_at,
			   b.name as bot_name, COALESCE(t.name, '') as team_name
		FROM bracket_entries be
		JOIN bots b ON be.bot_id = b.id
		LEFT JOIN teams t ON b.team_id = t.id
		WHERE be.bracket_id = ?
		ORDER BY be.seed
	`, bracketID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type EntryWithBot struct {
		models.BracketEntry
		BotName  string `json:"bot_name"`
		TeamName string `json:"team_name"`
	}

	var entries []EntryWithBot
	for rows.Next() {
		var e EntryWithBot
		err := rows.Scan(&e.ID, &e.BracketID, &e.BotID, &e.Seed, &e.Position, &e.IsEliminated, &e.LossBracket, &e.CreatedAt, &e.BotName, &e.TeamName)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		entries = append(entries, e)
	}

	if entries == nil {
		entries = []EntryWithBot{}
	}

	json.NewEncoder(w).Encode(entries)
}

func AddBracketEntry(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bracketID := vars["id"]

	var entry models.BracketEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	entry.ID = uuid.New().String()
	entry.BracketID = bracketID
	entry.CreatedAt = time.Now()

	_, err := database.DB.Exec(`
		INSERT INTO bracket_entries (id, bracket_id, bot_id, seed, position, is_eliminated, loss_bracket, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, entry.ID, entry.BracketID, entry.BotID, entry.Seed, entry.Position, entry.IsEliminated, entry.LossBracket, entry.CreatedAt)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(entry)
}

func RemoveBracketEntry(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	entryID := vars["entry_id"]

	result, err := database.DB.Exec("DELETE FROM bracket_entries WHERE id = ?", entryID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		http.Error(w, "Entry not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Seeding

type SeedRequest struct {
	Method string   `json:"method"` // random, by_record, manual
	Seeds  []string `json:"seeds"`  // bot IDs in seed order (for manual)
}

func SeedBracket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bracketID := vars["id"]

	var req SeedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Get all entries
	rows, err := database.DB.Query(`
		SELECT be.id, be.bot_id, b.wins, b.losses
		FROM bracket_entries be
		JOIN bots b ON be.bot_id = b.id
		WHERE be.bracket_id = ?
	`, bracketID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type entryData struct {
		ID     string
		BotID  string
		Wins   int
		Losses int
	}

	var entries []entryData
	for rows.Next() {
		var e entryData
		rows.Scan(&e.ID, &e.BotID, &e.Wins, &e.Losses)
		entries = append(entries, e)
	}
	rows.Close() // Close before doing updates

	switch req.Method {
	case "random":
		rand.Shuffle(len(entries), func(i, j int) {
			entries[i], entries[j] = entries[j], entries[i]
		})
	case "by_record":
		sort.Slice(entries, func(i, j int) bool {
			// Sort by win percentage descending
			winPctI := float64(entries[i].Wins) / float64(max(1, entries[i].Wins+entries[i].Losses))
			winPctJ := float64(entries[j].Wins) / float64(max(1, entries[j].Wins+entries[j].Losses))
			return winPctI > winPctJ
		})
	case "manual":
		// Reorder based on provided seeds
		seedMap := make(map[string]int)
		for i, botID := range req.Seeds {
			seedMap[botID] = i + 1
		}
		sort.Slice(entries, func(i, j int) bool {
			return seedMap[entries[i].BotID] < seedMap[entries[j].BotID]
		})
	}

	// Update seeds
	for i, entry := range entries {
		seed := i + 1
		database.DB.Exec("UPDATE bracket_entries SET seed = ? WHERE id = ?", seed, entry.ID)
		database.DB.Exec("UPDATE bots SET seed = ? WHERE id = ?", seed, entry.BotID)
	}

	// Update bracket
	database.DB.Exec("UPDATE brackets SET seeding_method = ?, updated_at = ? WHERE id = ?", req.Method, time.Now(), bracketID)

	if Hub != nil {
		Hub.BroadcastBracketUpdate(bracketID, nil)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "seeded"})
}

// Generate matches for bracket

func GenerateBracketMatches(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bracketID := vars["id"]

	logging.Info("Generating bracket matches for bracket_id=%s", bracketID)
	timer := logging.NewTimer("GenerateBracketMatches")

	// Get bracket info
	var bracket models.Bracket
	err := database.DB.QueryRow(`
		SELECT id, event_id, weight_class_id, name, type, status
		FROM brackets WHERE id = ?
	`, bracketID).Scan(&bracket.ID, &bracket.EventID, &bracket.WeightClassID, &bracket.Name, &bracket.Type, &bracket.Status)

	if err != nil {
		logging.Error("Bracket not found: %s - %v", bracketID, err)
		http.Error(w, "Bracket not found", http.StatusNotFound)
		return
	}

	logging.Debug("Bracket: name=%s type=%s", bracket.Name, bracket.Type)

	// Get match time from weight class
	var matchTime int
	database.DB.QueryRow("SELECT match_time FROM weight_classes WHERE id = ?", bracket.WeightClassID).Scan(&matchTime)
	if matchTime == 0 {
		matchTime = 180
	}
	logging.Debug("Match time: %d seconds", matchTime)

	// Get seeded entries
	rows, err := database.DB.Query(`
		SELECT be.bot_id, be.seed FROM bracket_entries be
		WHERE be.bracket_id = ? ORDER BY be.seed
	`, bracketID)
	if err != nil {
		logging.Error("Failed to get bracket entries: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var bots []string
	for rows.Next() {
		var botID string
		var seed int
		rows.Scan(&botID, &seed)
		bots = append(bots, botID)
	}
	rows.Close() // Close before doing any writes

	logging.Info("Generating %s bracket with %d bots", bracket.Type, len(bots))

	if len(bots) < 2 {
		logging.Warn("Not enough bots for bracket: %d", len(bots))
		http.Error(w, "Need at least 2 bots for a bracket", http.StatusBadRequest)
		return
	}

	// Delete existing matches
	result, _ := database.DB.Exec("DELETE FROM matches WHERE bracket_id = ?", bracketID)
	if deleted, _ := result.RowsAffected(); deleted > 0 {
		logging.Debug("Deleted %d existing matches", deleted)
	}

	switch bracket.Type {
	case models.BracketTypeSingleElim:
		logging.Debug("Generating single elimination bracket")
		generateSingleElimination(bracket, bots, matchTime)
	case models.BracketTypeDoubleElim:
		logging.Debug("Generating double elimination bracket")
		generateDoubleElimination(bracket, bots, matchTime)
	case models.BracketTypeRoundRobin:
		logging.Debug("Generating round robin bracket")
		generateRoundRobin(bracket, bots, matchTime)
	default:
		logging.Error("Unknown bracket type: %s", bracket.Type)
		http.Error(w, "Unknown bracket type", http.StatusBadRequest)
		return
	}

	// Update bracket status
	database.DB.Exec("UPDATE brackets SET status = 'active', updated_at = ? WHERE id = ?", time.Now(), bracketID)

	timer.Stop()
	logging.Success("Bracket generated successfully: %s", bracket.Name)

	if Hub != nil {
		Hub.BroadcastBracketUpdate(bracketID, nil)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "generated"})
}

func generateSingleElimination(bracket models.Bracket, bots []string, matchTime int) {
	n := len(bots)
	// Pad to power of 2
	size := 1
	for size < n {
		size *= 2
	}

	// Calculate number of rounds
	numRounds := int(math.Log2(float64(size)))

	// Create seeding order (standard bracket seeding)
	seeds := bracketSeed(size)

	// Map seeds to bots (or nil for byes)
	botSlots := make([]*string, size)
	for i, seedIdx := range seeds {
		if seedIdx < n {
			botSlots[i] = &bots[seedIdx]
		}
	}

	matchNumber := 1
	matchesByRound := make(map[int][]string)

	// Generate first round matches
	for i := 0; i < size; i += 2 {
		bot1 := botSlots[i]
		bot2 := botSlots[i+1]

		matchID := uuid.New().String()

		var bot1ID, bot2ID sql.NullString
		if bot1 != nil {
			bot1ID = sql.NullString{String: *bot1, Valid: true}
		}
		if bot2 != nil {
			bot2ID = sql.NullString{String: *bot2, Valid: true}
		}

		status := models.MatchStatusPending
		var winnerID sql.NullString

		// Handle byes
		if bot1 == nil && bot2 != nil {
			winnerID = bot2ID
			status = models.MatchStatusCompleted
		} else if bot2 == nil && bot1 != nil {
			winnerID = bot1ID
			status = models.MatchStatusCompleted
		}

		database.DB.Exec(`
			INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, bot1_id, bot2_id, winner_id, status, timer_seconds, timer_remaining, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, 1, matchNumber, bot1ID, bot2ID, winnerID, status, matchTime, matchTime, time.Now(), time.Now())

		matchesByRound[1] = append(matchesByRound[1], matchID)
		matchNumber++
	}

	// Generate subsequent rounds
	for round := 2; round <= numRounds; round++ {
		prevMatches := matchesByRound[round-1]
		for i := 0; i < len(prevMatches); i += 2 {
			matchID := uuid.New().String()

			database.DB.Exec(`
				INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, status, timer_seconds, timer_remaining, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, round, matchNumber, models.MatchStatusPending, matchTime, matchTime, time.Now(), time.Now())

			// Link previous matches
			if i < len(prevMatches) {
				database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 1 WHERE id = ?", matchID, prevMatches[i])
			}
			if i+1 < len(prevMatches) {
				database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 2 WHERE id = ?", matchID, prevMatches[i+1])
			}

			matchesByRound[round] = append(matchesByRound[round], matchID)
			matchNumber++
		}
	}

	// Auto-progress byes
	progressByes(bracket.ID)
}

func generateDoubleElimination(bracket models.Bracket, bots []string, matchTime int) {
	// First generate winners bracket like single elimination
	n := len(bots)
	size := 1
	for size < n {
		size *= 2
	}

	numRounds := int(math.Log2(float64(size)))

	seeds := bracketSeed(size)

	botSlots := make([]*string, size)
	for i, seedIdx := range seeds {
		if seedIdx < n {
			botSlots[i] = &bots[seedIdx]
		}
	}

	matchNumber := 1
	winnersByRound := make(map[int][]string)
	losersByRound := make(map[int][]string)

	// Winners bracket round 1
	for i := 0; i < size; i += 2 {
		bot1 := botSlots[i]
		bot2 := botSlots[i+1]

		matchID := uuid.New().String()

		var bot1ID, bot2ID sql.NullString
		if bot1 != nil {
			bot1ID = sql.NullString{String: *bot1, Valid: true}
		}
		if bot2 != nil {
			bot2ID = sql.NullString{String: *bot2, Valid: true}
		}

		status := models.MatchStatusPending
		var winnerID sql.NullString

		if bot1 == nil && bot2 != nil {
			winnerID = bot2ID
			status = models.MatchStatusCompleted
		} else if bot2 == nil && bot1 != nil {
			winnerID = bot1ID
			status = models.MatchStatusCompleted
		}

		database.DB.Exec(`
			INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, bot1_id, bot2_id, winner_id, status, timer_seconds, timer_remaining, is_loss_bracket, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
		`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, 1, matchNumber, bot1ID, bot2ID, winnerID, status, matchTime, matchTime, time.Now(), time.Now())

		winnersByRound[1] = append(winnersByRound[1], matchID)
		matchNumber++
	}

	// Winners bracket subsequent rounds
	for round := 2; round <= numRounds; round++ {
		prevMatches := winnersByRound[round-1]
		for i := 0; i < len(prevMatches); i += 2 {
			matchID := uuid.New().String()

			database.DB.Exec(`
				INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, status, timer_seconds, timer_remaining, is_loss_bracket, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
			`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, round, matchNumber, models.MatchStatusPending, matchTime, matchTime, time.Now(), time.Now())

			if i < len(prevMatches) {
				database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 1 WHERE id = ?", matchID, prevMatches[i])
			}
			if i+1 < len(prevMatches) {
				database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 2 WHERE id = ?", matchID, prevMatches[i+1])
			}

			winnersByRound[round] = append(winnersByRound[round], matchID)
			matchNumber++
		}
	}

	// Losers bracket
	losersRound := 1
	for round := 1; round <= numRounds; round++ {
		// Losers from this winners round drop down
		winnersMatches := winnersByRound[round]

		// Create losers matches
		numLosersMatches := len(winnersMatches) / 2
		if numLosersMatches < 1 {
			numLosersMatches = 1
		}

		for i := 0; i < numLosersMatches; i++ {
			matchID := uuid.New().String()

			database.DB.Exec(`
				INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, status, timer_seconds, timer_remaining, is_loss_bracket, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)
			`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, losersRound, matchNumber, models.MatchStatusPending, matchTime, matchTime, time.Now(), time.Now())

			// Link from winners bracket
			if i*2 < len(winnersMatches) {
				database.DB.Exec("UPDATE matches SET loss_next_match_id = ? WHERE id = ?", matchID, winnersMatches[i*2])
			}
			if i*2+1 < len(winnersMatches) {
				database.DB.Exec("UPDATE matches SET loss_next_match_id = ? WHERE id = ?", matchID, winnersMatches[i*2+1])
			}

			losersByRound[losersRound] = append(losersByRound[losersRound], matchID)
			matchNumber++
		}

		// Consolidation round in losers bracket
		if len(losersByRound[losersRound]) > 1 {
			losersRound++
			prevLosers := losersByRound[losersRound-1]
			for i := 0; i < len(prevLosers); i += 2 {
				matchID := uuid.New().String()

				database.DB.Exec(`
					INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, status, timer_seconds, timer_remaining, is_loss_bracket, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?)
				`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, losersRound, matchNumber, models.MatchStatusPending, matchTime, matchTime, time.Now(), time.Now())

				if i < len(prevLosers) {
					database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 1 WHERE id = ?", matchID, prevLosers[i])
				}
				if i+1 < len(prevLosers) {
					database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 2 WHERE id = ?", matchID, prevLosers[i+1])
				}

				losersByRound[losersRound] = append(losersByRound[losersRound], matchID)
				matchNumber++
			}
		}

		losersRound++
	}

	// Grand finals
	grandFinalsID := uuid.New().String()
	database.DB.Exec(`
		INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, status, timer_seconds, timer_remaining, is_loss_bracket, fight_notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 'Grand Finals', ?, ?)
	`, grandFinalsID, bracket.ID, bracket.WeightClassID, bracket.EventID, numRounds+1, matchNumber, models.MatchStatusPending, matchTime, matchTime, time.Now(), time.Now())

	// Link winners finals to grand finals
	if len(winnersByRound[numRounds]) > 0 {
		database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 1 WHERE id = ?", grandFinalsID, winnersByRound[numRounds][0])
	}

	// Link losers finals to grand finals
	if len(losersByRound[losersRound-1]) > 0 {
		database.DB.Exec("UPDATE matches SET next_match_id = ?, next_match_slot = 2 WHERE id = ?", grandFinalsID, losersByRound[losersRound-1][0])
	}

	progressByes(bracket.ID)
}

func generateRoundRobin(bracket models.Bracket, bots []string, matchTime int) {
	n := len(bots)
	matchNumber := 1

	// Generate all pairings
	for round := 1; round <= n-1; round++ {
		for i := 0; i < n/2; i++ {
			bot1Idx := i
			bot2Idx := n - 1 - i

			if bot1Idx != bot2Idx && bot1Idx < n && bot2Idx < n {
				matchID := uuid.New().String()

				database.DB.Exec(`
					INSERT INTO matches (id, bracket_id, weight_class_id, event_id, round, match_number, bot1_id, bot2_id, status, timer_seconds, timer_remaining, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
				`, matchID, bracket.ID, bracket.WeightClassID, bracket.EventID, round, matchNumber, bots[bot1Idx], bots[bot2Idx], models.MatchStatusPending, matchTime, matchTime, time.Now(), time.Now())

				matchNumber++
			}
		}

		// Rotate bots (keep first fixed)
		if n > 2 {
			temp := bots[1]
			for i := 1; i < n-1; i++ {
				bots[i] = bots[i+1]
			}
			bots[n-1] = temp
		}
	}
}

// Standard bracket seeding order
func bracketSeed(n int) []int {
	if n <= 1 {
		return []int{0}
	}
	if n == 2 {
		return []int{0, 1}
	}

	// Standard bracket seeding algorithm
	// Seed 1 plays seed n, seed 2 plays seed n-1, etc.
	// But arranged so higher seeds meet later in the tournament
	result := make([]int, n)

	// Build the bracket order using the standard seeding pattern
	// This ensures seed 1 and 2 can only meet in the final
	order := []int{0}
	for len(order) < n {
		newOrder := make([]int, 0, len(order)*2)
		size := len(order) * 2
		for _, seed := range order {
			newOrder = append(newOrder, seed)
			newOrder = append(newOrder, size-1-seed)
		}
		order = newOrder
	}

	// Only take the first n entries
	for i := 0; i < n; i++ {
		result[i] = order[i]
	}

	return result
}

func progressByes(bracketID string) {
	// Find matches with byes that are completed
	rows, err := database.DB.Query(`
		SELECT id, winner_id, next_match_id, next_match_slot
		FROM matches
		WHERE bracket_id = ? AND status = 'completed' AND next_match_id IS NOT NULL AND winner_id IS NOT NULL
	`, bracketID)
	if err != nil {
		logging.Error("progressByes query failed: %v", err)
		return
	}

	// Collect updates first, then close cursor before executing
	type byeUpdate struct {
		winnerID    string
		nextMatchID string
		nextSlot    int
	}
	var updates []byeUpdate

	for rows.Next() {
		var matchID string
		var winnerID sql.NullString
		var nextMatchID sql.NullString
		var nextSlot int
		rows.Scan(&matchID, &winnerID, &nextMatchID, &nextSlot)

		if winnerID.Valid && nextMatchID.Valid {
			updates = append(updates, byeUpdate{
				winnerID:    winnerID.String,
				nextMatchID: nextMatchID.String,
				nextSlot:    nextSlot,
			})
		}
	}
	rows.Close() // Close before doing updates

	// Now execute updates
	for _, u := range updates {
		if u.nextSlot == 1 {
			database.DB.Exec("UPDATE matches SET bot1_id = ? WHERE id = ?", u.winnerID, u.nextMatchID)
		} else {
			database.DB.Exec("UPDATE matches SET bot2_id = ? WHERE id = ?", u.winnerID, u.nextMatchID)
		}
	}

	if len(updates) > 0 {
		logging.Debug("progressByes: advanced %d byes for bracket %s", len(updates), bracketID)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Unlock bracket for editing
func UnlockBracket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := database.DB.Exec("UPDATE brackets SET is_locked = 0, updated_at = ? WHERE id = ?", time.Now(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if Hub != nil {
		Hub.BroadcastBracketUpdate(id, nil)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "unlocked"})
}

// Lock bracket
func LockBracket(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	_, err := database.DB.Exec("UPDATE brackets SET is_locked = 1, updated_at = ? WHERE id = ?", time.Now(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if Hub != nil {
		Hub.BroadcastBracketUpdate(id, nil)
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "locked"})
}

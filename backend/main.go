package main

import (
	"log"
	"net/http"
	"os"

	"boxwatch/database"
	"boxwatch/handlers"
	"boxwatch/logging"
	ws "boxwatch/websocket"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/rs/cors"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

func main() {
	// Initialize database
	dbPath := os.Getenv("BOXWATCH_DB_PATH")
	if dbPath == "" {
		dbPath = "./data/boxwatch.db"
	}

	if err := database.Initialize(dbPath); err != nil {
		logging.Fatal("Failed to initialize database: %v", err)
	}
	defer database.Close()
	logging.Success("Database initialized: %s", dbPath)

	// Initialize WebSocket hub
	hub := ws.NewHub()
	go hub.Run()
	handlers.SetHub(hub)
	logging.Success("WebSocket hub started")

	// Setup router
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/api").Subrouter()

	// Events
	api.HandleFunc("/events", handlers.GetEvents).Methods("GET")
	api.HandleFunc("/events", handlers.CreateEvent).Methods("POST")
	api.HandleFunc("/events/{id}", handlers.GetEvent).Methods("GET")
	api.HandleFunc("/events/{id}", handlers.UpdateEvent).Methods("PUT")
	api.HandleFunc("/events/{id}", handlers.DeleteEvent).Methods("DELETE")

	// Weight Classes
	api.HandleFunc("/weight-classes", handlers.GetWeightClasses).Methods("GET")
	api.HandleFunc("/weight-classes", handlers.CreateWeightClass).Methods("POST")
	api.HandleFunc("/weight-classes/{id}", handlers.UpdateWeightClass).Methods("PUT")
	api.HandleFunc("/weight-classes/{id}", handlers.DeleteWeightClass).Methods("DELETE")

	// Teams
	api.HandleFunc("/teams", handlers.GetTeams).Methods("GET")
	api.HandleFunc("/teams", handlers.CreateTeam).Methods("POST")
	api.HandleFunc("/teams/{id}", handlers.UpdateTeam).Methods("PUT")
	api.HandleFunc("/teams/{id}", handlers.DeleteTeam).Methods("DELETE")

	// Bots
	api.HandleFunc("/bots", handlers.GetBots).Methods("GET")
	api.HandleFunc("/bots", handlers.CreateBot).Methods("POST")
	api.HandleFunc("/bots/{id}", handlers.GetBot).Methods("GET")
	api.HandleFunc("/bots/{id}", handlers.UpdateBot).Methods("PUT")
	api.HandleFunc("/bots/{id}", handlers.DeleteBot).Methods("DELETE")

	// Check-ins
	api.HandleFunc("/check-ins", handlers.GetEventCheckIns).Methods("GET")
	api.HandleFunc("/check-ins/{bot_id}", handlers.GetCheckIn).Methods("GET")
	api.HandleFunc("/check-ins/{bot_id}", handlers.UpdateCheckIn).Methods("PUT")

	// Brackets
	api.HandleFunc("/brackets", handlers.GetBrackets).Methods("GET")
	api.HandleFunc("/brackets", handlers.CreateBracket).Methods("POST")
	api.HandleFunc("/brackets/{id}", handlers.GetBracket).Methods("GET")
	api.HandleFunc("/brackets/{id}", handlers.UpdateBracket).Methods("PUT")
	api.HandleFunc("/brackets/{id}", handlers.DeleteBracket).Methods("DELETE")
	api.HandleFunc("/brackets/{id}/entries", handlers.GetBracketEntries).Methods("GET")
	api.HandleFunc("/brackets/{id}/entries", handlers.AddBracketEntry).Methods("POST")
	api.HandleFunc("/brackets/{id}/entries/{entry_id}", handlers.RemoveBracketEntry).Methods("DELETE")
	api.HandleFunc("/brackets/{id}/seed", handlers.SeedBracket).Methods("POST")
	api.HandleFunc("/brackets/{id}/generate", handlers.GenerateBracketMatches).Methods("POST")
	api.HandleFunc("/brackets/{id}/lock", handlers.LockBracket).Methods("POST")
	api.HandleFunc("/brackets/{id}/unlock", handlers.UnlockBracket).Methods("POST")

	// Matches
	api.HandleFunc("/matches", handlers.GetMatches).Methods("GET")
	api.HandleFunc("/matches/{id}", handlers.GetMatch).Methods("GET")
	api.HandleFunc("/matches/{id}", handlers.UpdateMatch).Methods("PUT")
	api.HandleFunc("/matches/{id}/control", handlers.MatchControl).Methods("POST")
	api.HandleFunc("/matches/{id}/swap", handlers.SwapMatchBots).Methods("POST")
	api.HandleFunc("/matches/{id}/set-active", handlers.SetActiveMatch).Methods("POST")

	// Judges
	api.HandleFunc("/judges", handlers.GetJudges).Methods("GET")
	api.HandleFunc("/judges", handlers.CreateJudge).Methods("POST")
	api.HandleFunc("/judges/{id}", handlers.UpdateJudge).Methods("PUT")
	api.HandleFunc("/judges/{id}", handlers.DeleteJudge).Methods("DELETE")
	api.HandleFunc("/judges/login", handlers.JudgeLogin).Methods("POST")

	// Judge Scores
	api.HandleFunc("/matches/{match_id}/scores", handlers.GetMatchScores).Methods("GET")
	api.HandleFunc("/matches/{match_id}/scores", handlers.SubmitScore).Methods("POST")
	api.HandleFunc("/matches/{match_id}/scores/summary", handlers.GetScoreSummary).Methods("GET")
	api.HandleFunc("/matches/{match_id}/scores", handlers.ClearMatchScores).Methods("DELETE")

	// Schedule
	api.HandleFunc("/schedule", handlers.GetSchedule).Methods("GET")
	api.HandleFunc("/schedule", handlers.AddToSchedule).Methods("POST")
	api.HandleFunc("/schedule/{id}", handlers.UpdateScheduleItem).Methods("PUT")
	api.HandleFunc("/schedule/{id}", handlers.RemoveFromSchedule).Methods("DELETE")
	api.HandleFunc("/schedule/{id}/status", handlers.SetScheduleStatus).Methods("PUT")
	api.HandleFunc("/schedule/reorder", handlers.ReorderSchedule).Methods("POST")
	api.HandleFunc("/schedule/generate", handlers.GenerateSchedule).Methods("POST")
	api.HandleFunc("/schedule/upcoming", handlers.GetUpcomingMatches).Methods("GET")

	// Live State
	api.HandleFunc("/live-state", handlers.GetLiveState).Methods("GET")

	// Import/Export
	api.HandleFunc("/events/{event_id}/import", handlers.ImportCSV).Methods("POST")
	api.HandleFunc("/export/bots", handlers.ExportBots).Methods("GET")

	// Sponsors
	api.HandleFunc("/sponsors", handlers.GetSponsors).Methods("GET")
	api.HandleFunc("/sponsors", handlers.CreateSponsor).Methods("POST")
	api.HandleFunc("/sponsors/{id}", handlers.UpdateSponsor).Methods("PUT")
	api.HandleFunc("/sponsors/{id}", handlers.DeleteSponsor).Methods("DELETE")

	// WebSocket endpoint
	r.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	// Serve static files (frontend)
	staticDir := os.Getenv("BOXWATCH_STATIC_DIR")
	if staticDir == "" {
		staticDir = "./static"
	}

	// Create static directory if it doesn't exist
	os.MkdirAll(staticDir, 0755)

	// Serve static files
	r.PathPrefix("/").Handler(http.StripPrefix("/", http.FileServer(http.Dir(staticDir))))

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})

	handler := c.Handler(r)

	// Add request logging middleware
	handler = logging.RequestLogger(handler)

	// Add JSON content type middleware
	handler = jsonMiddleware(handler)

	port := os.Getenv("BOXWATCH_PORT")
	if port == "" {
		port = "8080"
	}

	logging.StartupBanner(port)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set JSON content type for API routes
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			w.Header().Set("Content-Type", "application/json")
		}
		next.ServeHTTP(w, r)
	})
}

func serveWs(hub *ws.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		logging.Error("WebSocket upgrade failed: %v", err)
		return
	}

	room := r.URL.Query().Get("room")
	clientID := uuid.New().String()

	client := &ws.Client{
		ID:   clientID,
		Conn: conn,
		Send: make(chan []byte, 256),
		Hub:  hub,
		Room: room,
	}

	logging.WS("CONNECT", "client=%s room=%s ip=%s", clientID[:8], room, r.RemoteAddr)

	hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}

// Serve index.html for SPA routing
// func spaHandler(staticDir string) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		path := filepath.Join(staticDir, r.URL.Path)

// 		// Check if file exists
// 		_, err := os.Stat(path)
// 		if os.IsNotExist(err) {
// 			// Serve index.html for SPA routing
// 			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
// 			return
// 		}

// 		// Serve the file
// 		http.FileServer(http.Dir(staticDir)).ServeHTTP(w, r)
// 	})
// }

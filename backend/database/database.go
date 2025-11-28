package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Initialize(dbPath string) error {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var err error
	// Enable WAL mode, foreign keys, and busy timeout to prevent database locking
	DB, err = sql.Open("sqlite3", dbPath+"?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=10000&_synchronous=NORMAL&cache=shared")
	if err != nil {
		return err
	}

	// Configure connection pool - allow a few connections for concurrent reads
	// but SQLite will serialize writes anyway
	DB.SetMaxOpenConns(5)
	DB.SetMaxIdleConns(2)
	DB.SetConnMaxLifetime(time.Hour)

	if err = DB.Ping(); err != nil {
		return err
	}

	// Enable WAL mode explicitly (in case the pragma wasn't applied via connection string)
	if _, err := DB.Exec("PRAGMA journal_mode=WAL"); err != nil {
		log.Printf("Warning: Failed to set WAL mode: %v", err)
	}

	log.Println("Database connected successfully")
	return runMigrations()
}

func runMigrations() error {
	migrations := []string{
		// Events table
		`CREATE TABLE IF NOT EXISTS events (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT DEFAULT '',
			venue TEXT DEFAULT '',
			start_date DATETIME,
			end_date DATETIME,
			logo_url TEXT DEFAULT '',
			status TEXT DEFAULT 'draft',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,

		// Weight classes table
		`CREATE TABLE IF NOT EXISTS weight_classes (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			name TEXT NOT NULL,
			min_weight REAL DEFAULT 0,
			max_weight REAL NOT NULL,
			unit TEXT DEFAULT 'lbs',
			match_time INTEGER DEFAULT 180,
			description TEXT DEFAULT '',
			sort_order INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
		)`,

		// Teams table
		`CREATE TABLE IF NOT EXISTS teams (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			name TEXT NOT NULL,
			contact TEXT DEFAULT '',
			email TEXT DEFAULT '',
			phone TEXT DEFAULT '',
			notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
		)`,

		// Bots table
		`CREATE TABLE IF NOT EXISTS bots (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			team_id TEXT,
			weight_class_id TEXT NOT NULL,
			name TEXT NOT NULL,
			weapon_type TEXT DEFAULT '',
			image_url TEXT DEFAULT '',
			wins INTEGER DEFAULT 0,
			losses INTEGER DEFAULT 0,
			seed INTEGER DEFAULT 0,
			notes TEXT DEFAULT '',
			is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			FOREIGN KEY (team_id) REFERENCES teams(id) ON DELETE SET NULL,
			FOREIGN KEY (weight_class_id) REFERENCES weight_classes(id) ON DELETE CASCADE
		)`,

		// Check-ins table
		`CREATE TABLE IF NOT EXISTS check_ins (
			id TEXT PRIMARY KEY,
			bot_id TEXT UNIQUE NOT NULL,
			weapon_lock INTEGER DEFAULT 0,
			failsafe_test INTEGER DEFAULT 0,
			link_test INTEGER DEFAULT 0,
			weight_ok INTEGER DEFAULT 0,
			actual_weight REAL DEFAULT 0,
			compliance_notes TEXT DEFAULT '',
			is_eligible INTEGER DEFAULT 0,
			checked_in_by TEXT DEFAULT '',
			checked_in_at DATETIME,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (bot_id) REFERENCES bots(id) ON DELETE CASCADE
		)`,

		// Brackets table
		`CREATE TABLE IF NOT EXISTS brackets (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			weight_class_id TEXT NOT NULL,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			status TEXT DEFAULT 'draft',
			seeding_method TEXT DEFAULT 'manual',
			is_locked INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			FOREIGN KEY (weight_class_id) REFERENCES weight_classes(id) ON DELETE CASCADE
		)`,

		// Bracket entries table
		`CREATE TABLE IF NOT EXISTS bracket_entries (
			id TEXT PRIMARY KEY,
			bracket_id TEXT NOT NULL,
			bot_id TEXT NOT NULL,
			seed INTEGER DEFAULT 0,
			position INTEGER DEFAULT 0,
			is_eliminated INTEGER DEFAULT 0,
			loss_bracket INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (bracket_id) REFERENCES brackets(id) ON DELETE CASCADE,
			FOREIGN KEY (bot_id) REFERENCES bots(id) ON DELETE CASCADE
		)`,

		// Matches table
		`CREATE TABLE IF NOT EXISTS matches (
			id TEXT PRIMARY KEY,
			bracket_id TEXT NOT NULL,
			weight_class_id TEXT NOT NULL,
			event_id TEXT NOT NULL,
			round INTEGER DEFAULT 1,
			match_number INTEGER DEFAULT 1,
			bot1_id TEXT,
			bot2_id TEXT,
			winner_id TEXT,
			loser_id TEXT,
			outcome TEXT DEFAULT '',
			bot1_score INTEGER DEFAULT 0,
			bot2_score INTEGER DEFAULT 0,
			status TEXT DEFAULT 'pending',
			timer_seconds INTEGER DEFAULT 180,
			timer_remaining INTEGER DEFAULT 180,
			is_loss_bracket INTEGER DEFAULT 0,
			next_match_id TEXT,
			next_match_slot INTEGER DEFAULT 0,
			loss_next_match_id TEXT,
			fight_notes TEXT DEFAULT '',
			scheduled_time DATETIME,
			started_at DATETIME,
			completed_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (bracket_id) REFERENCES brackets(id) ON DELETE CASCADE,
			FOREIGN KEY (weight_class_id) REFERENCES weight_classes(id) ON DELETE CASCADE,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			FOREIGN KEY (bot1_id) REFERENCES bots(id) ON DELETE SET NULL,
			FOREIGN KEY (bot2_id) REFERENCES bots(id) ON DELETE SET NULL,
			FOREIGN KEY (winner_id) REFERENCES bots(id) ON DELETE SET NULL,
			FOREIGN KEY (loser_id) REFERENCES bots(id) ON DELETE SET NULL
		)`,

		// Judges table
		`CREATE TABLE IF NOT EXISTS judges (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			name TEXT NOT NULL,
			pin TEXT NOT NULL,
			is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
		)`,

		// Judge scores table
		`CREATE TABLE IF NOT EXISTS judge_scores (
			id TEXT PRIMARY KEY,
			match_id TEXT NOT NULL,
			judge_id TEXT NOT NULL,
			judge_name TEXT DEFAULT '',
			bot1_aggression INTEGER DEFAULT 0,
			bot1_control INTEGER DEFAULT 0,
			bot1_damage INTEGER DEFAULT 0,
			bot2_aggression INTEGER DEFAULT 0,
			bot2_control INTEGER DEFAULT 0,
			bot2_damage INTEGER DEFAULT 0,
			bot1_total INTEGER DEFAULT 0,
			bot2_total INTEGER DEFAULT 0,
			submitted_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (match_id) REFERENCES matches(id) ON DELETE CASCADE,
			FOREIGN KEY (judge_id) REFERENCES judges(id) ON DELETE CASCADE
		)`,

		// Schedule items table
		`CREATE TABLE IF NOT EXISTS schedule_items (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			match_id TEXT NOT NULL UNIQUE,
			sort_order INTEGER DEFAULT 0,
			status TEXT DEFAULT 'queued',
			estimated_time DATETIME,
			notes TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE,
			FOREIGN KEY (match_id) REFERENCES matches(id) ON DELETE CASCADE
		)`,

		// Sponsor logos table
		`CREATE TABLE IF NOT EXISTS sponsor_logos (
			id TEXT PRIMARY KEY,
			event_id TEXT NOT NULL,
			name TEXT NOT NULL,
			image_url TEXT NOT NULL,
			sort_order INTEGER DEFAULT 0,
			is_active INTEGER DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
		)`,

		// Create indexes for better performance
		`CREATE INDEX IF NOT EXISTS idx_bots_event ON bots(event_id)`,
		`CREATE INDEX IF NOT EXISTS idx_bots_weight_class ON bots(weight_class_id)`,
		`CREATE INDEX IF NOT EXISTS idx_matches_bracket ON matches(bracket_id)`,
		`CREATE INDEX IF NOT EXISTS idx_matches_status ON matches(status)`,
		`CREATE INDEX IF NOT EXISTS idx_schedule_items_event ON schedule_items(event_id)`,
		`CREATE INDEX IF NOT EXISTS idx_schedule_items_order ON schedule_items(sort_order)`,
	}

	for _, migration := range migrations {
		if _, err := DB.Exec(migration); err != nil {
			log.Printf("Migration error: %v\nSQL: %s", err, migration)
			return err
		}
	}

	log.Println("Database migrations completed")
	return nil
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}

package memory

import (
	"database/sql"
	"path/filepath"
	"time"

	"github.com/cline/cli/pkg/cli/global"
	_ "github.com/mattn/go-sqlite3"
)

const (
	dbFilename = "agent_memory.db"
)

// Episode represents a single memory of a completed task.
type Episode struct {
	ID        int64
	Timestamp time.Time
	Prompt    string
	Outcome   string
	Learnings string
}

var db *sql.DB

// Initialize sets up the database connection and creates the necessary tables.
func Initialize() error {
	configDir, err := global.GetConfigDir()
	if err != nil {
		return err
	}
	dbPath := filepath.Join(configDir, dbFilename)

	database, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}
	db = database

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS episodes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			timestamp INTEGER NOT NULL,
			prompt TEXT NOT NULL,
			outcome TEXT NOT NULL,
			learnings TEXT
		);
	`)
	return err
}

// RecordEpisode saves a new episode to the memory database.
func RecordEpisode(episode Episode) error {
	_, err := db.Exec(`
		INSERT INTO episodes (timestamp, prompt, outcome, learnings)
		VALUES (?, ?, ?, ?);
	`, episode.Timestamp.Unix(), episode.Prompt, episode.Outcome, episode.Learnings)
	return err
}

// ListEpisodes retrieves all episodes from the memory database.
func ListEpisodes() ([]Episode, error) {
	rows, err := db.Query(`
		SELECT id, timestamp, prompt, outcome, learnings
		FROM episodes
		ORDER BY timestamp DESC;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var episodes []Episode
	for rows.Next() {
		var episode Episode
		var timestamp int64
		if err := rows.Scan(&episode.ID, &timestamp, &episode.Prompt, &episode.Outcome, &episode.Learnings); err != nil {
			return nil, err
		}
		episode.Timestamp = time.Unix(timestamp, 0)
		episodes = append(episodes, episode)
	}
	return episodes, nil
}

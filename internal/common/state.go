package common

import (
	"log"
	"os"

	"github.com/Lekuruu/osutp/internal/database"
	"gorm.io/gorm"
)

type State struct {
	Config     *Config
	Database   *gorm.DB
	Logger     *Logger
	Extensions map[string]any
}

func (state *State) Close() {
	if state == nil || state.Database == nil {
		return
	}

	if err := state.Database.Exec("PRAGMA optimize;").Error; err != nil && state.Logger != nil {
		state.Logger.Logf("Failed to optimize database: %v", err)
	}

	if state.Config != nil && state.Config.Database.EnableWAL {
		if err := state.Database.Exec("PRAGMA wal_checkpoint(FULL);").Error; err != nil && state.Logger != nil {
			state.Logger.Logf("Failed to checkpoint database WAL: %v", err)
		}
	}

	db, err := state.Database.DB()
	if err != nil {
		return
	}
	db.Close()
}

func NewState() *State {
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
		return nil
	}

	// Ensure data path exists
	if err := os.MkdirAll(".data", os.ModePerm); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
		return nil
	}

	db, err := database.CreateSession(config.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
		return nil
	}

	return &State{
		Logger:     NewLogger("osutp"),
		Config:     config,
		Database:   db,
		Extensions: make(map[string]any),
	}
}

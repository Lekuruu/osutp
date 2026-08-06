package database

import (
	"log"
	"os"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func CreateSession(config DatabaseConfig) (*gorm.DB, error) {
	gormLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	// Build DSN with configurable parameters
	journalMode := config.JournalMode
	if !config.EnableWAL {
		journalMode = "DELETE"
	}

	dsn := buildDatabaseDSN(config, journalMode)

	db, err := gorm.Open(openDatabase(config, dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, err
	}

	// Configure connection pool with values from config
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	success := false
	defer func() {
		if !success {
			sqlDB.Close()
		}
	}()

	sqlDB.SetMaxOpenConns(config.MaxOpenConns)
	sqlDB.SetMaxIdleConns(config.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(config.ConnMaxLifetime) * time.Second)

	var models = []any{
		&Page{},
		&Changelog{},
		&Beatmap{},
		&Player{},
		&Score{},
	}

	err = db.AutoMigrate(models...)
	if err != nil {
		return nil, err
	}

	err = CreateIndexes(db)
	if err != nil {
		return nil, err
	}
	if err := db.Exec("PRAGMA optimize=0x10002;").Error; err != nil {
		return nil, err
	}

	success = true
	return db, nil
}

func CreateIndexes(db *gorm.DB) error {
	indexStatements := []string{
		// Remove duplicate scores, keeping only the best one per player and beatmap
		`DELETE FROM scores
		 WHERE id IN (
			 SELECT id
			 FROM (
				 SELECT id,
					ROW_NUMBER() OVER (
						PARTITION BY player_id, beatmap_id
						ORDER BY total_tp DESC, total_score DESC, accuracy DESC, max_combo DESC, amount_miss ASC, created_at DESC, id ASC
					) AS row_number
				 FROM scores
			 )
			 WHERE row_number > 1
		 );`,

		`CREATE INDEX IF NOT EXISTS idx_scores_player_beatmap
		 ON scores (player_id, beatmap_id);`,

		`CREATE INDEX IF NOT EXISTS idx_beatmaps_star_rating
		 ON beatmaps (json_extract(difficulty_attributes, '$.0.StarRating'));`,

		`CREATE INDEX IF NOT EXISTS idx_beatmaps_speed_stars
		 ON beatmaps (json_extract(difficulty_attributes, '$.0.SpeedStars'));`,

		`CREATE INDEX IF NOT EXISTS idx_beatmaps_aim_stars
		 ON beatmaps (json_extract(difficulty_attributes, '$.0.AimStars'));`,

		`CREATE INDEX IF NOT EXISTS idx_players_country_total_tp
		 ON players (country, total_tp DESC);`,
	}

	for _, stmt := range indexStatements {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}

	return nil
}

func PreloadQuery(database *gorm.DB, preload []string) *gorm.DB {
	result := database

	for _, p := range preload {
		result = result.Preload(p)
	}

	return result
}

package database

import (
	"database/sql"
	"fmt"
	"sync"

	"github.com/mattn/go-sqlite3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const sqliteDriverPrefix = "osutp-sqlite3"

var (
	sqliteDriverMutex       sync.Mutex
	registeredSQLiteDrivers = make(map[string]struct{})
)

func openDatabase(config DatabaseConfig, dsn string) gorm.Dialector {
	driverName := fmt.Sprintf(
		"%s-wal-%t-%d",
		sqliteDriverPrefix,
		config.EnableWAL,
		config.WALAutoCheckpoint,
	)
	sqliteDriverMutex.Lock()

	if _, registered := registeredSQLiteDrivers[driverName]; !registered {
		walAutoCheckpoint := config.WALAutoCheckpoint
		enableWAL := config.EnableWAL

		sql.Register(driverName, &sqlite3.SQLiteDriver{
			ConnectHook: func(conn *sqlite3.SQLiteConn) error {
				if enableWAL {
					// Set the journal mode to WAL
					if _, err := conn.Exec(
						fmt.Sprintf("PRAGMA wal_autocheckpoint = %d;", walAutoCheckpoint),
						nil,
					); err != nil {
						return err
					}
				}

				// Set mmap_size to 64MB and temp_store to MEMORY for better performance
				if _, err := conn.Exec("PRAGMA mmap_size = 67108864;", nil); err != nil {
					return err
				}
				_, err := conn.Exec("PRAGMA temp_store = MEMORY;", nil)
				return err
			},
		})
		registeredSQLiteDrivers[driverName] = struct{}{}
	}
	sqliteDriverMutex.Unlock()

	return sqlite.New(sqlite.Config{
		DriverName: driverName,
		DSN:        dsn,
	})
}

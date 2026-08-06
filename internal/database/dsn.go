package database

import (
	"net/url"
	"strconv"
	"strings"
)

func buildDatabaseDSN(config DatabaseConfig, journalMode string) string {
	options := url.Values{}
	options.Set("_journal_mode", journalMode)
	options.Set("_busy_timeout", strconv.Itoa(config.BusyTimeout))
	options.Set("_foreign_keys", "on")
	options.Set("_synchronous", config.Synchronous)
	options.Set("_cache_size", strconv.Itoa(config.CacheSize))
	options.Set("cache", config.CacheMode)
	options.Set("_loc", "auto")

	return appendDatabaseOptions(config.Path, options)
}

func appendDatabaseOptions(path string, options url.Values) string {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	if strings.HasSuffix(path, "?") || strings.HasSuffix(path, "&") {
		separator = ""
	}

	return path + separator + options.Encode()
}

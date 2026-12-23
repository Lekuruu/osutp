package importers

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Lekuruu/osutp/internal/common"
	"github.com/Lekuruu/osutp/internal/services"
	"github.com/Lekuruu/osutp/internal/updaters"
)

// RunImportLoop runs a full beatmap import immediately on
// startup and then repeats after the configured interval
func RunImportLoop(ctx context.Context, importer Importer, state *common.State) {
	interval := state.Config.Importer.Interval

	for {
		func() {
			defer func() {
				if r := recover(); r != nil {
					state.Logger.Logf("Recovered from panic during import: %v", r)
				}
			}()

			RunBeatmapImport(ctx, importer, state)
		}()

		if interval <= 0 {
			return
		}

		state.Logger.Logf("Next scheduled import in %s", interval)
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func RunBeatmapImport(ctx context.Context, importer Importer, state *common.State) {
	maxConcurrentPages := max(state.Config.Importer.ConcurrentPages, 1)
	importedAnyBatch := false

	state.Logger.Logf(
		"Starting %s import (concurrent pages: %d)",
		state.Config.Importer.Type, maxConcurrentPages,
	)

	for firstPage := 0; ; firstPage += maxConcurrentPages {
		if ctx.Err() != nil {
			return
		}

		type result struct {
			page   int
			amount int
			err    error
		}

		results := make(chan result, maxConcurrentPages)
		var wg sync.WaitGroup

		for offset := range maxConcurrentPages {
			page := firstPage + offset

			wg.Go(func() {
				var amount int
				var err error

				defer func() {
					if r := recover(); r != nil {
						err = fmt.Errorf("panic while importing page %d: %v", page, r)
					}
					results <- result{
						page:   page,
						amount: amount,
						err:    err,
					}
				}()

				amount, err = importer.ImportBeatmapsByDifficulty(page, state)
			})
		}

		wg.Wait()
		close(results)

		reachedEnd := false
		successfulPages := 0

		for result := range results {
			if result.err != nil {
				state.Logger.Logf(
					"Error occurred while importing page %d: %v",
					result.page, result.err,
				)
				continue
			}
			successfulPages++

			if result.amount == 0 {
				reachedEnd = true
			}
		}

		if successfulPages == 0 {
			state.Logger.Logf(
				"All %d pages in batch starting at page %d failed",
				maxConcurrentPages, firstPage,
			)
			if importedAnyBatch {
				updateRatings(state)
			}
			return
		}

		importedAnyBatch = true

		if reachedEnd {
			break
		}

		// Update rankings after each batch of pages
		updateRatings(state)
	}

	// Final ranking update once the full import completes
	updateRatings(state)

	state.Logger.Log("Import completed.")
}

func updateRatings(state *common.State) {
	if err := updaters.UpdatePlayerRatings(state); err != nil {
		state.Logger.Logf("Error updating player ratings: %v", err)
		return
	}
	services.UpdatePageLastUpdated("players", time.Now(), state)
}

package routes

import (
	"bytes"
	"net/http"
	"strconv"

	"github.com/Lekuruu/osutp/internal/common"
	osu "github.com/Lekuruu/osutp/pkg/osu"
	"github.com/Lekuruu/osutp/pkg/straingraphs"
)

type beatmapFileReceiver interface {
	FetchBeatmapFile(beatmapID int) ([]byte, error)
}

type httpStatusCode interface {
	StatusCode() int
}

func StraingraphImage(ctx *common.Context) {
	beatmapID, err := strconv.Atoi(ctx.Vars["bid"])
	if err != nil {
		http.Error(ctx.Response, "invalid beatmap id", http.StatusNotFound)
		return
	}

	importer, ok := ctx.State.Extensions["importer"].(beatmapFileReceiver)
	if !ok {
		http.Error(ctx.Response, "beatmap importer unavailable", http.StatusInternalServerError)
		return
	}

	file, err := importer.FetchBeatmapFile(beatmapID)
	if err != nil {
		if statusErr, ok := err.(httpStatusCode); ok && statusErr.StatusCode() == http.StatusNotFound {
			http.Error(ctx.Response, "beatmap not found", http.StatusNotFound)
			return
		}
		http.Error(ctx.Response, "failed to fetch beatmap file", http.StatusBadGateway)
		return
	}
	// TODO: consider beatmap file caching

	beatmap, err := osu.ParseBytes(file)
	if err != nil {
		http.Error(ctx.Response, "failed to parse beatmap file", http.StatusUnprocessableEntity)
		return
	}

	var output bytes.Buffer
	if err := straingraphs.EncodePNG(&output, &beatmap, GetModsFromQuery(ctx)); err != nil {
		http.Error(ctx.Response, "failed to render straingraph", http.StatusUnprocessableEntity)
		return
	}

	ctx.Response.Header().Set("Content-Type", "image/png")
	ctx.Response.Header().Set("Cache-Control", "no-store")
	ctx.Response.Write(output.Bytes())
}

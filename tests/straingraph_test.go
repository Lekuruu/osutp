package tests

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	osu "github.com/Lekuruu/osutp/pkg/osu"
	"github.com/Lekuruu/osutp/pkg/straingraphs"
)

func TestStraingraphAirman(t *testing.T) {
	renderStraingraphFixture(t, "airman", "difficulty_test_airman.osu")
}

func TestStraingraphFreedomDive(t *testing.T) {
	renderStraingraphFixture(t, "freedomdive", "difficulty_test_freedomdive.osu")
}

func TestStraingraphRemoteControl(t *testing.T) {
	renderStraingraphFixture(t, "remotecontrol", "difficulty_test_remotecontrol.osu")
}

func renderStraingraphFixture(t *testing.T, mapName, beatmapFile string) {
	t.Helper()

	beatmap, err := osu.ParseFile(beatmapFile)
	if err != nil {
		t.Fatalf("failed to parse beatmap: %v", err)
	}

	var encoded bytes.Buffer
	if err := straingraphs.EncodePNG(&encoded, &beatmap, 0); err != nil {
		t.Fatalf("failed to encode straingraph: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(encoded.Bytes()))
	if err != nil {
		t.Fatalf("failed to decode generated PNG: %v", err)
	}
	if got := img.Bounds().Size(); got.X != 780 || got.Y != 120 {
		t.Fatalf("image size = %dx%d, want 780x120", got.X, got.Y)
	}

	outputPath := "straingraph_" + mapName + ".png"
	if err := os.WriteFile(outputPath, encoded.Bytes(), 0644); err != nil {
		t.Fatalf("failed to write %s: %v", outputPath, err)
	}
}

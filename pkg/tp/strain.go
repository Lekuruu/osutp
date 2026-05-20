package tp

import (
	"math"

	osu "github.com/Lekuruu/osutp/pkg/osu"
)

// StrainPoint is one calculated speed/aim sample on the beatmap timeline.
type StrainPoint struct {
	Time  float64
	Speed float64
	Aim   float64
}

// StrainData contains the raw strain timeline used by graph renderers.
type StrainData struct {
	Points      []StrainPoint
	MaxSpeed    float64
	MaxAim      float64
	Duration    float64
	TimeRate    float64
	ObjectCount int
}

// CalculateStrainData calculates the raw speed and aim strain timeline.
func CalculateStrainData(beatmap *osu.Beatmap, mods uint32) (*StrainData, error) {
	tpHitObjects, adjustment, err := prepareTpHitObjects(beatmap, mods)
	if err != nil {
		return nil, err
	}

	data := &StrainData{
		Points:      make([]StrainPoint, 0, len(tpHitObjects)),
		TimeRate:    adjustment.TimeRate,
		ObjectCount: len(tpHitObjects),
	}

	for _, object := range tpHitObjects {
		sampleTime := float64(object.HitObject.StartTime) / adjustment.TimeRate / 1000.0
		speed := object.Strains[int(DifficultyTypeSpeed)]
		aim := object.Strains[int(DifficultyTypeAim)]

		data.Points = append(data.Points, StrainPoint{
			Time:  sampleTime,
			Speed: speed,
			Aim:   aim,
		})
		data.MaxSpeed = math.Max(data.MaxSpeed, speed)
		data.MaxAim = math.Max(data.MaxAim, aim)

		endTime := getEndTime(object.HitObject)
		data.Duration = math.Max(data.Duration, float64(endTime)/adjustment.TimeRate/1000.0)
	}

	if data.Duration <= 0 && len(data.Points) > 0 {
		data.Duration = data.Points[len(data.Points)-1].Time
	}
	if data.Duration <= 0 {
		data.Duration = 1
	}

	return data, nil
}

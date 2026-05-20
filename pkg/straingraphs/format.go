package straingraphs

import (
	"math"
	"strconv"
)

func formatFactor(value float64) string {
	return strconv.FormatFloat(value, 'f', 2, 64)
}

func formatTimeline(value float64) string {
	minutes := int(value) / 60
	seconds := int(value) % 60
	return strconv.Itoa(minutes) + ":" + strconv.FormatInt(int64(seconds/10), 10) + strconv.FormatInt(int64(seconds%10), 10)
}

func appendStrainPoint(series []Point, point Point, decayBase float64) []Point {
	if len(series) == 0 {
		return append(series, point)
	}

	previous := series[len(series)-1]
	gap := point.Time - previous.Time
	if gap <= breakGapThreshold {
		return append(series, point)
	}

	decayUntil := math.Min(gap-breakTailPadding, breakDecayDuration)
	for elapsed := breakDecayStep; elapsed < decayUntil; elapsed += breakDecayStep {
		series = append(series, Point{
			Time:  previous.Time + elapsed,
			Value: previous.Value * math.Pow(decayBase, elapsed),
		})
	}

	if gap > breakTailPadding {
		elapsed := gap - breakTailPadding
		series = append(series, Point{
			Time:  point.Time - breakTailPadding,
			Value: previous.Value * math.Pow(decayBase, elapsed),
		})
	}

	return append(series, point)
}

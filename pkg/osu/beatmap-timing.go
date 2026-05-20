package osu

import "math"

// Compute the total time and the draining time of the beatmap.
func (b *Beatmap) computeDuration() {
	totalBreakTime := 0
	for _, bt := range b.BreakTimes {
		totalBreakTime += bt.EndTime - bt.StartTime
	}

	if len(b.HitObjects) > 0 {
		var (
			firstObj = b.HitObjects[0]
			lastObj  = b.HitObjects[len(b.HitObjects)-1]
		)
		b.TotalTime = int(math.Trunc(float64(lastObj.StartTime) / 1000))
		b.DrainingTime = int(math.Trunc(float64(lastObj.StartTime-firstObj.StartTime) / 1000))
	}
}

// Browse objects and compute max combo.
func (b *Beatmap) computeMaxCombo() {
	maxCombo := 0
	timingIndex := 0
	beatLength := 0.0
	sliderVelocityMultiplier := 1.0

	if len(b.TimingPoints) > 0 {
		beatLength = b.TimingPoints[0].BeatLength
	}

	for _, h := range b.HitObjects {
		// Advance timing points until the current hit object is within timing point's offset
		for timingIndex < len(b.TimingPoints) && b.TimingPoints[timingIndex].Offset <= float64(h.StartTime) {
			// Update the beat length if we have a timing change / velocity is 1 (i.e. not inherited)
			timingPoint := b.TimingPoints[timingIndex]
			if timingPoint.TimingChange || timingPoint.Velocity == 1 {
				beatLength = timingPoint.BeatLength
			}
			// Update the slider velocity multiplier to the current timing point's velocity
			sliderVelocityMultiplier = timingPoint.Velocity
			timingIndex++
		}

		// Apply combos based on the hit object type
		switch h.ObjectName {
		case "circle", "spinner":
			maxCombo++
		case "slider":
			maxCombo += b.sliderMaxCombo(h, beatLength, sliderVelocityMultiplier)
		}
	}
	b.MaxCombo = maxCombo
}

func (b *Beatmap) sliderMaxCombo(h HitObject, beatLength, sliderVelocityMultiplier float64) int {
	spanCount := h.RepeatCount
	if spanCount <= 0 {
		spanCount = 1
	}

	// Slider head + one endpoint per span
	// For repeated sliders, intermediate endpoints are repeats and the last endpoint is the tail
	maxCombo := spanCount + 1
	if b.SliderTickRate <= 0 || beatLength <= 0 || h.PixelLength <= 0 {
		return maxCombo
	}

	sliderVelocityMultiplier = math.Max(0.1, math.Min(10, sliderVelocityMultiplier))
	scoringDistance := 100 * b.SliderMultiplier * sliderVelocityMultiplier

	tickDistance := scoringDistance / b.SliderTickRate
	if tickDistance <= 0 {
		return maxCombo
	}

	velocity := scoringDistance / beatLength
	minDistanceFromEnd := velocity * 10

	ticksPerSpan := 0
	for distance := tickDistance; distance <= h.PixelLength; distance += tickDistance {
		if distance >= h.PixelLength-minDistanceFromEnd {
			break
		}
		ticksPerSpan++
	}

	return maxCombo + ticksPerSpan*spanCount
}

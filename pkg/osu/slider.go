package osu

import (
	"math"
	"strconv"
	"strings"
	"sync"
)

var sliderPathCache sync.Map

func getSliderEndPoint(sliderType string, sliderLength float64, points []Point) Point {
	return PointAtSliderDistance(sliderType, sliderLength, points)
}

// PositionAtTime returns the clickable position of a hit object at the given
// timestamp. Non-slider hit objects always resolve to their start position.
func PositionAtTime(hitObject HitObject, time int) Point {
	if hitObject.ObjectName != "slider" || len(hitObject.Points) < 2 || hitObject.RepeatCount <= 0 {
		return hitObject.Position
	}
	if hitObject.Duration <= 0 || hitObject.PixelLength <= 0 {
		return PointAtSliderDistance(hitObject.CurveType, hitObject.PixelLength, hitObject.Points)
	}

	elapsed := float64(time - hitObject.StartTime)
	if elapsed <= 0 {
		return hitObject.Position
	}
	if elapsed >= float64(hitObject.Duration) {
		if hitObject.RepeatCount%2 == 0 {
			return hitObject.Position
		}
		return PointAtSliderDistance(hitObject.CurveType, hitObject.PixelLength, hitObject.Points)
	}

	spanDuration := float64(hitObject.Duration) / float64(hitObject.RepeatCount)
	if spanDuration <= 0 {
		return hitObject.Position
	}

	span := int(elapsed / spanDuration)
	if span >= hitObject.RepeatCount {
		span = hitObject.RepeatCount - 1
	}
	progress := (elapsed - float64(span)*spanDuration) / spanDuration
	if span%2 == 1 {
		progress = 1 - progress
	}
	return PointAtSliderDistance(hitObject.CurveType, hitObject.PixelLength*progress, hitObject.Points)
}

// PointAtSliderDistance resolves a point along a slider curve at an osu!pixel
// distance from the curve start.
func PointAtSliderDistance(sliderType string, sliderLength float64, points []Point) Point {
	if len(points) < 2 {
		return Point{}
	}
	if sliderLength <= 0 {
		return points[0]
	}

	switch sliderType {
	default:
		return Point{}
	case "linear":
		return pointAtPathDistance(sliderType, points, sliderLength)
	case "catmull":
		return pointAtPathDistance(sliderType, points, sliderLength)
	case "bezier":
		return pointAtPathDistance(sliderType, points, sliderLength)
	case "pass-through":
		if len(points) < 3 {
			return pointAtPathDistance("bezier", points, sliderLength)
		}
		if len(points) > 3 {
			return PointAtSliderDistance("bezier", sliderLength, points)
		}
		var (
			p1 = points[0]
			p2 = points[1]
			p3 = points[2]
		)
		if (p1.Y == p2.Y && p2.Y == p3.Y) || (p1.X == p2.X && p2.X == p3.X) {
			// 3 aligned points have no curve circle
			return pointAtPathDistance("bezier", points, sliderLength)
		}
		circumCircle := getCircumCircle(p1, p2, p3)
		if circumCircle.R == 0 || math.IsNaN(circumCircle.R) || math.IsInf(circumCircle.R, 0) {
			return pointAtPathDistance("bezier", points, sliderLength)
		}
		radians := sliderLength / circumCircle.R
		if isLeft(p1, p2, p3) {
			radians *= -1
		}
		return rotate(circumCircle.C, p1, radians)
	}
}

func pointAtPathDistance(sliderType string, points []Point, sliderLength float64) Point {
	path := cachedSliderPath(sliderType, points)
	if len(path) == 0 {
		return Point{}
	}
	point, _, _ := pointAtDistanceArray(path, sliderLength)
	return point
}

func cachedSliderPath(sliderType string, points []Point) []Point {
	key := sliderPathKey(sliderType, points)
	if cached, ok := sliderPathCache.Load(key); ok {
		return cached.([]Point)
	}

	path := buildSliderPath(sliderType, points)
	sliderPathCache.Store(key, path)
	return path
}

func sliderPathKey(sliderType string, points []Point) string {
	var b strings.Builder
	b.WriteString(sliderType)
	for _, point := range points {
		b.WriteByte('|')
		b.WriteString(strconv.FormatFloat(point.X, 'f', 3, 64))
		b.WriteByte(':')
		b.WriteString(strconv.FormatFloat(point.Y, 'f', 3, 64))
	}
	return b.String()
}

func buildSliderPath(sliderType string, points []Point) []Point {
	switch sliderType {
	case "linear":
		path := make([]Point, len(points))
		copy(path, points)
		return path
	case "catmull":
		c := newCatmull(points)
		return arrayValues(c.Pos())
	case "bezier":
		return bezierPath(points)
	default:
		return nil
	}
}

func bezierPath(points []Point) []Point {
	pts := make([]Point, len(points))
	copy(pts, points)

	path := make([]Point, 0)
	for len(pts) > 1 {
		split := len(pts)
		for i := 1; i < len(pts); i++ {
			if pts[i] == pts[i-1] {
				split = i
				break
			}
		}
		if split <= 1 {
			pts = pts[1:]
			continue
		}

		b := newBezier(pts[:split])
		span := arrayValues(b.Pos())
		if len(path) > 0 && len(span) > 0 && path[len(path)-1] == span[0] {
			span = span[1:]
		}
		path = append(path, span...)

		if split == len(pts) {
			break
		}
		pts = pts[split:]
	}

	return path
}

// Get coordinates of a point in a circle, given the center, a startpoint and a distance in radians
func rotate(c Point, p Point, r float64) Point {
	var (
		cos = math.Cos(r)
		sin = math.Sin(r)
	)
	return Point{
		(cos * (p.X - c.X)) - (sin * (p.Y - c.Y)) + c.X,
		(sin * (p.X - c.X)) + (cos * (p.Y - c.Y)) + c.Y,
	}
}

// Checks if C is on left side of [AB]
func isLeft(a, b, c Point) bool {
	return ((b.X-a.X)*(c.Y-a.Y) - (b.Y-a.Y)*(c.X-a.X)) < 0
}

type circle struct {
	C Point   // Circle center
	R float64 // Circle radius
}

// Squares a number
func sq(x float64) float64 { return x * x }

// Gets circle circumventing 3 points
func getCircumCircle(a, b, c Point) circle {
	D := 2 * (a.X*(b.Y-c.Y) + b.X*(c.Y-a.Y) + c.X*(a.Y-b.Y))
	var (
		Ux = ((sq(a.X)+sq(a.Y))*(b.Y-c.Y) + (sq(b.X)+sq(b.Y))*(c.Y-a.Y) + (sq(c.X)+sq(c.Y))*(a.Y-b.Y)) / D
		Uy = ((sq(a.X)+sq(a.Y))*(c.X-b.X) + (sq(b.X)+sq(b.Y))*(a.X-c.X) + (sq(c.X)+sq(c.Y))*(b.X-a.X)) / D
	)
	return circle{Point{Ux, Uy}, math.Sqrt(sq(Ux-a.X) + sq(Uy-a.Y))}
}

package utils

import (
	"math"
	"math/rand"
	"time"
)

const (
	EarthRadiusKm = 6371.0
)

var rng = rand.New(rand.NewSource(time.Now().UnixNano()))

func HaversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	lat1Rad := degreesToRadians(lat1)
	lat2Rad := degreesToRadians(lat2)
	deltaLat := degreesToRadians(lat2 - lat1)
	deltaLng := degreesToRadians(lng2 - lng1)

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadiusKm * c
}

func degreesToRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}

func RandomDrift(lat, lng, maxDriftMeters float64) (float64, float64) {
	driftLat := (maxDriftMeters / 111000) * (2*rng.Float64() - 1)
	driftLng := (maxDriftMeters / (111000 * math.Cos(degreesToRadians(lat)))) * (2*rng.Float64() - 1)
	return lat + driftLat, lng + driftLng
}

func GenerateRandomPoint(centerLat, centerLng, radiusKm float64) (float64, float64) {
	r := radiusKm * math.Sqrt(rng.Float64())
	theta := 2 * math.Pi * rng.Float64()

	latOffset := r * math.Cos(theta) / 111.0
	lngOffset := r * math.Sin(theta) / (111.0 * math.Cos(degreesToRadians(centerLat)))

	return centerLat + latOffset, centerLng + lngOffset
}

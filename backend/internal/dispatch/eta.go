package dispatch

import (
	"time"

	"delivery-dispatch/internal/utils"
)

type ETAService struct {
	baseSpeed float64
}

func NewETAService() *ETAService {
	return &ETAService{
		baseSpeed: 15.0,
	}
}

func (s *ETAService) EstimateTravelTime(distanceKm float64, currentTime time.Time, zone string) time.Duration {
	adjustedSpeed := s.getAdjustedSpeed(currentTime, zone)
	if adjustedSpeed <= 0 {
		adjustedSpeed = s.baseSpeed
	}

	hours := distanceKm / adjustedSpeed
	return time.Duration(hours * float64(time.Hour))
}

func (s *ETAService) getAdjustedSpeed(currentTime time.Time, zone string) float64 {
	speed := s.baseSpeed

	hour := currentTime.Hour()

	if hour > 11 && hour < 13 {
		speed *= 0.7
	} else if hour > 17 && hour < 19 {
		speed *= 0.75
	}

	if zone == "Business" {
		speed *= 0.8
	}

	return speed
}

func (s *ETAService) EstimateArrivalTime(
	startLat, startLng float64,
	endLat, endLng float64,
	currentTime time.Time,
	zone string,
) (time.Time, float64) {
	distance := utils.HaversineDistance(startLat, startLng, endLat, endLng)
	travelTime := s.EstimateTravelTime(distance, currentTime, zone)
	return currentTime.Add(travelTime), distance
}

func (s *ETAService) CheckNearTimeout(eta time.Time, promisedTime time.Time, threshold time.Duration) bool {
	if eta.After(promisedTime) {
		return false
	}
	return promisedTime.Sub(eta) < threshold
}

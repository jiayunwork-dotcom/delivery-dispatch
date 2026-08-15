package dispatch

import (
	"math"
	"testing"
	"time"

	"delivery-dispatch/internal/utils"
)

func TestCheckNearTimeout_OverdueIsTimeout(t *testing.T) {
	s := NewETAService()
	promised := time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)
	eta := promised.Add(5 * time.Minute)
	if !s.CheckNearTimeout(eta, promised, 10*time.Minute) {
		t.Fatal("eta after promised time should be near timeout")
	}
}

func TestGetAdjustedSpeed_LunchHourEleven(t *testing.T) {
	s := NewETAService()
	at := time.Date(2024, 6, 1, 11, 0, 0, 0, time.UTC)
	got := s.getAdjustedSpeed(at, "")
	want := 15.0 * 0.7
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("11:00 speed=%v, want %v", got, want)
	}
}

func TestHaversineDistance_KnownCities(t *testing.T) {
	// Beijing ~ Shanghai, roughly 1067 km
	d := utils.HaversineDistance(39.9042, 116.4074, 31.2304, 121.4737)
	if d < 900 || d > 1300 {
		t.Fatalf("Beijing-Shanghai distance=%v km, want around 1067", d)
	}
}

func TestGetAdjustedSpeed_EveningHourSeventeen(t *testing.T) {
	s := NewETAService()
	at := time.Date(2024, 6, 1, 17, 0, 0, 0, time.UTC)
	got := s.getAdjustedSpeed(at, "")
	want := 15.0 * 0.75
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("17:00 speed=%v, want %v", got, want)
	}
}

func TestGetAdjustedSpeed_BusinessZone(t *testing.T) {
	s := NewETAService()
	at := time.Date(2024, 6, 1, 9, 0, 0, 0, time.UTC)
	got := s.getAdjustedSpeed(at, "business")
	want := 15.0 * 0.8
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("business zone speed=%v, want %v", got, want)
	}
}

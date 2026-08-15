package services

import (
	"fmt"
	"math"
	"math/rand"
	"time"

	"delivery-dispatch/internal/models"
)

type DispatchRunner interface {
	RunDispatch() error
}

type SimulatorService struct {
	orderService   *OrderService
	riderService   *RiderService
	dispatchRunner DispatchRunner
	running        bool
}

func NewSimulatorService() *SimulatorService {
	return &SimulatorService{
		orderService: NewOrderService(),
		riderService: NewRiderService(),
		running:      false,
	}
}

func (s *SimulatorService) SetDispatchRunner(runner DispatchRunner) {
	s.dispatchRunner = runner
}

type SimulatorConfig struct {
	OrdersPerMinute     float64
	CenterLat           float64
	CenterLng           float64
	RadiusKm            float64
	NumRiders           int
	Hotspots            []Hotspot
	PeakHours           []PeakHour
}

type Hotspot struct {
	Lat    float64
	Lng    float64
	Radius float64
	Weight float64
}

type PeakHour struct {
	StartHour   int
	EndHour     int
	Multiplier  float64
}

func (s *SimulatorService) GenerateOrder(config SimulatorConfig) (*models.Order, error) {
	now := time.Now()
	pickupLat, pickupLng := s.generatePoint(config)
	deliveryLat, deliveryLng := s.generatePoint(config)

	priority := s.generatePriority()
	promisedMinutes := 30 + rand.Intn(31)
	weight := 1 + rand.Intn(3)

	orderNo := fmt.Sprintf("ORD%d%06d", now.Unix(), rand.Intn(1000000))
	zone := getZoneByCoordinates(pickupLat, pickupLng)

	return s.orderService.CreateOrder(
		orderNo,
		pickupLat, pickupLng,
		fmt.Sprintf("Pickup Address %.4f, %.4f", pickupLat, pickupLng),
		deliveryLat, deliveryLng,
		fmt.Sprintf("Delivery Address %.4f, %.4f", deliveryLat, deliveryLng),
		priority,
		weight,
		zone,
		promisedMinutes,
	)
}

func (s *SimulatorService) generatePoint(config SimulatorConfig) (float64, float64) {
	if len(config.Hotspots) > 0 && rand.Float64() < 0.7 {
		totalWeight := 0.0
		for _, h := range config.Hotspots {
			totalWeight += h.Weight
		}
		r := rand.Float64() * totalWeight
		cumulative := 0.0
		for _, h := range config.Hotspots {
			cumulative += h.Weight
			if r <= cumulative {
				return s.generatePointInCircle(h.Lat, h.Lng, h.Radius)
			}
		}
	}
	return s.generatePointInCircle(config.CenterLat, config.CenterLng, config.RadiusKm)
}

func (s *SimulatorService) generatePointInCircle(centerLat, centerLng, radiusKm float64) (float64, float64) {
	r := radiusKm * math.Sqrt(rand.Float64())
	theta := 2 * math.Pi * rand.Float64()

	latOffset := r * math.Cos(theta) / 111.0
	lngOffset := r * math.Sin(theta) / (111.0 * math.Cos(centerLat*math.Pi/180))

	return centerLat + latOffset, centerLng + lngOffset
}

func (s *SimulatorService) generatePriority() models.OrderPriority {
	r := rand.Float64()
	if r < 0.05 {
		return models.PriorityVIP
	} else if r < 0.15 {
		return models.PriorityUrgent
	}
	return models.PriorityNormal
}

func (s *SimulatorService) GenerateRiders(config SimulatorConfig) error {
	for i := 0; i < config.NumRiders; i++ {
		lat, lng := s.generatePointInCircle(config.CenterLat, config.CenterLng, config.RadiusKm)
		zone := getZoneByCoordinates(lat, lng)
		rider, err := s.riderService.CreateRider(
			fmt.Sprintf("Rider %d", i+1),
			fmt.Sprintf("138%08d", rand.Intn(100000000)),
			5,
			zone,
			lat, lng,
		)
		if err != nil {
			return err
		}
		s.riderService.GoOnline(rider.ID)
	}
	return nil
}

func (s *SimulatorService) Start(config SimulatorConfig) {
	if s.running {
		return
	}
	s.running = true

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for s.running {
			<-ticker.C
			rate := s.getCurrentRate(config)
			if rand.Float64() < rate/60.0 {
				s.GenerateOrder(config)
			}
		}
	}()

	if s.dispatchRunner != nil {
		go func() {
			dispatchTicker := time.NewTicker(10 * time.Second)
			defer dispatchTicker.Stop()

			for s.running {
				<-dispatchTicker.C
				s.dispatchRunner.RunDispatch()
			}
		}()
	}

	go func() {
		gpsTicker := time.NewTicker(5 * time.Second)
		defer gpsTicker.Stop()

		for s.running {
			<-gpsTicker.C
			riders, _ := s.riderService.GetOnlineRiders()
			for _, rider := range riders {
				s.riderService.SimulateRiderMovement(rider.ID)
			}
		}
	}()

	go func() {
		orderTicker := time.NewTicker(8 * time.Second)
		defer orderTicker.Stop()

		for s.running {
			<-orderTicker.C
			s.simulateOrderProgress()
		}
	}()
}

func (s *SimulatorService) simulateOrderProgress() {
	orders, err := s.orderService.GetAllOrders(nil)
	if err != nil {
		return
	}

	for _, order := range orders {
		if order.RiderID == nil {
			continue
		}

		switch order.Status {
		case models.OrderAssigned:
			if rand.Float64() < 0.4 {
				s.orderService.StartPicking(order.ID)
			}
		case models.OrderPicking:
			if rand.Float64() < 0.5 {
				s.orderService.StartDelivering(order.ID)
			}
		case models.OrderDelivering:
			if rand.Float64() < 0.6 {
				s.orderService.CompleteDelivery(order.ID)
			}
		}
	}
}

func (s *SimulatorService) Stop() {
	s.running = false
}

func (s *SimulatorService) getCurrentRate(config SimulatorConfig) float64 {
	now := time.Now()
	hour := now.Hour()

	baseRate := config.OrdersPerMinute

	for _, peak := range config.PeakHours {
		if hour >= peak.StartHour && hour < peak.EndHour {
			return baseRate * peak.Multiplier
		}
	}

	return baseRate
}

func (s *SimulatorService) IsRunning() bool {
	return s.running
}

var zoneBounds = map[string]struct {
	minLat, maxLat, minLng, maxLng float64
}{
	"zone_a": {39.88, 39.92, 116.38, 116.42},
	"zone_b": {39.88, 39.92, 116.42, 116.46},
	"zone_c": {39.84, 39.88, 116.38, 116.42},
	"zone_d": {39.88, 39.92, 116.46, 116.50},
	"zone_e": {39.84, 39.88, 116.42, 116.46},
	"zone_f": {39.80, 39.84, 116.38, 116.42},
	"zone_g": {39.88, 39.92, 116.50, 116.54},
	"zone_h": {39.84, 39.88, 116.46, 116.50},
	"zone_i": {39.80, 39.84, 116.42, 116.46},
}

func getZoneByCoordinates(lat, lng float64) string {
	for zone, bounds := range zoneBounds {
		if lat >= bounds.minLat && lat <= bounds.maxLat &&
			lng >= bounds.minLng && lng <= bounds.maxLng {
			return zone
		}
	}

	nearestZone := "zone_a"
	minDistance := math.Inf(1)
	for zone, bounds := range zoneBounds {
		centerLat := (bounds.minLat + bounds.maxLat) / 2
		centerLng := (bounds.minLng + bounds.maxLng) / 2
		dist := math.Sqrt(math.Pow(lat-centerLat, 2) + math.Pow(lng-centerLng, 2))
		if dist < minDistance {
			minDistance = dist
			nearestZone = zone
		}
	}
	return nearestZone
}

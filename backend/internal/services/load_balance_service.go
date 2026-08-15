package services

import (
	"fmt"
	"log"
	"math"
	"time"

	"delivery-dispatch/internal/config"
	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/models"
	"delivery-dispatch/internal/utils"

	"github.com/google/uuid"
)

type LoadBalanceService struct {
	cfg           config.LoadBalanceConfig
	orderService  *OrderService
	riderService  *RiderService
	alertService  *AlertService
	zoneAdjacency map[string][]string
}

func NewLoadBalanceService() *LoadBalanceService {
	cfg := config.Load().LoadBalance
	return &LoadBalanceService{
		cfg:           cfg,
		orderService:  NewOrderService(),
		riderService:  NewRiderService(),
		alertService:  NewAlertService(),
		zoneAdjacency: initZoneAdjacency(),
	}
}

func initZoneAdjacency() map[string][]string {
	return map[string][]string{
		"zone_a": {"zone_b", "zone_c"},
		"zone_b": {"zone_a", "zone_d", "zone_e"},
		"zone_c": {"zone_a", "zone_e", "zone_f"},
		"zone_d": {"zone_b", "zone_g"},
		"zone_e": {"zone_b", "zone_c", "zone_h"},
		"zone_f": {"zone_c", "zone_i"},
		"zone_g": {"zone_d", "zone_h"},
		"zone_h": {"zone_e", "zone_g", "zone_i"},
		"zone_i": {"zone_f", "zone_h"},
	}
}

func (s *LoadBalanceService) normalizeZones() {
	var pendingOrders []models.Order
	database.DB.Where("status = ? AND (zone = '' OR zone = 'default')", models.OrderPending).
		Find(&pendingOrders)
	for _, order := range pendingOrders {
		zone := getZoneByCoordinates(order.PickupLat, order.PickupLng)
		database.DB.Model(&order).Update("zone", zone)
	}

	var riders []models.Rider
	database.DB.Where("status IN ? AND delivery_zone = ''",
		[]models.RiderStatus{models.RiderIdle, models.RiderDelivering}).
		Find(&riders)
	for _, rider := range riders {
		zone := getZoneByCoordinates(rider.CurrentLat, rider.CurrentLng)
		database.DB.Model(&rider).Update("delivery_zone", zone)
	}
}

func (s *LoadBalanceService) AnalyzeZoneLoads() ([]models.ZoneLoad, error) {
	s.normalizeZones()

	var zones []string
	if err := database.DB.Model(&models.Order{}).
		Where("status = ?", models.OrderPending).
		Distinct("zone").
		Pluck("zone", &zones).Error; err != nil {
		return nil, err
	}

	var riderZones []string
	if err := database.DB.Model(&models.Rider{}).
		Where("status IN ?", []models.RiderStatus{models.RiderIdle, models.RiderDelivering}).
		Distinct("delivery_zone").
		Pluck("delivery_zone", &riderZones).Error; err != nil {
		return nil, err
	}

	zoneSet := make(map[string]bool)
	for _, z := range zones {
		if z != "" && z != "default" {
			zoneSet[z] = true
		}
	}
	for _, z := range riderZones {
		if z != "" {
			zoneSet[z] = true
		}
	}

	for zone := range s.zoneAdjacency {
		zoneSet[zone] = true
	}

	zoneLoads := make([]models.ZoneLoad, 0)
	for zone := range zoneSet {
		load, err := s.calculateZoneLoad(zone)
		if err != nil {
			log.Printf("Error calculating load for zone %s: %v", zone, err)
			continue
		}
		zoneLoads = append(zoneLoads, load)
	}

	return zoneLoads, nil
}

func (s *LoadBalanceService) calculateZoneLoad(zone string) (models.ZoneLoad, error) {
	var pendingOrders int64
	if err := database.DB.Model(&models.Order{}).
		Where("zone = ? AND status = ?", zone, models.OrderPending).
		Count(&pendingOrders).Error; err != nil {
		return models.ZoneLoad{}, err
	}

	var onlineRiders int64
	if err := database.DB.Model(&models.Rider{}).
		Where("delivery_zone = ? AND status IN ?", zone,
			[]models.RiderStatus{models.RiderIdle, models.RiderDelivering}).
		Count(&onlineRiders).Error; err != nil {
		return models.ZoneLoad{}, err
	}

	var idleRiders int64
	if err := database.DB.Model(&models.Rider{}).
		Where("delivery_zone = ? AND status = ?", zone, models.RiderIdle).
		Count(&idleRiders).Error; err != nil {
		return models.ZoneLoad{}, err
	}

	loadRatio := 0.0
	if onlineRiders > 0 {
		loadRatio = float64(pendingOrders) / float64(onlineRiders)
	}

	status := models.ZoneLoadNormal
	if loadRatio >= s.cfg.OverloadThreshold {
		status = models.ZoneLoadOverload
	} else if loadRatio >= s.cfg.WarningThreshold {
		status = models.ZoneLoadWarning
	}

	return models.ZoneLoad{
		Zone:          zone,
		PendingOrders: int(pendingOrders),
		OnlineRiders:  int(onlineRiders),
		LoadRatio:     loadRatio,
		Status:        status,
		IdleRiders:    int(idleRiders),
	}, nil
}

func (s *LoadBalanceService) DetectOverloadZones(zoneLoads []models.ZoneLoad) []models.ZoneLoad {
	var overloadZones []models.ZoneLoad
	for _, zl := range zoneLoads {
		if zl.Status == models.ZoneLoadOverload {
			overloadZones = append(overloadZones, zl)
		}
	}
	return overloadZones
}

func (s *LoadBalanceService) DetectIdleZones(zoneLoads []models.ZoneLoad) []models.ZoneLoad {
	var idleZones []models.ZoneLoad
	for _, zl := range zoneLoads {
		if zl.LoadRatio <= s.cfg.IdleThreshold && zl.IdleRiders > 0 {
			idleZones = append(idleZones, zl)
		}
	}
	return idleZones
}

func (s *LoadBalanceService) GenerateDispatchSuggestions(overloadZone models.ZoneLoad, zoneLoads []models.ZoneLoad) ([]models.DispatchSuggestion, error) {
	adjacentZones, exists := s.zoneAdjacency[overloadZone.Zone]
	if !exists {
		return nil, fmt.Errorf("no adjacency data for zone %s", overloadZone.Zone)
	}

	idleZoneMap := make(map[string]models.ZoneLoad)
	for _, zl := range zoneLoads {
		if zl.LoadRatio <= s.cfg.IdleThreshold && zl.IdleRiders > 0 {
			idleZoneMap[zl.Zone] = zl
		}
	}

	var availableRiders []models.Rider
	for _, adjZone := range adjacentZones {
		if _, isIdle := idleZoneMap[adjZone]; isIdle {
			riders, err := s.getIdleRidersInZone(adjZone)
			if err != nil {
				log.Printf("Error getting idle riders for zone %s: %v", adjZone, err)
				continue
			}
			availableRiders = append(availableRiders, riders...)
		}
	}

	if len(availableRiders) == 0 {
		return nil, nil
	}

	overloadCenter, err := s.getZoneCenter(overloadZone.Zone)
	if err != nil {
		return nil, err
	}

	scoredRiders := make([]struct {
		rider    models.Rider
		distance float64
		score    float64
	}, len(availableRiders))

	for i, rider := range availableRiders {
		distance := utils.HaversineDistance(
			rider.CurrentLat, rider.CurrentLng,
			overloadCenter.Lat, overloadCenter.Lng,
		)

		loadScore := 1.0 - float64(rider.CurrentLoad)/float64(rider.MaxCapacity)
		distanceScore := 1.0 / (distance + 0.1)
		score := loadScore*0.6 + distanceScore*0.4

		scoredRiders[i] = struct {
			rider    models.Rider
			distance float64
			score    float64
		}{rider, distance, score}
	}

	for i := range scoredRiders {
		for j := i + 1; j < len(scoredRiders); j++ {
			if scoredRiders[j].score > scoredRiders[i].score {
				scoredRiders[i], scoredRiders[j] = scoredRiders[j], scoredRiders[i]
			}
		}
	}

	neededRiders := int(math.Ceil(
		float64(overloadZone.PendingOrders)/s.cfg.OverloadThreshold - float64(overloadZone.OnlineRiders),
	))
	if neededRiders < 1 {
		neededRiders = 1
	}
	if neededRiders > len(scoredRiders) {
		neededRiders = len(scoredRiders)
	}

	var suggestions []models.DispatchSuggestion
	for i := 0; i < neededRiders; i++ {
		sr := scoredRiders[i]
		suggestion := models.DispatchSuggestion{
			ID:        uuid.New(),
			FromZone:  sr.rider.DeliveryZone,
			ToZone:    overloadZone.Zone,
			RiderID:   sr.rider.ID,
			RiderName: sr.rider.Name,
			Distance:  sr.distance,
			RiderLoad: sr.rider.CurrentLoad,
			CreatedAt: time.Now(),
			Message: fmt.Sprintf("建议调度骑手 [%s] 从 [%s] 前往 [%s] 区域支援，距离 %.1f km",
				sr.rider.Name, sr.rider.DeliveryZone, overloadZone.Zone, sr.distance),
		}
		suggestions = append(suggestions, suggestion)

		_, err := s.alertService.CreateAlert(
			models.AlertDispatch,
			models.SeverityMedium,
			suggestion.Message,
			nil,
			&sr.rider.ID,
		)
		if err != nil {
			log.Printf("Error creating dispatch alert: %v", err)
		}
	}

	return suggestions, nil
}

func (s *LoadBalanceService) getIdleRidersInZone(zone string) ([]models.Rider, error) {
	var riders []models.Rider
	err := database.DB.Where("delivery_zone = ? AND status = ?", zone, models.RiderIdle).
		Find(&riders).Error
	return riders, err
}

func (s *LoadBalanceService) getZoneCenter(zone string) (models.Location, error) {
	var orders []models.Order
	err := database.DB.Where("zone = ? AND status = ?", zone, models.OrderPending).
		Limit(20).Find(&orders).Error
	if err != nil {
		return models.Location{}, err
	}

	if len(orders) == 0 {
		var rider models.Rider
		err := database.DB.Where("delivery_zone = ?", zone).First(&rider).Error
		if err != nil {
			return models.Location{}, err
		}
		return models.Location{Lat: rider.CurrentLat, Lng: rider.CurrentLng}, nil
	}

	var sumLat, sumLng float64
	for _, order := range orders {
		sumLat += order.PickupLat
		sumLng += order.PickupLng
	}
	count := float64(len(orders))
	return models.Location{Lat: sumLat / count, Lng: sumLng / count}, nil
}

func (s *LoadBalanceService) RunLoadAnalysis() ([]models.ZoneLoad, []models.DispatchSuggestion, error) {
	zoneLoads, err := s.AnalyzeZoneLoads()
	if err != nil {
		return nil, nil, err
	}

	overloadZones := s.DetectOverloadZones(zoneLoads)
	if len(overloadZones) == 0 {
		return zoneLoads, nil, nil
	}

	var allSuggestions []models.DispatchSuggestion
	for _, overloadZone := range overloadZones {
		suggestions, err := s.GenerateDispatchSuggestions(overloadZone, zoneLoads)
		if err != nil {
			log.Printf("Error generating suggestions for zone %s: %v", overloadZone.Zone, err)
			continue
		}
		allSuggestions = append(allSuggestions, suggestions...)
	}

	return zoneLoads, allSuggestions, nil
}

func (s *LoadBalanceService) GetScanInterval() time.Duration {
	return time.Duration(s.cfg.ScanInterval) * time.Second
}

func (s *LoadBalanceService) GetZoneBounds() map[string]map[string]float64 {
	return map[string]map[string]float64{
		"zone_a": {"min_lat": 39.88, "max_lat": 39.92, "min_lng": 116.38, "max_lng": 116.42},
		"zone_b": {"min_lat": 39.88, "max_lat": 39.92, "min_lng": 116.42, "max_lng": 116.46},
		"zone_c": {"min_lat": 39.84, "max_lat": 39.88, "min_lng": 116.38, "max_lng": 116.42},
		"zone_d": {"min_lat": 39.88, "max_lat": 39.92, "min_lng": 116.46, "max_lng": 116.50},
		"zone_e": {"min_lat": 39.84, "max_lat": 39.88, "min_lng": 116.42, "max_lng": 116.46},
		"zone_f": {"min_lat": 39.80, "max_lat": 39.84, "min_lng": 116.38, "max_lng": 116.42},
		"zone_g": {"min_lat": 39.88, "max_lat": 39.92, "min_lng": 116.50, "max_lng": 116.54},
		"zone_h": {"min_lat": 39.84, "max_lat": 39.88, "min_lng": 116.46, "max_lng": 116.50},
		"zone_i": {"min_lat": 39.80, "max_lat": 39.84, "min_lng": 116.42, "max_lng": 116.46},
	}
}

package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/models"
	"delivery-dispatch/internal/utils"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RiderService struct{}

func NewRiderService() *RiderService {
	return &RiderService{}
}

func (s *RiderService) CreateRider(name, phone string, maxCapacity int, deliveryZone string, lat, lng float64) (*models.Rider, error) {
	now := time.Now()
	rider := &models.Rider{
		Name:           name,
		Phone:          phone,
		Status:         models.RiderOffline,
		CurrentLat:     lat,
		CurrentLng:     lng,
		MaxCapacity:    maxCapacity,
		CurrentLoad:    0,
		DeliveryZone:   deliveryZone,
		TodayOrders:    0,
		LastGPSUpdate:  &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := database.DB.Create(rider).Error; err != nil {
		return nil, err
	}

	return rider, nil
}

func (s *RiderService) GetRider(id uuid.UUID) (*models.Rider, error) {
	var rider models.Rider
	if err := database.DB.First(&rider, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &rider, nil
}

func (s *RiderService) GetAllRiders() ([]models.Rider, error) {
	var riders []models.Rider
	if err := database.DB.Find(&riders).Error; err != nil {
		return nil, err
	}
	return riders, nil
}

func (s *RiderService) GetOnlineRiders() ([]models.Rider, error) {
	var riders []models.Rider
	if err := database.DB.Where("status IN ?", []models.RiderStatus{models.RiderIdle, models.RiderDelivering}).Find(&riders).Error; err != nil {
		return nil, err
	}
	return riders, nil
}

func (s *RiderService) GoOnline(id uuid.UUID) (*models.Rider, error) {
	rider, err := s.GetRider(id)
	if err != nil {
		return nil, err
	}

	rider.Status = models.RiderIdle
	now := time.Now()
	rider.UpdatedAt = now
	rider.LastGPSUpdate = &now

	if err := database.DB.Save(rider).Error; err != nil {
		return nil, err
	}

	s.cacheRiderLocation(rider)
	return rider, nil
}

func (s *RiderService) GoOffline(id uuid.UUID) (*models.Rider, error) {
	rider, err := s.GetRider(id)
	if err != nil {
		return nil, err
	}

	rider.Status = models.RiderOffline
	rider.UpdatedAt = time.Now()

	if err := database.DB.Save(rider).Error; err != nil {
		return nil, err
	}

	s.removeCachedRider(id)
	return rider, nil
}

func (s *RiderService) SetResting(id uuid.UUID, resting bool) (*models.Rider, error) {
	rider, err := s.GetRider(id)
	if err != nil {
		return nil, err
	}

	if resting {
		rider.Status = models.RiderResting
	} else {
		rider.Status = models.RiderIdle
	}
	rider.UpdatedAt = time.Now()

	if err := database.DB.Save(rider).Error; err != nil {
		return nil, err
	}

	return rider, nil
}

func (s *RiderService) UpdateLocation(id uuid.UUID, lat, lng float64) error {
	now := time.Now()

	result := database.DB.Model(&models.Rider{}).Where("id = ?", id).Updates(map[string]interface{}{
		"current_lat":    lat,
		"current_lng":    lng,
		"last_gps_update": now,
		"updated_at":     now,
	})

	if result.Error != nil {
		return result.Error
	}

	rider := &models.Rider{
		ID:            id,
		CurrentLat:    lat,
		CurrentLng:    lng,
		LastGPSUpdate: &now,
	}
	s.cacheRiderLocation(rider)

	return nil
}

func (s *RiderService) GetRiderLocation(id uuid.UUID) (float64, float64, error) {
	ctx := context.Background()
	key := fmt.Sprintf("rider:location:%s", id.String())

	data, err := database.RedisClient.Get(ctx, key).Result()
	if err == redis.Nil {
		rider, err := s.GetRider(id)
		if err != nil {
			return 0, 0, err
		}
		return rider.CurrentLat, rider.CurrentLng, nil
	} else if err != nil {
		return 0, 0, err
	}

	var loc models.Location
	if err := json.Unmarshal([]byte(data), &loc); err != nil {
		return 0, 0, err
	}

	return loc.Lat, loc.Lng, nil
}

func (s *RiderService) cacheRiderLocation(rider *models.Rider) {
	ctx := context.Background()
	key := fmt.Sprintf("rider:location:%s", rider.ID.String())

	loc := models.Location{
		Lat: rider.CurrentLat,
		Lng: rider.CurrentLng,
	}

	data, _ := json.Marshal(loc)
	database.RedisClient.Set(ctx, key, data, 5*time.Minute)
}

func (s *RiderService) removeCachedRider(id uuid.UUID) {
	ctx := context.Background()
	key := fmt.Sprintf("rider:location:%s", id.String())
	database.RedisClient.Del(ctx, key)
}

func (s *RiderService) GetRiderActiveOrders(riderID uuid.UUID) ([]models.Order, error) {
	var orders []models.Order
	if err := database.DB.Where("rider_id = ? AND status IN ?", riderID,
		[]models.OrderStatus{models.OrderAssigned, models.OrderPicking, models.OrderDelivering}).Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *RiderService) UpdateRiderLoad(riderID uuid.UUID) error {
	var count int64
	database.DB.Model(&models.Order{}).Where("rider_id = ? AND status IN ?", riderID,
		[]models.OrderStatus{models.OrderAssigned, models.OrderPicking, models.OrderDelivering}).Count(&count)

	return database.DB.Model(&models.Rider{}).Where("id = ?", riderID).Update("current_load", count).Error
}

func (s *RiderService) SimulateRiderMovement(riderID uuid.UUID) error {
	rider, err := s.GetRider(riderID)
	if err != nil {
		return err
	}

	if rider.Status != models.RiderIdle && rider.Status != models.RiderDelivering {
		return nil
	}

	newLat, newLng := utils.RandomDrift(rider.CurrentLat, rider.CurrentLng, 50)
	return s.UpdateLocation(riderID, newLat, newLng)
}

func (s *RiderService) CheckOfflineRiders(timeout time.Duration) ([]models.Rider, error) {
	cutoff := time.Now().Add(-timeout)
	var offlineRiders []models.Rider

	if err := database.DB.Where("status IN ? AND last_gps_update < ?",
		[]models.RiderStatus{models.RiderIdle, models.RiderDelivering}, cutoff).
		Find(&offlineRiders).Error; err != nil {
		return nil, err
	}

	return offlineRiders, nil
}

func (s *RiderService) GetRiderRoute(riderID uuid.UUID) ([]models.RoutePoint, error) {
	var points []models.RoutePoint
	if err := database.DB.Where("rider_id = ? AND visited = ?", riderID, false).
		Order("sequence ASC").Find(&points).Error; err != nil {
		return nil, err
	}
	return points, nil
}

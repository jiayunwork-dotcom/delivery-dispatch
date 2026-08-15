package services

import (
	"fmt"
	"time"

	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrderService struct{}

func NewOrderService() *OrderService {
	return &OrderService{}
}

func (s *OrderService) CreateOrder(
	orderNo string,
	pickupLat, pickupLng float64,
	pickupAddress string,
	deliveryLat, deliveryLng float64,
	deliveryAddress string,
	priority models.OrderPriority,
	weight int,
	zone string,
	promisedMinutes int,
) (*models.Order, error) {
	now := time.Now()
	order := &models.Order{
		OrderNo:         orderNo,
		Status:          models.OrderPending,
		PickupLat:       pickupLat,
		PickupLng:       pickupLng,
		PickupAddress:   pickupAddress,
		DeliveryLat:     deliveryLat,
		DeliveryLng:     deliveryLng,
		DeliveryAddress: deliveryAddress,
		OrderTime:       now,
		PromisedTime:    now.Add(time.Duration(promisedMinutes) * time.Minute),
		Priority:        priority,
		Weight:          weight,
		FailedAssignCount: 0,
		Zone:            zone,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := database.DB.Create(order).Error; err != nil {
		return nil, err
	}

	return order, nil
}

func (s *OrderService) GetOrder(id uuid.UUID) (*models.Order, error) {
	var order models.Order
	if err := database.DB.First(&order, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrderService) GetPendingOrders() ([]models.Order, error) {
	var orders []models.Order
	if err := database.DB.Where("status = ?", models.OrderPending).
		Order("priority DESC, order_time ASC").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *OrderService) GetAllOrders(status *models.OrderStatus) ([]models.Order, error) {
	var orders []models.Order
	query := database.DB
	if status != nil {
		query = query.Where("status = ?", *status)
	}
	if err := query.Order("created_at DESC").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *OrderService) AssignOrder(orderID, riderID uuid.UUID) error {
	now := time.Now()

	result := database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", orderID, models.OrderPending).
		Updates(map[string]interface{}{
			"status":      models.OrderAssigned,
			"rider_id":    riderID,
			"assigned_at": now,
			"updated_at":  now,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("order not found or not pending")
	}

	riderService := NewRiderService()
	return riderService.UpdateRiderLoad(riderID)
}

func (s *OrderService) StartPicking(orderID uuid.UUID) error {
	now := time.Now()
	return database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", orderID, models.OrderAssigned).
		Updates(map[string]interface{}{
			"status":     models.OrderPicking,
			"picked_at":  now,
			"updated_at": now,
		}).Error
}

func (s *OrderService) StartDelivering(orderID uuid.UUID) error {
	now := time.Now()
	return database.DB.Model(&models.Order{}).
		Where("id = ? AND status = ?", orderID, models.OrderPicking).
		Updates(map[string]interface{}{
			"status":     models.OrderDelivering,
			"updated_at": now,
		}).Error
}

func (s *OrderService) CompleteDelivery(orderID uuid.UUID) error {
	order, err := s.GetOrder(orderID)
	if err != nil {
		return err
	}

	now := time.Now()
	if err := database.DB.Model(&models.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":       models.OrderDelivered,
			"delivered_at": now,
			"updated_at":   now,
		}).Error; err != nil {
		return err
	}

	if order.RiderID != nil {
		riderService := NewRiderService()
		riderService.UpdateRiderLoad(*order.RiderID)

		database.DB.Model(&models.Rider{}).
			Where("id = ?", *order.RiderID).
			UpdateColumn("today_orders", gorm.Expr("today_orders + 1"))
	}

	return nil
}

func (s *OrderService) CancelOrder(orderID uuid.UUID) error {
	order, err := s.GetOrder(orderID)
	if err != nil {
		return err
	}

	now := time.Now()
	if err := database.DB.Model(&models.Order{}).
		Where("id = ?", orderID).
		Updates(map[string]interface{}{
			"status":     models.OrderCancelled,
			"updated_at": now,
		}).Error; err != nil {
		return err
	}

	if order.RiderID != nil {
		riderService := NewRiderService()
		riderService.UpdateRiderLoad(*order.RiderID)

		database.DB.Where("rider_id = ? AND order_id = ?", order.RiderID, orderID).Delete(&models.RoutePoint{})
	}

	return nil
}

func (s *OrderService) IncrementFailedAssign(orderID uuid.UUID) (int, error) {
	var order models.Order
	if err := database.DB.First(&order, "id = ?", orderID).Error; err != nil {
		return 0, err
	}

	order.FailedAssignCount++
	order.UpdatedAt = time.Now()

	if err := database.DB.Save(&order).Error; err != nil {
		return 0, err
	}

	return order.FailedAssignCount, nil
}

func (s *OrderService) ReassignOrdersForRider(riderID uuid.UUID) error {
	now := time.Now()

	var orders []models.Order
	if err := database.DB.Where("rider_id = ? AND status IN ?", riderID,
		[]models.OrderStatus{models.OrderAssigned, models.OrderPicking, models.OrderDelivering}).
		Find(&orders).Error; err != nil {
		return err
	}

	for _, order := range orders {
		if err := database.DB.Model(&order).Updates(map[string]interface{}{
			"status":      models.OrderPending,
			"rider_id":    nil,
			"assigned_at": nil,
			"updated_at":  now,
		}).Error; err != nil {
			return err
		}
	}

	database.DB.Where("rider_id = ?", riderID).Delete(&models.RoutePoint{})

	return nil
}

func (s *OrderService) GetTimeoutOrders() ([]models.Order, error) {
	now := time.Now()
	var orders []models.Order

	if err := database.DB.Where("status IN ? AND promised_time < ?",
		[]models.OrderStatus{models.OrderAssigned, models.OrderPicking, models.OrderDelivering}, now).
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *OrderService) GetNearTimeoutOrders(threshold time.Duration) ([]models.Order, error) {
	cutoff := time.Now().Add(threshold)
	var orders []models.Order

	if err := database.DB.Where("status IN ? AND promised_time < ? AND promised_time > ?",
		[]models.OrderStatus{models.OrderAssigned, models.OrderPicking, models.OrderDelivering},
		cutoff, time.Now()).
		Find(&orders).Error; err != nil {
		return nil, err
	}

	return orders, nil
}

func (s *OrderService) TransferOrder(orderID, fromRiderID, toRiderID uuid.UUID) error {
	tx := database.DB.Begin()

	if err := tx.Model(&models.Order{}).
		Where("id = ? AND rider_id = ?", orderID, fromRiderID).
		Update("rider_id", toRiderID).Error; err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Where("rider_id = ? AND order_id = ?", fromRiderID, orderID).
		Delete(&models.RoutePoint{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	riderService := NewRiderService()
	riderService.UpdateRiderLoad(fromRiderID)
	riderService.UpdateRiderLoad(toRiderID)

	tx.Commit()
	return nil
}

func (s *OrderService) ManualAssign(orderID, riderID uuid.UUID) error {
	order, err := s.GetOrder(orderID)
	if err != nil {
		return err
	}

	if order.RiderID != nil {
		if err := database.DB.Where("rider_id = ? AND order_id = ?", order.RiderID, orderID).
			Delete(&models.RoutePoint{}).Error; err != nil {
			return err
		}
	}

	return s.AssignOrder(orderID, riderID)
}

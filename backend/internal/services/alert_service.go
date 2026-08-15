package services

import (
	"time"

	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/models"

	"github.com/google/uuid"
)

type AlertService struct{}

func NewAlertService() *AlertService {
	return &AlertService{}
}

func (s *AlertService) CreateAlert(
	alertType models.AlertType,
	severity models.AlertSeverity,
	message string,
	orderID *uuid.UUID,
	riderID *uuid.UUID,
) (*models.Alert, error) {
	alert := &models.Alert{
		AlertType:    alertType,
		Severity:     severity,
		Message:      message,
		OrderID:      orderID,
		RiderID:      riderID,
		Acknowledged: false,
		CreatedAt:    time.Now(),
	}

	if err := database.DB.Create(alert).Error; err != nil {
		return nil, err
	}

	return alert, nil
}

func (s *AlertService) GetActiveAlerts() ([]models.Alert, error) {
	var alerts []models.Alert
	err := database.DB.Where("acknowledged = ?", false).
		Order("created_at DESC").
		Find(&alerts).Error
	return alerts, err
}

func (s *AlertService) AcknowledgeAlert(alertID uuid.UUID) error {
	return database.DB.Model(&models.Alert{}).
		Where("id = ?", alertID).
		Update("acknowledged", true).Error
}

func (s *AlertService) CheckTimeoutOrders() error {
	orderService := NewOrderService()
	orders, err := orderService.GetTimeoutOrders()
	if err != nil {
		return err
	}

	for _, order := range orders {
		existingAlert := &models.Alert{}
		result := database.DB.Where("order_id = ? AND alert_type = ? AND acknowledged = ?",
			order.ID, models.AlertTimeout, false).First(existingAlert)

		if result.Error != nil {
			_, err := s.CreateAlert(
				models.AlertTimeout,
				models.SeverityHigh,
				"Order timeout: "+order.OrderNo,
				&order.ID,
				order.RiderID,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *AlertService) CheckNearTimeoutOrders(threshold time.Duration) error {
	orderService := NewOrderService()
	orders, err := orderService.GetNearTimeoutOrders(threshold)
	if err != nil {
		return err
	}

	for _, order := range orders {
		existingAlert := &models.Alert{}
		result := database.DB.Where("order_id = ? AND alert_type = ? AND acknowledged = ?",
			order.ID, models.AlertNearTimeout, false).First(existingAlert)

		if result.Error != nil {
			_, err := s.CreateAlert(
				models.AlertNearTimeout,
				models.SeverityMedium,
				"Order near timeout: "+order.OrderNo,
				&order.ID,
				order.RiderID,
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *AlertService) CheckOfflineRiders() error {
	riderService := NewRiderService()
	riders, err := riderService.CheckOfflineRiders(2 * time.Minute)
	if err != nil {
		return err
	}

	for _, rider := range riders {
		existingAlert := &models.Alert{}
		result := database.DB.Where("rider_id = ? AND alert_type = ? AND acknowledged = ?",
			rider.ID, models.AlertRiderOffline, false).First(existingAlert)

		if result.Error != nil {
			_, err := s.CreateAlert(
				models.AlertRiderOffline,
				models.SeverityHigh,
				"Rider offline: "+rider.Name,
				nil,
				&rider.ID,
			)
			if err != nil {
				return err
			}

			orderService := NewOrderService()
			orderService.ReassignOrdersForRider(rider.ID)

			rider.Status = models.RiderOffline
			rider.UpdatedAt = time.Now()
			database.DB.Save(&rider)
		}
	}

	return nil
}

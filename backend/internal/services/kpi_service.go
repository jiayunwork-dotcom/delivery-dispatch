package services

import (
	"time"

	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/models"
)

type KPIService struct{}

func NewKPIService() *KPIService {
	return &KPIService{}
}

type RealtimeKPI struct {
	OnTimeRate        float64 `json:"on_time_rate"`
	AvgDeliveryTime   float64 `json:"avg_delivery_time"`
	AvgRiderLoad      float64 `json:"avg_rider_load"`
	AvgWaitTime       float64 `json:"avg_wait_time"`
	TotalOrders       int     `json:"total_orders"`
	CompletedOrders   int     `json:"completed_orders"`
	ActiveRiders      int     `json:"active_riders"`
}

func (s *KPIService) GetRealtimeKPI() (*RealtimeKPI, error) {
	var kpi RealtimeKPI

	var totalOrders int64
	database.DB.Model(&models.Order{}).Where("DATE(created_at) = ?", time.Now().Format("2006-01-02")).Count(&totalOrders)
	kpi.TotalOrders = int(totalOrders)

	var completedOrders []models.Order
	database.DB.Where("status = ? AND DATE(delivered_at) = ?", models.OrderDelivered, time.Now().Format("2006-01-02")).Find(&completedOrders)
	kpi.CompletedOrders = len(completedOrders)

	if len(completedOrders) > 0 {
		var onTimeCount int
		var totalDeliveryTime float64
		var totalWaitTime float64

		for _, order := range completedOrders {
			if order.DeliveredAt != nil && order.DeliveredAt.Before(order.PromisedTime) {
				onTimeCount++
			}
			if order.AssignedAt != nil && order.DeliveredAt != nil {
				totalDeliveryTime += order.DeliveredAt.Sub(*order.AssignedAt).Minutes()
			}
			if order.DeliveredAt != nil {
				totalWaitTime += order.DeliveredAt.Sub(order.OrderTime).Minutes()
			}
		}

		kpi.OnTimeRate = float64(onTimeCount) / float64(len(completedOrders)) * 100
		kpi.AvgDeliveryTime = totalDeliveryTime / float64(len(completedOrders))
		kpi.AvgWaitTime = totalWaitTime / float64(len(completedOrders))
	}

	var riders []models.Rider
	database.DB.Where("status IN ?", []models.RiderStatus{models.RiderIdle, models.RiderDelivering}).Find(&riders)
	kpi.ActiveRiders = len(riders)

	if len(riders) > 0 {
		var totalLoad int
		for _, rider := range riders {
			totalLoad += rider.CurrentLoad
		}
		kpi.AvgRiderLoad = float64(totalLoad) / float64(len(riders))
	}

	return &kpi, nil
}

func (s *KPIService) RecordHourlyStats() error {
	now := time.Now()
	hour := now.Hour()
	date := now.Format("2006-01-02")

	var totalOrders int64
	database.DB.Model(&models.Order{}).
		Where("DATE(created_at) = ? AND EXTRACT(HOUR FROM created_at) = ?", date, hour).
		Count(&totalOrders)

	var onTimeOrders int64
	database.DB.Model(&models.Order{}).
		Where("status = ? AND DATE(delivered_at) = ? AND EXTRACT(HOUR FROM delivered_at) = ? AND delivered_at <= promised_time",
			models.OrderDelivered, date, hour).
		Count(&onTimeOrders)

	stat := &models.KPIStat{
		StatDate:     now,
		StatHour:     &hour,
		TotalOrders:  int(totalOrders),
		OnTimeOrders: int(onTimeOrders),
	}

	return database.DB.Create(stat).Error
}

func (s *KPIService) GetHistoricalStats(days int) ([]models.KPIStat, error) {
	var stats []models.KPIStat
	startDate := time.Now().AddDate(0, 0, -days)

	err := database.DB.Where("stat_date >= ? AND stat_hour IS NULL", startDate).
		Order("stat_date DESC").
		Find(&stats).Error

	return stats, err
}

func (s *KPIService) GetRiderPerformance() ([]RiderPerformance, error) {
	var performances []RiderPerformance

	rows, err := database.DB.Raw(`
		SELECT 
			r.id,
			r.name,
			COUNT(o.id) as total_orders,
			AVG(EXTRACT(EPOCH FROM (o.delivered_at - o.assigned_at))/60) as avg_delivery_time,
			SUM(CASE WHEN o.delivered_at <= o.promised_time THEN 1 ELSE 0 END)::float / COUNT(o.id) * 100 as on_time_rate
		FROM riders r
		LEFT JOIN orders o ON r.id = o.rider_id AND o.status = 'delivered' AND DATE(o.delivered_at) = CURRENT_DATE
		WHERE r.status != 'offline'
		GROUP BY r.id, r.name
		HAVING COUNT(o.id) > 0
		ORDER BY on_time_rate DESC
	`).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p RiderPerformance
		rows.Scan(&p.RiderID, &p.RiderName, &p.TotalOrders, &p.AvgDeliveryTime, &p.OnTimeRate)
		performances = append(performances, p)
	}

	return performances, nil
}

type RiderPerformance struct {
	RiderID         string  `json:"rider_id"`
	RiderName       string  `json:"rider_name"`
	TotalOrders     int     `json:"total_orders"`
	AvgDeliveryTime float64 `json:"avg_delivery_time"`
	OnTimeRate      float64 `json:"on_time_rate"`
}

package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RiderStatus string

const (
	RiderOffline  RiderStatus = "offline"
	RiderIdle     RiderStatus = "idle"
	RiderDelivering RiderStatus = "delivering"
	RiderResting  RiderStatus = "resting"
)

type OrderStatus string

const (
	OrderPending   OrderStatus = "pending"
	OrderAssigned  OrderStatus = "assigned"
	OrderPicking   OrderStatus = "picking"
	OrderDelivering OrderStatus = "delivering"
	OrderDelivered OrderStatus = "delivered"
	OrderCancelled OrderStatus = "cancelled"
)

type OrderPriority string

const (
	PriorityNormal OrderPriority = "normal"
	PriorityUrgent OrderPriority = "urgent"
	PriorityVIP    OrderPriority = "vip"
)

type PointType string

const (
	PointTypePickup   PointType = "pickup"
	PointTypeDelivery PointType = "delivery"
)

type AlertType string

const (
	AlertTimeout       AlertType = "timeout"
	AlertRiderOffline  AlertType = "rider_offline"
	AlertAssignFailed  AlertType = "assign_failed"
	AlertNearTimeout   AlertType = "near_timeout"
	AlertDispatch      AlertType = "dispatch_suggestion"
)

type AlertSeverity string

const (
	SeverityLow    AlertSeverity = "low"
	SeverityMedium AlertSeverity = "medium"
	SeverityHigh   AlertSeverity = "high"
)

type Rider struct {
	ID              uuid.UUID   `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name            string      `gorm:"size:100;not null" json:"name"`
	Phone           string      `gorm:"size:20" json:"phone"`
	Status          RiderStatus `gorm:"size:20;not null;default:'offline'" json:"status"`
	CurrentLat      float64     `gorm:"column:current_lat" json:"current_lat"`
	CurrentLng      float64     `gorm:"column:current_lng" json:"current_lng"`
	MaxCapacity     int         `gorm:"not null;default:5" json:"max_capacity"`
	CurrentLoad     int         `gorm:"not null;default:0" json:"current_load"`
	DeliveryZone    string      `gorm:"size:100" json:"delivery_zone"`
	TodayOrders     int         `gorm:"not null;default:0" json:"today_orders"`
	AvgDeliveryTime *int        `json:"avg_delivery_time"`
	LastGPSUpdate   *time.Time  `json:"last_gps_update"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type Order struct {
	ID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	OrderNo          string         `gorm:"size:50;unique;not null" json:"order_no"`
	Status           OrderStatus    `gorm:"size:20;not null;default:'pending'" json:"status"`
	PickupLat        float64        `gorm:"not null" json:"pickup_lat"`
	PickupLng        float64        `gorm:"not null" json:"pickup_lng"`
	PickupAddress    string         `gorm:"type:text" json:"pickup_address"`
	DeliveryLat      float64        `gorm:"not null" json:"delivery_lat"`
	DeliveryLng      float64        `gorm:"not null" json:"delivery_lng"`
	DeliveryAddress  string         `gorm:"type:text" json:"delivery_address"`
	OrderTime        time.Time      `gorm:"not null" json:"order_time"`
	PromisedTime     time.Time      `gorm:"not null" json:"promised_time"`
	Priority         OrderPriority  `gorm:"size:20;not null;default:'normal'" json:"priority"`
	Weight           int            `gorm:"not null;default:1" json:"weight"`
	RiderID          *uuid.UUID     `gorm:"type:uuid" json:"rider_id"`
	AssignedAt       *time.Time     `json:"assigned_at"`
	PickedAt         *time.Time     `json:"picked_at"`
	DeliveredAt      *time.Time     `json:"delivered_at"`
	FailedAssignCount int            `gorm:"not null;default:0" json:"failed_assign_count"`
	Zone             string         `gorm:"size:100" json:"zone"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

type RoutePoint struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	RiderID   uuid.UUID  `gorm:"type:uuid;not null" json:"rider_id"`
	OrderID   *uuid.UUID `gorm:"type:uuid" json:"order_id"`
	PointType PointType  `gorm:"size:20;not null" json:"point_type"`
	Lat       float64    `gorm:"not null" json:"lat"`
	Lng       float64    `gorm:"not null" json:"lng"`
	Sequence  int        `gorm:"not null" json:"sequence"`
	ETA       *time.Time `json:"eta"`
	Visited   bool       `gorm:"not null;default:false" json:"visited"`
	VisitedAt *time.Time `json:"visited_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type KPIStat struct {
	ID                uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	StatDate          time.Time  `gorm:"type:date;not null" json:"stat_date"`
	StatHour          *int       `json:"stat_hour"`
	TotalOrders       int        `gorm:"not null;default:0" json:"total_orders"`
	OnTimeOrders      int        `gorm:"not null;default:0" json:"on_time_orders"`
	AvgDeliveryDuration *int     `json:"avg_delivery_duration"`
	AvgWaitTime       *int       `json:"avg_wait_time"`
	AvgRiderLoad      *float64   `json:"avg_rider_load"`
	Zone              *string    `gorm:"size:100" json:"zone"`
	RiderID           *uuid.UUID `gorm:"type:uuid" json:"rider_id"`
	CreatedAt         time.Time  `json:"created_at"`
}

type Alert struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	AlertType   AlertType      `gorm:"size:50;not null" json:"alert_type"`
	Severity    AlertSeverity  `gorm:"size:20;not null" json:"severity"`
	Message     string         `gorm:"type:text;not null" json:"message"`
	OrderID     *uuid.UUID     `gorm:"type:uuid" json:"order_id"`
	RiderID     *uuid.UUID     `gorm:"type:uuid" json:"rider_id"`
	Acknowledged bool          `gorm:"not null;default:false" json:"acknowledged"`
	CreatedAt   time.Time      `json:"created_at"`
}

func (r *Rider) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}

func (rp *RoutePoint) BeforeCreate(tx *gorm.DB) error {
	if rp.ID == uuid.Nil {
		rp.ID = uuid.New()
	}
	return nil
}

type Location struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type RouteNode struct {
	OrderID   uuid.UUID `json:"order_id"`
	PointType PointType `json:"point_type"`
	Location  Location  `json:"location"`
	Sequence  int       `json:"sequence"`
	ETA       time.Time `json:"eta"`
}

type ZoneLoadStatus string

const (
	ZoneLoadNormal  ZoneLoadStatus = "normal"
	ZoneLoadWarning ZoneLoadStatus = "warning"
	ZoneLoadOverload ZoneLoadStatus = "overload"
)

type ZoneLoad struct {
	Zone            string        `json:"zone"`
	PendingOrders   int           `json:"pending_orders"`
	OnlineRiders    int           `json:"online_riders"`
	LoadRatio       float64       `json:"load_ratio"`
	Status          ZoneLoadStatus `json:"status"`
	IdleRiders      int           `json:"idle_riders"`
}

type DispatchSuggestion struct {
	ID            uuid.UUID  `json:"id"`
	FromZone      string     `json:"from_zone"`
	ToZone        string     `json:"to_zone"`
	RiderID       uuid.UUID  `json:"rider_id"`
	RiderName     string     `json:"rider_name"`
	Distance      float64    `json:"distance"`
	RiderLoad     int        `json:"rider_load"`
	CreatedAt     time.Time  `json:"created_at"`
	Message       string     `json:"message"`
}

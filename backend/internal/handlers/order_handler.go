package handlers

import (
	"net/http"

	"delivery-dispatch/internal/models"
	"delivery-dispatch/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type OrderHandler struct {
	orderService *services.OrderService
}

func NewOrderHandler() *OrderHandler {
	return &OrderHandler{
		orderService: services.NewOrderService(),
	}
}

func (h *OrderHandler) GetAll(c echo.Context) error {
	status := c.QueryParam("status")
	var orderStatus *models.OrderStatus
	if status != "" {
		s := models.OrderStatus(status)
		orderStatus = &s
	}

	orders, err := h.orderService.GetAllOrders(orderStatus)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) GetPending(c echo.Context) error {
	orders, err := h.orderService.GetPendingOrders()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) GetOne(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	order, err := h.orderService.GetOrder(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Order not found"})
	}
	return c.JSON(http.StatusOK, order)
}

type CreateOrderRequest struct {
	PickupLat       float64              `json:"pickup_lat" validate:"required"`
	PickupLng       float64              `json:"pickup_lng" validate:"required"`
	PickupAddress   string               `json:"pickup_address"`
	DeliveryLat     float64              `json:"delivery_lat" validate:"required"`
	DeliveryLng     float64              `json:"delivery_lng" validate:"required"`
	DeliveryAddress string               `json:"delivery_address"`
	Priority        models.OrderPriority `json:"priority"`
	Weight          int                  `json:"weight"`
	Zone            string               `json:"zone"`
	PromisedMinutes int                  `json:"promised_minutes"`
}

func (h *OrderHandler) Create(c echo.Context) error {
	var req CreateOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if req.Priority == "" {
		req.Priority = models.PriorityNormal
	}
	if req.Weight == 0 {
		req.Weight = 1
	}
	if req.PromisedMinutes == 0 {
		req.PromisedMinutes = 45
	}

	orderNo := "ORD" + uuid.New().String()[:8]

	order, err := h.orderService.CreateOrder(
		orderNo,
		req.PickupLat, req.PickupLng, req.PickupAddress,
		req.DeliveryLat, req.DeliveryLng, req.DeliveryAddress,
		req.Priority, req.Weight, req.Zone, req.PromisedMinutes,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, order)
}

type AssignOrderRequest struct {
	RiderID uuid.UUID `json:"rider_id" validate:"required"`
}

func (h *OrderHandler) Assign(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	var req AssignOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := h.orderService.ManualAssign(id, req.RiderID); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

func (h *OrderHandler) StartPicking(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	if err := h.orderService.StartPicking(id); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

func (h *OrderHandler) StartDelivering(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	if err := h.orderService.StartDelivering(id); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

func (h *OrderHandler) Complete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	if err := h.orderService.CompleteDelivery(id); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

func (h *OrderHandler) Cancel(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	if err := h.orderService.CancelOrder(id); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

type TransferOrderRequest struct {
	ToRiderID uuid.UUID `json:"to_rider_id" validate:"required"`
}

func (h *OrderHandler) Transfer(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid order ID"})
	}

	var req TransferOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	order, err := h.orderService.GetOrder(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Order not found"})
	}

	if order.RiderID == nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Order not assigned"})
	}

	if err := h.orderService.TransferOrder(id, *order.RiderID, req.ToRiderID); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

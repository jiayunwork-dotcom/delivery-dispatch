package handlers

import (
	"net/http"

	"delivery-dispatch/internal/services"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type RiderHandler struct {
	riderService *services.RiderService
}

func NewRiderHandler() *RiderHandler {
	return &RiderHandler{
		riderService: services.NewRiderService(),
	}
}

func (h *RiderHandler) GetAll(c echo.Context) error {
	riders, err := h.riderService.GetAllRiders()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, riders)
}

func (h *RiderHandler) GetOne(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	rider, err := h.riderService.GetRider(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "Rider not found"})
	}
	return c.JSON(http.StatusOK, rider)
}

type CreateRiderRequest struct {
	Name         string  `json:"name" validate:"required"`
	Phone        string  `json:"phone"`
	MaxCapacity  int     `json:"max_capacity"`
	DeliveryZone string  `json:"delivery_zone"`
	Lat          float64 `json:"lat"`
	Lng          float64 `json:"lng"`
}

func (h *RiderHandler) Create(c echo.Context) error {
	var req CreateRiderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if req.MaxCapacity == 0 {
		req.MaxCapacity = 5
	}

	rider, err := h.riderService.CreateRider(
		req.Name, req.Phone, req.MaxCapacity, req.DeliveryZone, req.Lat, req.Lng,
	)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, rider)
}

func (h *RiderHandler) GoOnline(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	rider, err := h.riderService.GoOnline(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, rider)
}

func (h *RiderHandler) GoOffline(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	rider, err := h.riderService.GoOffline(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, rider)
}

func (h *RiderHandler) SetResting(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	var body struct {
		Resting bool `json:"resting"`
	}
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	rider, err := h.riderService.SetResting(id, body.Resting)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, rider)
}

type UpdateLocationRequest struct {
	Lat float64 `json:"lat" validate:"required"`
	Lng float64 `json:"lng" validate:"required"`
}

func (h *RiderHandler) UpdateLocation(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	var req UpdateLocationRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := h.riderService.UpdateLocation(id, req.Lat, req.Lng); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

func (h *RiderHandler) GetRoute(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	points, err := h.riderService.GetRiderRoute(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, points)
}

func (h *RiderHandler) GetActiveOrders(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid rider ID"})
	}

	orders, err := h.riderService.GetRiderActiveOrders(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, orders)
}

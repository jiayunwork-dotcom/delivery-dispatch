package handlers

import (
	"net/http"
	"time"

	"delivery-dispatch/internal/dispatch"
	"delivery-dispatch/internal/services"

	"github.com/labstack/echo/v4"
)

type DispatchHandler struct {
	dispatchEngine   *dispatch.DispatchEngine
	simulator        *services.SimulatorService
	kpiService       *services.KPIService
	alertService     *services.AlertService
	loadBalanceService *services.LoadBalanceService
}

func NewDispatchHandler() *DispatchHandler {
	engine := dispatch.NewDispatchEngine()
	sim := services.NewSimulatorService()
	sim.SetDispatchRunner(engine)
	return &DispatchHandler{
		dispatchEngine:    engine,
		simulator:         sim,
		kpiService:        services.NewKPIService(),
		alertService:      services.NewAlertService(),
		loadBalanceService: services.NewLoadBalanceService(),
	}
}

func NewDispatchHandlerWithEngine(engine *dispatch.DispatchEngine) *DispatchHandler {
	sim := services.NewSimulatorService()
	sim.SetDispatchRunner(engine)
	return &DispatchHandler{
		dispatchEngine:    engine,
		simulator:         sim,
		kpiService:        services.NewKPIService(),
		alertService:      services.NewAlertService(),
		loadBalanceService: services.NewLoadBalanceService(),
	}
}

type SetStrategyRequest struct {
	Strategy string `json:"strategy" validate:"required"`
}

func (h *DispatchHandler) SetStrategy(c echo.Context) error {
	var req SetStrategyRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	switch req.Strategy {
	case "greedy":
		h.dispatchEngine.SetStrategy(dispatch.StrategyGreedy)
	case "hungarian":
		h.dispatchEngine.SetStrategy(dispatch.StrategyHungarian)
	default:
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid strategy"})
	}

	return c.JSON(http.StatusOK, echo.Map{"strategy": req.Strategy})
}

func (h *DispatchHandler) RunDispatch(c echo.Context) error {
	if err := h.dispatchEngine.RunDispatch(); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

type StartSimulatorRequest struct {
	OrdersPerMinute float64                 `json:"orders_per_minute"`
	CenterLat       float64                 `json:"center_lat"`
	CenterLng       float64                 `json:"center_lng"`
	RadiusKm        float64                 `json:"radius_km"`
	NumRiders       int                     `json:"num_riders"`
	Hotspots        []services.Hotspot      `json:"hotspots"`
	PeakHours       []services.PeakHour     `json:"peak_hours"`
}

func (h *DispatchHandler) StartSimulator(c echo.Context) error {
	var req StartSimulatorRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if req.OrdersPerMinute == 0 {
		req.OrdersPerMinute = 2
	}
	if req.CenterLat == 0 {
		req.CenterLat = 39.9042
	}
	if req.CenterLng == 0 {
		req.CenterLng = 116.4074
	}
	if req.RadiusKm == 0 {
		req.RadiusKm = 5
	}
	if req.NumRiders == 0 {
		req.NumRiders = 10
	}

	config := services.SimulatorConfig{
		OrdersPerMinute: req.OrdersPerMinute,
		CenterLat:       req.CenterLat,
		CenterLng:       req.CenterLng,
		RadiusKm:        req.RadiusKm,
		NumRiders:       req.NumRiders,
		Hotspots:        req.Hotspots,
		PeakHours:       req.PeakHours,
	}

	h.simulator.GenerateRiders(config)
	h.simulator.Start(config)

	return c.JSON(http.StatusOK, echo.Map{"status": "simulator started"})
}

func (h *DispatchHandler) StopSimulator(c echo.Context) error {
	h.simulator.Stop()
	return c.JSON(http.StatusOK, echo.Map{"status": "simulator stopped"})
}

func (h *DispatchHandler) GetSimulatorStatus(c echo.Context) error {
	return c.JSON(http.StatusOK, echo.Map{"running": h.simulator.IsRunning()})
}

func (h *DispatchHandler) GetKPI(c echo.Context) error {
	kpi, err := h.kpiService.GetRealtimeKPI()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, kpi)
}

func (h *DispatchHandler) GetHistoricalKPI(c echo.Context) error {
	days := 7
	stats, err := h.kpiService.GetHistoricalStats(days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *DispatchHandler) GetRiderPerformance(c echo.Context) error {
	performances, err := h.kpiService.GetRiderPerformance()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, performances)
}

func (h *DispatchHandler) GetAlerts(c echo.Context) error {
	alerts, err := h.alertService.GetActiveAlerts()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, alerts)
}

func (h *DispatchHandler) AcknowledgeAlert(c echo.Context) error {
	alertID, err := parseUUID(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid alert ID"})
	}

	if err := h.alertService.AcknowledgeAlert(alertID); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"status": "success"})
}

func (h *DispatchHandler) CheckAlerts(c echo.Context) error {
	go func() {
		h.alertService.CheckTimeoutOrders()
		h.alertService.CheckNearTimeoutOrders(10 * time.Minute)
		h.alertService.CheckOfflineRiders()
	}()

	return c.JSON(http.StatusOK, echo.Map{"status": "checking"})
}

func (h *DispatchHandler) GetZoneBounds(c echo.Context) error {
	bounds := h.loadBalanceService.GetZoneBounds()
	return c.JSON(http.StatusOK, bounds)
}

func (h *DispatchHandler) GetZoneLoads(c echo.Context) error {
	loads, err := h.loadBalanceService.AnalyzeZoneLoads()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, loads)
}

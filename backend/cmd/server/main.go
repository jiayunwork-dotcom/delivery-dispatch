package main

import (
	"log"
	"time"

	"delivery-dispatch/internal/config"
	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/dispatch"
	"delivery-dispatch/internal/handlers"
	"delivery-dispatch/internal/services"
	"delivery-dispatch/internal/websocket"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	cfg := config.Load()

	if err := database.Init(&cfg.Database); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	if err := database.InitRedis(&cfg.Redis); err != nil {
		log.Fatalf("Failed to initialize redis: %v", err)
	}

	e := echo.New()

	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{"*"},
	}))
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	wsManager := websocket.NewManager()
	dispatchEngine := dispatch.NewDispatchEngine()

	setupRoutes(e, wsManager, dispatchEngine)

	startBackgroundJobs(wsManager, dispatchEngine)

	log.Printf("Server starting on port %s", cfg.Server.Port)
	e.Logger.Fatal(e.Start(":" + cfg.Server.Port))
}

func setupRoutes(e *echo.Echo, wsManager *websocket.Manager, dispatchEngine *dispatch.DispatchEngine) {
	api := e.Group("/api")

	riderHandler := handlers.NewRiderHandler()
	orderHandler := handlers.NewOrderHandler()
	dispatchHandler := handlers.NewDispatchHandlerWithEngine(dispatchEngine)

	riders := api.Group("/riders")
	{
		riders.GET("", riderHandler.GetAll)
		riders.POST("", riderHandler.Create)
		riders.GET("/:id", riderHandler.GetOne)
		riders.POST("/:id/online", riderHandler.GoOnline)
		riders.POST("/:id/offline", riderHandler.GoOffline)
		riders.POST("/:id/rest", riderHandler.SetResting)
		riders.POST("/:id/location", riderHandler.UpdateLocation)
		riders.GET("/:id/route", riderHandler.GetRoute)
		riders.GET("/:id/orders", riderHandler.GetActiveOrders)
	}

	orders := api.Group("/orders")
	{
		orders.GET("", orderHandler.GetAll)
		orders.GET("/pending", orderHandler.GetPending)
		orders.POST("", orderHandler.Create)
		orders.GET("/:id", orderHandler.GetOne)
		orders.POST("/:id/assign", orderHandler.Assign)
		orders.POST("/:id/pick", orderHandler.StartPicking)
		orders.POST("/:id/deliver", orderHandler.StartDelivering)
		orders.POST("/:id/complete", orderHandler.Complete)
		orders.POST("/:id/cancel", orderHandler.Cancel)
		orders.POST("/:id/transfer", orderHandler.Transfer)
	}

	dispatchGroup := api.Group("/dispatch")
	{
		dispatchGroup.POST("/strategy", dispatchHandler.SetStrategy)
		dispatchGroup.POST("/run", dispatchHandler.RunDispatch)
		dispatchGroup.POST("/simulator/start", dispatchHandler.StartSimulator)
		dispatchGroup.POST("/simulator/stop", dispatchHandler.StopSimulator)
		dispatchGroup.GET("/simulator/status", dispatchHandler.GetSimulatorStatus)
		dispatchGroup.GET("/kpi", dispatchHandler.GetKPI)
		dispatchGroup.GET("/kpi/historical", dispatchHandler.GetHistoricalKPI)
		dispatchGroup.GET("/kpi/riders", dispatchHandler.GetRiderPerformance)
		dispatchGroup.GET("/alerts", dispatchHandler.GetAlerts)
		dispatchGroup.POST("/alerts/:id/ack", dispatchHandler.AcknowledgeAlert)
		dispatchGroup.POST("/alerts/check", dispatchHandler.CheckAlerts)
		dispatchGroup.GET("/zones/bounds", dispatchHandler.GetZoneBounds)
		dispatchGroup.GET("/zones/loads", dispatchHandler.GetZoneLoads)
	}

	e.GET("/ws", wsManager.HandleWebSocket)
}

func startBackgroundJobs(wsManager *websocket.Manager, dispatchEngine *dispatch.DispatchEngine) {
	alertService := services.NewAlertService()
	kpiService := services.NewKPIService()
	riderService := services.NewRiderService()
	orderService := services.NewOrderService()
	loadBalanceService := services.NewLoadBalanceService()

	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			dispatchEngine.RunDispatch()
		}
	}()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			alertService.CheckTimeoutOrders()
			alertService.CheckNearTimeoutOrders(10 * time.Minute)
			alertService.CheckOfflineRiders()
		}
	}()

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for range ticker.C {
			kpiService.RecordHourlyStats()
		}
	}()

	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			riders, _ := riderService.GetOnlineRiders()
			wsManager.PushRidersUpdate(riders)

			orders, _ := orderService.GetPendingOrders()
			wsManager.PushOrdersUpdate(orders)
		}
	}()

	go func() {
		ticker := time.NewTicker(loadBalanceService.GetScanInterval())
		defer ticker.Stop()

		for range ticker.C {
			zoneLoads, suggestions, err := loadBalanceService.RunLoadAnalysis()
			if err != nil {
				log.Printf("Load balance analysis error: %v", err)
				continue
			}

			wsManager.PushZoneLoads(zoneLoads)

			for _, suggestion := range suggestions {
				wsManager.PushDispatchSuggestion(suggestion)
				log.Printf("Dispatch suggestion: %s", suggestion.Message)
			}
		}
	}()
}

package dispatch

import (
	"log"
	"math"
	"time"

	"delivery-dispatch/internal/models"
	"delivery-dispatch/internal/services"
	"delivery-dispatch/internal/utils"

	"github.com/google/uuid"
)

type DispatchStrategy string

const (
	StrategyGreedy   DispatchStrategy = "greedy"
	StrategyHungarian DispatchStrategy = "hungarian"
)

type DispatchEngine struct {
	riderService  *services.RiderService
	orderService  *services.OrderService
	routeService  *RouteService
	etaService    *ETAService
	alertService  *services.AlertService
	strategy      DispatchStrategy
}

func NewDispatchEngine() *DispatchEngine {
	return &DispatchEngine{
		riderService: services.NewRiderService(),
		orderService: services.NewOrderService(),
		routeService: NewRouteService(),
		etaService:   NewETAService(),
		alertService: services.NewAlertService(),
		strategy:     StrategyGreedy,
	}
}

func (e *DispatchEngine) SetStrategy(strategy DispatchStrategy) {
	e.strategy = strategy
}

func (e *DispatchEngine) RunDispatch() error {
	pendingOrders, err := e.orderService.GetPendingOrders()
	if err != nil {
		return err
	}

	if len(pendingOrders) == 0 {
		return nil
	}

	riders, err := e.riderService.GetOnlineRiders()
	if err != nil {
		return err
	}

	availableRiders := e.filterAvailableRiders(riders)
	if len(availableRiders) == 0 {
		for _, order := range pendingOrders {
			e.handleFailedAssign(order)
		}
		return nil
	}

	var assignedOrders []models.Order
	switch e.strategy {
	case StrategyHungarian:
		assignedOrders = e.hungarianDispatch(pendingOrders, availableRiders)
	default:
		assignedOrders = e.greedyDispatch(pendingOrders, availableRiders)
	}

	for _, order := range pendingOrders {
		assigned := false
		for _, a := range assignedOrders {
			if a.ID == order.ID {
				assigned = true
				break
			}
		}
		if !assigned {
			e.handleFailedAssign(order)
		}
	}

	return nil
}

func (e *DispatchEngine) filterAvailableRiders(riders []models.Rider) []models.Rider {
	var available []models.Rider
	for _, rider := range riders {
		if rider.Status == models.RiderResting {
			continue
		}
		if rider.CurrentLoad >= rider.MaxCapacity {
			continue
		}
		available = append(available, rider)
	}
	return available
}

func (e *DispatchEngine) greedyDispatch(orders []models.Order, riders []models.Rider) []models.Order {
	var assignedOrders []models.Order

	for _, order := range orders {
		bestRider := e.findBestRiderForOrder(order, riders)
		if bestRider != nil {
			if err := e.assignOrderToRider(order, *bestRider); err == nil {
				assignedOrders = append(assignedOrders, order)
			}
		}
	}

	return assignedOrders
}

func (e *DispatchEngine) findBestRiderForOrder(order models.Order, riders []models.Rider) *models.Rider {
	bestScore := math.Inf(-1)
	var bestRider *models.Rider

	for i := range riders {
		rider := riders[i]
		if rider.CurrentLoad >= rider.MaxCapacity {
			continue
		}

		if rider.DeliveryZone != "" && order.Zone != "" && rider.DeliveryZone != order.Zone {
			continue
		}

		score := e.calculateMatchScore(order, rider)
		if score > bestScore {
			bestScore = score
			bestRider = &rider
		}
	}

	return bestRider
}

func (e *DispatchEngine) calculateMatchScore(order models.Order, rider models.Rider) float64 {
	distance := utils.HaversineDistance(rider.CurrentLat, rider.CurrentLng, order.PickupLat, order.PickupLng)

	distanceScore := 1.0 / (distance + 0.1)
	loadScore := 1.0 - float64(rider.CurrentLoad)/float64(rider.MaxCapacity)
	priorityWeight := e.getPriorityWeight(order.Priority)

	feasible := e.checkTimeFeasibility(order, rider)
	feasibilityScore := 1.0
	if !feasible {
		feasibilityScore = 0.1
	}

	return priorityWeight * (distanceScore*0.5 + loadScore*0.3 + feasibilityScore*0.2)
}

func (e *DispatchEngine) getPriorityWeight(priority models.OrderPriority) float64 {
	switch priority {
	case models.PriorityVIP:
		return 3.0
	case models.PriorityUrgent:
		return 2.0
	default:
		return 1.0
	}
}

func (e *DispatchEngine) checkTimeFeasibility(order models.Order, rider models.Rider) bool {
	activeOrders, err := e.riderService.GetRiderActiveOrders(rider.ID)
	if err != nil {
		return false
	}

	allOrders := append(activeOrders, order)
	_, feasible := e.routeService.OptimizeRoute(rider, allOrders, e.etaService)
	return feasible
}

func (e *DispatchEngine) hungarianDispatch(orders []models.Order, riders []models.Rider) []models.Order {
	n := len(orders)
	m := len(riders)
	if n == 0 || m == 0 {
		return nil
	}

	size := max(n, m)
	costMatrix := make([][]float64, size)
	for i := range costMatrix {
		costMatrix[i] = make([]float64, size)
		for j := range costMatrix[i] {
			if i < n && j < m {
				costMatrix[i][j] = -e.calculateMatchScore(orders[i], riders[j])
			} else {
				costMatrix[i][j] = 0
			}
		}
	}

	assignment := e.hungarianAlgorithm(costMatrix)

	var assignedOrders []models.Order
	for orderIdx, riderIdx := range assignment {
		if orderIdx < n && riderIdx < m {
			if err := e.assignOrderToRider(orders[orderIdx], riders[riderIdx]); err == nil {
				assignedOrders = append(assignedOrders, orders[orderIdx])
			}
		}
	}

	return assignedOrders
}

func (e *DispatchEngine) hungarianAlgorithm(costMatrix [][]float64) []int {
	n := len(costMatrix)
	u := make([]float64, n+1)
	v := make([]float64, n+1)
	p := make([]int, n+1)
	way := make([]int, n+1)

	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]float64, n+1)
		used := make([]bool, n+1)
		for j := range minv {
			minv[j] = math.Inf(1)
		}

		for {
			used[j0] = true
			i0 := p[j0]
			delta := math.Inf(1)
			j1 := 0

			for j := 1; j <= n; j++ {
				if !used[j] {
					cur := costMatrix[i0-1][j-1] - u[i0] - v[j]
					if cur < minv[j] {
						minv[j] = cur
						way[j] = j0
					}
					if minv[j] < delta {
						delta = minv[j]
						j1 = j
					}
				}
			}

			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}

			j0 = j1
			if p[j0] == 0 {
				break
			}
		}

		for {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
			if j0 == 0 {
				break
			}
		}
	}

	result := make([]int, n)
	for j := 1; j <= n; j++ {
		result[p[j]-1] = j - 1
	}
	return result
}

func (e *DispatchEngine) assignOrderToRider(order models.Order, rider models.Rider) error {
	if err := e.orderService.AssignOrder(order.ID, rider.ID); err != nil {
		return err
	}

	activeOrders, _ := e.riderService.GetRiderActiveOrders(rider.ID)
	e.routeService.OptimizeAndSaveRoute(rider.ID, activeOrders, e.etaService)

	e.updateRiderStatus(rider.ID)

	log.Printf("Order %s assigned to rider %s", order.OrderNo, rider.Name)
	return nil
}

func (e *DispatchEngine) updateRiderStatus(riderID uuid.UUID) {
	rider, err := e.riderService.GetRider(riderID)
	if err != nil {
		return
	}

	if rider.CurrentLoad > 0 && rider.Status == models.RiderIdle {
		rider.Status = models.RiderDelivering
		rider.UpdatedAt = time.Now()
		e.riderService.UpdateRiderLoad(rider.ID)
	}
}

func (e *DispatchEngine) handleFailedAssign(order models.Order) {
	count, err := e.orderService.IncrementFailedAssign(order.ID)
	if err != nil {
		return
	}

	if count >= 3 {
		e.createAlert(models.AlertAssignFailed, models.SeverityHigh,
			"Order failed to assign after 3 attempts: "+order.OrderNo, &order.ID, nil)
	}
}

func (e *DispatchEngine) createAlert(alertType models.AlertType, severity models.AlertSeverity, message string, orderID *uuid.UUID, riderID *uuid.UUID) {
	e.alertService.CreateAlert(alertType, severity, message, orderID, riderID)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

package dispatch

import (
	"time"

	"delivery-dispatch/internal/database"
	"delivery-dispatch/internal/models"
	"delivery-dispatch/internal/services"
	"delivery-dispatch/internal/utils"

	"github.com/google/uuid"
)

type RouteService struct{}

func NewRouteService() *RouteService {
	return &RouteService{}
}

type RouteNode struct {
	OrderID   uuid.UUID
	PointType models.PointType
	Lat       float64
	Lng       float64
	ETA       time.Time
}

func (s *RouteService) OptimizeRoute(rider models.Rider, orders []models.Order, etaService *ETAService) ([]RouteNode, bool) {
	if len(orders) == 0 {
		return []RouteNode{}, true
	}

	nodes := s.buildRouteNodes(orders)
	if len(nodes) == 0 {
		return []RouteNode{}, true
	}

	solution := s.nearestNeighbor(rider.CurrentLat, rider.CurrentLng, nodes)
	solution = s.twoOpt(solution)

	feasible := s.calculateETAs(rider, solution, etaService, orders)

	return solution, feasible
}

func (s *RouteService) buildRouteNodes(orders []models.Order) []RouteNode {
	var nodes []RouteNode
	for _, order := range orders {
		nodes = append(nodes, RouteNode{
			OrderID:   order.ID,
			PointType: models.PointTypePickup,
			Lat:       order.PickupLat,
			Lng:       order.PickupLng,
		})
		nodes = append(nodes, RouteNode{
			OrderID:   order.ID,
			PointType: models.PointTypeDelivery,
			Lat:       order.DeliveryLat,
			Lng:       order.DeliveryLng,
		})
	}
	return nodes
}

func (s *RouteService) nearestNeighbor(startLat, startLng float64, nodes []RouteNode) []RouteNode {
	if len(nodes) == 0 {
		return nodes
	}

	visited := make([]bool, len(nodes))
	result := make([]RouteNode, 0, len(nodes))
	currentLat, currentLng := startLat, startLng

	for len(result) < len(nodes) {
		bestIdx := -1
		bestDist := float64(-1)

		for i, node := range nodes {
			if visited[i] {
				continue
			}

			if node.PointType == models.PointTypeDelivery {
				pickupVisited := false
				for _, visitedNode := range result {
					if visitedNode.OrderID == node.OrderID && visitedNode.PointType == models.PointTypePickup {
						pickupVisited = true
						break
					}
				}
				if !pickupVisited {
					continue
				}
			}

			dist := utils.HaversineDistance(currentLat, currentLng, node.Lat, node.Lng)
			if bestIdx == -1 || dist < bestDist {
				bestIdx = i
				bestDist = dist
			}
		}

		if bestIdx == -1 {
			break
		}

		visited[bestIdx] = true
		result = append(result, nodes[bestIdx])
		currentLat, currentLng = nodes[bestIdx].Lat, nodes[bestIdx].Lng
	}

	return result
}

func (s *RouteService) twoOpt(route []RouteNode) []RouteNode {
	if len(route) < 4 {
		return route
	}

	improved := true
	for improved {
		improved = false
		bestDistance := s.calculateRouteDistance(route)

		for i := 0; i < len(route)-1; i++ {
			for j := i + 1; j < len(route); j++ {
				if j-i == 1 {
					continue
				}

				newRoute := s.twoOptSwap(route, i, j)
				if s.isValidRoute(newRoute) {
					newDist := s.calculateRouteDistance(newRoute)
					if newDist < bestDistance {
						route = newRoute
						bestDistance = newDist
						improved = true
					}
				}
			}
		}
	}

	return route
}

func (s *RouteService) twoOptSwap(route []RouteNode, i, j int) []RouteNode {
	newRoute := make([]RouteNode, len(route))
	copy(newRoute, route[:i+1])

	for k := j; k > i; k-- {
		newRoute[i+j-k] = route[k]
	}

	copy(newRoute[j+1:], route[j+1:])
	return newRoute
}

func (s *RouteService) isValidRoute(route []RouteNode) bool {
	visitedPickups := make(map[uuid.UUID]bool)

	for _, node := range route {
		if node.PointType == models.PointTypePickup {
			visitedPickups[node.OrderID] = true
		} else if node.PointType == models.PointTypeDelivery {
			if !visitedPickups[node.OrderID] {
				return false
			}
		}
	}

	return true
}

func (s *RouteService) calculateRouteDistance(route []RouteNode) float64 {
	if len(route) == 0 {
		return 0
	}

	total := 0.0
	for i := 1; i < len(route); i++ {
		total += utils.HaversineDistance(
			route[i-1].Lat, route[i-1].Lng,
			route[i].Lat, route[i].Lng,
		)
	}
	return total
}

func (s *RouteService) calculateETAs(rider models.Rider, route []RouteNode, etaService *ETAService, orders []models.Order) bool {
	currentTime := time.Now()
	currentLat, currentLng := rider.CurrentLat, rider.CurrentLng

	orderPromisedTimes := make(map[uuid.UUID]time.Time)
	for _, order := range orders {
		orderPromisedTimes[order.ID] = order.PromisedTime
	}

	feasible := true
	for i := range route {
		distance := utils.HaversineDistance(currentLat, currentLng, route[i].Lat, route[i].Lng)
		travelTime := etaService.EstimateTravelTime(distance, currentTime, "")
		arrivalTime := currentTime.Add(travelTime)

		route[i].ETA = arrivalTime

		if route[i].PointType == models.PointTypeDelivery {
			if promisedTime, ok := orderPromisedTimes[route[i].OrderID]; ok {
				if arrivalTime.After(promisedTime) {
					feasible = false
				}
			}
		}

		currentTime = arrivalTime
		currentLat, currentLng = route[i].Lat, route[i].Lng
	}

	return feasible
}

func (s *RouteService) OptimizeAndSaveRoute(riderID uuid.UUID, orders []models.Order, etaService *ETAService) error {
	riderService := services.NewRiderService()
	rider, err := riderService.GetRider(riderID)
	if err != nil {
		return err
	}

	route, _ := s.OptimizeRoute(*rider, orders, etaService)

	database.DB.Where("rider_id = ?", riderID).Delete(&models.RoutePoint{})

	for i, node := range route {
		eta := node.ETA
		point := &models.RoutePoint{
			RiderID:   riderID,
			OrderID:   &node.OrderID,
			PointType: node.PointType,
			Lat:       node.Lat,
			Lng:       node.Lng,
			Sequence:  i,
			ETA:       &eta,
			Visited:   false,
			CreatedAt: time.Now(),
		}
		database.DB.Create(point)
	}

	return nil
}

func (s *RouteService) InsertOrderIntoRoute(riderID uuid.UUID, newOrder models.Order, etaService *ETAService) error {
	riderService := services.NewRiderService()
	activeOrders, err := riderService.GetRiderActiveOrders(riderID)
	if err != nil {
		return err
	}

	activeOrders = append(activeOrders, newOrder)

	return s.OptimizeAndSaveRoute(riderID, activeOrders, etaService)
}

func (s *RouteService) GetRoute(riderID uuid.UUID) ([]models.RoutePoint, error) {
	var points []models.RoutePoint
	if err := database.DB.Where("rider_id = ? AND visited = ?", riderID, false).
		Order("sequence ASC").Find(&points).Error; err != nil {
		return nil, err
	}
	return points, nil
}

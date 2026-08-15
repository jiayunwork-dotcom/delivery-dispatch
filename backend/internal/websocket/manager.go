package websocket

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"delivery-dispatch/internal/services"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type Manager struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan interface{}
	mu         sync.RWMutex
	kpiService *services.KPIService
}

func NewManager() *Manager {
	manager := &Manager{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan interface{}),
		kpiService: services.NewKPIService(),
	}

	go manager.startBroadcastLoop()
	go manager.startKPIPush()

	return manager
}

func (m *Manager) HandleWebSocket(c echo.Context) error {
	conn, err := upgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.clients[conn] = true
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		delete(m.clients, conn)
		m.mu.Unlock()
		conn.Close()
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}

	return nil
}

func (m *Manager) Broadcast(message interface{}) {
	m.broadcast <- message
}

func (m *Manager) startBroadcastLoop() {
	for {
		message := <-m.broadcast

		m.mu.RLock()
		for client := range m.clients {
			m.sendMessage(client, message)
		}
		m.mu.RUnlock()
	}
}

func (m *Manager) sendMessage(conn *websocket.Conn, message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Println("JSON marshal error:", err)
		return
	}

	conn.WriteMessage(websocket.TextMessage, data)
}

func (m *Manager) startKPIPush() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C

		kpi, err := m.kpiService.GetRealtimeKPI()
		if err != nil {
			continue
		}

		m.Broadcast(map[string]interface{}{
			"type": "kpi",
			"data": kpi,
		})
	}
}

type WSMessage struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func (m *Manager) PushRidersUpdate(riders interface{}) {
	m.Broadcast(WSMessage{
		Type: "riders",
		Data: riders,
	})
}

func (m *Manager) PushOrdersUpdate(orders interface{}) {
	m.Broadcast(WSMessage{
		Type: "orders",
		Data: orders,
	})
}

func (m *Manager) PushRoutesUpdate(routes interface{}) {
	m.Broadcast(WSMessage{
		Type: "routes",
		Data: routes,
	})
}

func (m *Manager) PushAlert(alert interface{}) {
	m.Broadcast(WSMessage{
		Type: "alert",
		Data: alert,
	})
}

func (m *Manager) PushZoneLoads(zoneLoads interface{}) {
	m.Broadcast(WSMessage{
		Type: "zone_loads",
		Data: zoneLoads,
	})
}

func (m *Manager) PushDispatchSuggestion(suggestion interface{}) {
	m.Broadcast(WSMessage{
		Type: "dispatch_suggestion",
		Data: suggestion,
	})
}

<template>
  <div class="dashboard">
    <el-row :gutter="20" class="kpi-row">
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ kpi.on_time_rate?.toFixed(1) }}%</div>
          <div class="kpi-label">准时率</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ kpi.avg_delivery_time?.toFixed(1) }} 分钟</div>
          <div class="kpi-label">平均配送时长</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ kpi.avg_rider_load?.toFixed(1) }}</div>
          <div class="kpi-label">骑手平均负载</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ kpi.total_orders }}</div>
          <div class="kpi-label">今日订单数</div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>地图视图</span>
              <div class="header-tags">
                <el-tag type="success">在线骑手: {{ riders.length }}</el-tag>
                <el-tag type="warning">待分配: {{ pendingOrders.length }}</el-tag>
                <el-tag type="danger" v-if="overloadCount > 0">过载区域: {{ overloadCount }}</el-tag>
                <el-tag type="warning" v-else-if="warningCount > 0">预警区域: {{ warningCount }}</el-tag>
              </div>
            </div>
            <div class="zone-legend">
              <span class="legend-item">
                <span class="legend-dot normal"></span> 正常
              </span>
              <span class="legend-item">
                <span class="legend-dot warning"></span> 偏高
              </span>
              <span class="legend-item">
                <span class="legend-dot overload"></span> 过载
              </span>
            </div>
          </template>
          <div class="map-container" ref="mapContainer"></div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card style="margin-bottom: 20px;">
          <template #header>
            <span>待分配订单</span>
          </template>
          <el-table :data="pendingOrders.slice(0, 10)" size="small" max-height="250">
            <el-table-column prop="order_no" label="订单号" width="120" />
            <el-table-column prop="priority" label="优先级" width="80">
              <template #default="{ row }">
                <el-tag :type="getPriorityType(row.priority)" size="small">
                  {{ getPriorityLabel(row.priority) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="failed_assign_count" label="失败次数" width="80" />
          </el-table>
        </el-card>
        <el-card>
          <template #header>
            <span>在线骑手</span>
          </template>
          <el-table :data="riders" size="small" max-height="250">
            <el-table-column prop="name" label="姓名" width="100" />
            <el-table-column prop="status" label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="getStatusType(row.status)" size="small">
                  {{ getStatusLabel(row.status) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="current_load" label="负载" width="60">
              <template #default="{ row }">
                {{ row.current_load }}/{{ row.max_capacity }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, ref, watch, computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useDispatchStore } from '@/stores/dispatch'
import L from 'leaflet'

const dispatchStore = useDispatchStore()

const { riders, pendingOrders, kpi, zoneLoads, zoneBounds } = storeToRefs(dispatchStore)

const mapContainer = ref(null)
let map = null
let riderMarkers = {}
let orderMarkers = []
let zoneLayers = {}

const overloadCount = computed(() => 
  zoneLoads.value.filter(z => z.status === 'overload').length
)
const warningCount = computed(() => 
  zoneLoads.value.filter(z => z.status === 'warning').length
)

onMounted(() => {
  dispatchStore.fetchKPI()
  dispatchStore.fetchRiders()
  dispatchStore.fetchPendingOrders()
  dispatchStore.fetchZoneBounds()
  dispatchStore.fetchZoneLoads()
  initMap()
})

onUnmounted(() => {
  if (map) {
    map.remove()
  }
})

function initMap() {
  if (!mapContainer.value) return
  
  map = L.map(mapContainer.value).setView([39.88, 116.44], 12)
  
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: '© OpenStreetMap contributors'
  }).addTo(map)
}

function getZoneColor(status) {
  switch (status) {
    case 'overload':
      return { fillColor: '#ef4444', color: '#dc2626', fillOpacity: 0.3 }
    case 'warning':
      return { fillColor: '#f59e0b', color: '#d97706', fillOpacity: 0.3 }
    default:
      return { fillColor: '#22c55e', color: '#16a34a', fillOpacity: 0.15 }
  }
}

function drawZoneLayers() {
  if (!map || !zoneBounds.value) return

  Object.values(zoneLayers).forEach(layer => map.removeLayer(layer))
  zoneLayers = {}

  const loadMap = {}
  zoneLoads.value.forEach(zl => {
    loadMap[zl.zone] = zl
  })

  Object.entries(zoneBounds.value).forEach(([zone, bounds]) => {
    const loadInfo = loadMap[zone] || { status: 'normal', pending_orders: 0, online_riders: 0, load_ratio: 0 }
    const colors = getZoneColor(loadInfo.status)
    
    const latLngBounds = L.latLngBounds(
      [bounds.min_lat, bounds.min_lng],
      [bounds.max_lat, bounds.max_lng]
    )

    const zoneLabel = zone.toUpperCase().replace('_', '-')
    const popupContent = `
      <div class="zone-popup">
        <b>${zoneLabel}</b><br>
        状态: ${getStatusText(loadInfo.status)}<br>
        待分配订单: ${loadInfo.pending_orders}<br>
        在线骑手: ${loadInfo.online_riders}<br>
        负载比率: ${loadInfo.load_ratio?.toFixed(2) || '0.00'}
      </div>
    `

    const rectangle = L.rectangle(latLngBounds, {
      ...colors,
      weight: 2,
      dashArray: '5, 5'
    }).bindPopup(popupContent).addTo(map)

    zoneLayers[zone] = rectangle
  })
}

function getStatusText(status) {
  switch (status) {
    case 'overload': return '过载'
    case 'warning': return '偏高'
    default: return '正常'
  }
}

watch(riders, (newRiders) => {
  if (!map) return
  
  Object.values(riderMarkers).forEach(marker => map.removeLayer(marker))
  riderMarkers = {}
  
  newRiders.forEach(rider => {
    const icon = L.divIcon({
      className: 'custom-marker',
      html: `<div class="rider-marker ${rider.status}">${rider.name.charAt(0)}</div>`,
      iconSize: [30, 30],
      iconAnchor: [15, 15]
    })
    
    const marker = L.marker([rider.current_lat, rider.current_lng], { icon })
      .addTo(map)
      .bindPopup(`
        <b>${rider.name}</b><br>
        状态: ${rider.status}<br>
        负载: ${rider.current_load}/${rider.max_capacity}
      `)
    
    riderMarkers[rider.id] = marker
  })
}, { deep: true })

watch(pendingOrders, (newOrders) => {
  if (!map) return
  
  orderMarkers.forEach(marker => map.removeLayer(marker))
  orderMarkers = []
  
  newOrders.forEach(order => {
    const pickupIcon = L.divIcon({
      className: 'custom-marker',
      html: `<div class="order-marker pickup ${order.priority === 'vip' ? 'vip' : ''}"></div>`,
      iconSize: [20, 20],
      iconAnchor: [10, 10]
    })
    
    const pickupMarker = L.marker([order.pickup_lat, order.pickup_lng], { icon: pickupIcon })
      .addTo(map)
      .bindPopup(`
        <b>${order.order_no}</b><br>
        取货点<br>
        优先级: ${order.priority}
      `)
    orderMarkers.push(pickupMarker)
    
    const deliveryIcon = L.divIcon({
      className: 'custom-marker',
      html: `<div class="order-marker delivery"></div>`,
      iconSize: [20, 20],
      iconAnchor: [10, 10]
    })
    
    const deliveryMarker = L.marker([order.delivery_lat, order.delivery_lng], { icon: deliveryIcon })
      .addTo(map)
      .bindPopup(`
        <b>${order.order_no}</b><br>
        送货点
      `)
    orderMarkers.push(deliveryMarker)
  })
}, { deep: true })

function getPriorityType(priority) {
  switch (priority) {
    case 'vip': return 'danger'
    case 'urgent': return 'warning'
    default: return 'info'
  }
}

function getPriorityLabel(priority) {
  switch (priority) {
    case 'vip': return 'VIP'
    case 'urgent': return '加急'
    default: return '普通'
  }
}

function getStatusType(status) {
  switch (status) {
    case 'idle': return 'success'
    case 'delivering': return 'warning'
    case 'resting': return 'info'
    default: return 'info'
  }
}

function getStatusLabel(status) {
  switch (status) {
    case 'idle': return '空闲'
    case 'delivering': return '配送中'
    case 'resting': return '休息'
    case 'offline': return '离线'
    default: return status
  }
}

watch(zoneBounds, () => {
  drawZoneLayers()
}, { deep: true })

watch(zoneLoads, () => {
  drawZoneLayers()
}, { deep: true })
</script>

<style scoped>
.dashboard {
  height: 100%;
}

.kpi-row {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.header-tags {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.zone-legend {
  display: flex;
  gap: 16px;
  margin-top: 8px;
  padding-top: 8px;
  border-top: 1px solid #ebeef5;
}

.legend-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #606266;
}

.legend-dot {
  width: 12px;
  height: 12px;
  border-radius: 2px;
  border: 1px solid rgba(0, 0, 0, 0.2);
}

.legend-dot.normal {
  background-color: rgba(34, 197, 94, 0.3);
  border-color: #16a34a;
}

.legend-dot.warning {
  background-color: rgba(245, 158, 11, 0.3);
  border-color: #d97706;
}

.legend-dot.overload {
  background-color: rgba(239, 68, 68, 0.3);
  border-color: #dc2626;
}

:deep(.custom-marker) {
  background: transparent;
  border: none;
}

:deep(.zone-popup) {
  font-size: 12px;
}
</style>

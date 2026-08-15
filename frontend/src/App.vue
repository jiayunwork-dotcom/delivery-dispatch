<template>
  <el-container class="app-container">
    <el-aside width="200px">
      <div class="logo">
        <h2>配送调度</h2>
      </div>
      <el-menu
        class="sidebar-menu"
        :default-active="$route.path"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#fff"
      >
        <el-menu-item index="/">
          <el-icon><Monitor /></el-icon>
          <span>调度面板</span>
        </el-menu-item>
        <el-menu-item index="/orders">
          <el-icon><Document /></el-icon>
          <span>订单管理</span>
        </el-menu-item>
        <el-menu-item index="/riders">
          <el-icon><User /></el-icon>
          <span>骑手管理</span>
        </el-menu-item>
        <el-menu-item index="/kpi">
          <el-icon><DataAnalysis /></el-icon>
          <span>KPI统计</span>
        </el-menu-item>
        <el-menu-item index="/alerts">
          <el-icon><Bell /></el-icon>
          <span>告警中心</span>
        </el-menu-item>
        <el-menu-item index="/simulator">
          <el-icon><Setting /></el-icon>
          <span>模拟器</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    
    <el-container>
      <el-header>
        <div class="header-left">
          <h3>{{ $route.meta.title || '调度系统' }}</h3>
        </div>
        <div class="header-right">
          <el-tag type="success" v-if="wsConnected">WebSocket已连接</el-tag>
          <el-tag type="danger" v-else>WebSocket断开</el-tag>
        </div>
      </el-header>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import { useDispatchStore } from '@/stores/dispatch'

const dispatchStore = useDispatchStore()
const wsConnected = ref(false)

let ws = null

onMounted(() => {
  connectWebSocket()
})

onUnmounted(() => {
  if (ws) {
    ws.close()
  }
})

function connectWebSocket() {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  const wsUrl = `${protocol}//${window.location.host}/ws`
  
  ws = new WebSocket(wsUrl)
  
  ws.onopen = () => {
    wsConnected.value = true
    console.log('WebSocket connected')
  }
  
  ws.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data)
      handleWebSocketMessage(data)
    } catch (e) {
      console.error('WebSocket message parse error:', e)
    }
  }
  
  ws.onclose = () => {
    wsConnected.value = false
    console.log('WebSocket disconnected, reconnecting...')
    setTimeout(connectWebSocket, 3000)
  }
  
  ws.onerror = (error) => {
    console.error('WebSocket error:', error)
  }
}

function handleWebSocketMessage(data) {
  switch (data.type) {
    case 'kpi':
      dispatchStore.setKPI(data.data)
      break
    case 'riders':
      dispatchStore.setRiders(data.data)
      break
    case 'orders':
      dispatchStore.setPendingOrders(data.data)
      break
    case 'alert':
      dispatchStore.addAlert(data.data)
      break
    case 'routes':
      dispatchStore.setRoutes(data.data)
      break
    case 'zone_loads':
      dispatchStore.setZoneLoads(data.data)
      break
    case 'dispatch_suggestion':
      dispatchStore.addDispatchSuggestion(data.data)
      dispatchStore.addAlert(data.data)
      break
  }
}
</script>

<style scoped>
.app-container {
  height: 100%;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 18px;
  font-weight: bold;
  border-bottom: 1px solid #1f2d3d;
}

.header-left h3 {
  margin: 0;
  color: #303133;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
}
</style>

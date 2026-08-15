import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '@/utils/api'

export const useDispatchStore = defineStore('dispatch', () => {
  const riders = ref([])
  const pendingOrders = ref([])
  const allOrders = ref([])
  const kpi = ref({
    on_time_rate: 0,
    avg_delivery_time: 0,
    avg_rider_load: 0,
    avg_wait_time: 0,
    total_orders: 0,
    completed_orders: 0,
    active_riders: 0
  })
  const alerts = ref([])
  const routes = ref([])
  const zoneLoads = ref([])
  const zoneBounds = ref({})
  const dispatchSuggestions = ref([])

  const idleRiders = computed(() => riders.value.filter(r => r.status === 'idle'))
  const deliveringRiders = computed(() => riders.value.filter(r => r.status === 'delivering'))

  function setRiders(data) {
    riders.value = data
  }

  function setPendingOrders(data) {
    pendingOrders.value = data
  }

  function setAllOrders(data) {
    allOrders.value = data
  }

  function setKPI(data) {
    kpi.value = data
  }

  function setAlerts(data) {
    alerts.value = data
  }

  function addAlert(data) {
    alerts.value.unshift(data)
  }

  function setRoutes(data) {
    routes.value = data
  }

  function setZoneLoads(data) {
    zoneLoads.value = data
  }

  function setZoneBounds(data) {
    zoneBounds.value = data
  }

  function addDispatchSuggestion(data) {
    dispatchSuggestions.value.unshift(data)
  }

  function setDispatchSuggestions(data) {
    dispatchSuggestions.value = data
  }

  async function fetchRiders() {
    try {
      const res = await api.get('/riders')
      riders.value = res.data
    } catch (e) {
      console.error('Fetch riders error:', e)
    }
  }

  async function fetchPendingOrders() {
    try {
      const res = await api.get('/orders/pending')
      pendingOrders.value = res.data
    } catch (e) {
      console.error('Fetch pending orders error:', e)
    }
  }

  async function fetchAllOrders(status) {
    try {
      const url = status ? `/orders?status=${status}` : '/orders'
      const res = await api.get(url)
      allOrders.value = res.data
    } catch (e) {
      console.error('Fetch orders error:', e)
    }
  }

  async function fetchKPI() {
    try {
      const res = await api.get('/dispatch/kpi')
      kpi.value = res.data
    } catch (e) {
      console.error('Fetch KPI error:', e)
    }
  }

  async function fetchAlerts() {
    try {
      const res = await api.get('/dispatch/alerts')
      alerts.value = res.data
    } catch (e) {
      console.error('Fetch alerts error:', e)
    }
  }

  async function acknowledgeAlert(id) {
    try {
      await api.post(`/dispatch/alerts/${id}/ack`)
      alerts.value = alerts.value.filter(a => a.id !== id)
    } catch (e) {
      console.error('Acknowledge alert error:', e)
    }
  }

  async function fetchZoneBounds() {
    try {
      const res = await api.get('/dispatch/zones/bounds')
      zoneBounds.value = res.data
    } catch (e) {
      console.error('Fetch zone bounds error:', e)
    }
  }

  async function fetchZoneLoads() {
    try {
      const res = await api.get('/dispatch/zones/loads')
      zoneLoads.value = res.data
    } catch (e) {
      console.error('Fetch zone loads error:', e)
    }
  }

  return {
    riders,
    pendingOrders,
    allOrders,
    kpi,
    alerts,
    routes,
    zoneLoads,
    zoneBounds,
    dispatchSuggestions,
    idleRiders,
    deliveringRiders,
    setRiders,
    setPendingOrders,
    setAllOrders,
    setKPI,
    setAlerts,
    addAlert,
    setRoutes,
    setZoneLoads,
    setZoneBounds,
    addDispatchSuggestion,
    setDispatchSuggestions,
    fetchRiders,
    fetchPendingOrders,
    fetchAllOrders,
    fetchKPI,
    fetchAlerts,
    acknowledgeAlert,
    fetchZoneBounds,
    fetchZoneLoads
  }
})

import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'Dashboard',
    component: () => import('@/views/Dashboard.vue'),
    meta: { title: '调度面板' }
  },
  {
    path: '/orders',
    name: 'Orders',
    component: () => import('@/views/Orders.vue'),
    meta: { title: '订单管理' }
  },
  {
    path: '/riders',
    name: 'Riders',
    component: () => import('@/views/Riders.vue'),
    meta: { title: '骑手管理' }
  },
  {
    path: '/kpi',
    name: 'KPI',
    component: () => import('@/views/KPI.vue'),
    meta: { title: 'KPI统计' }
  },
  {
    path: '/alerts',
    name: 'Alerts',
    component: () => import('@/views/Alerts.vue'),
    meta: { title: '告警中心' }
  },
  {
    path: '/simulator',
    name: 'Simulator',
    component: () => import('@/views/Simulator.vue'),
    meta: { title: '模拟器' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

export default router

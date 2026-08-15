<template>
  <div class="alerts-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>告警中心</span>
          <el-badge :value="alerts.length" class="item">
            <el-button type="primary" @click="fetchAlerts">
              <el-icon><Refresh /></el-icon>
              刷新
            </el-button>
          </el-badge>
        </div>
      </template>

      <el-table :data="alerts" v-loading="loading">
        <el-table-column prop="alert_type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getAlertTypeTagType(row.alert_type)" size="small">
              {{ getAlertTypeLabel(row.alert_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="severity" label="级别" width="100">
          <template #default="{ row }">
            <el-tag :type="getSeverityTagType(row.severity)" size="small">
              {{ getSeverityLabel(row.severity) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="message" label="消息" min-width="200" />
        <el-table-column prop="created_at" label="时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.acknowledged" type="info" size="small">已处理</el-tag>
            <el-tag v-else type="danger" size="small">未处理</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="!row.acknowledged"
              size="small"
              type="primary"
              @click="acknowledge(row)"
            >
              确认
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useDispatchStore } from '@/stores/dispatch'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

const dispatchStore = useDispatchStore()
const { alerts } = storeToRefs(dispatchStore)

const loading = ref(false)

onMounted(() => {
  fetchAlerts()
})

async function fetchAlerts() {
  loading.value = true
  await dispatchStore.fetchAlerts()
  loading.value = false
}

async function acknowledge(alert) {
  await dispatchStore.acknowledgeAlert(alert.id)
  ElMessage.success('已确认')
}

function getAlertTypeTagType(type) {
  switch (type) {
    case 'timeout': return 'danger'
    case 'rider_offline': return 'warning'
    case 'assign_failed': return 'warning'
    case 'near_timeout': return 'info'
    case 'dispatch_suggestion': return 'primary'
    default: return 'info'
  }
}

function getAlertTypeLabel(type) {
  switch (type) {
    case 'timeout': return '超时'
    case 'rider_offline': return '骑手离线'
    case 'assign_failed': return '派单失败'
    case 'near_timeout': return '即将超时'
    case 'dispatch_suggestion': return '调度建议'
    default: return type
  }
}

function getSeverityTagType(severity) {
  switch (severity) {
    case 'high': return 'danger'
    case 'medium': return 'warning'
    case 'low': return 'info'
    default: return 'info'
  }
}

function getSeverityLabel(severity) {
  switch (severity) {
    case 'high': return '高'
    case 'medium': return '中'
    case 'low': return '低'
    default: return severity
  }
}

function formatTime(time) {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : ' - '
}
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

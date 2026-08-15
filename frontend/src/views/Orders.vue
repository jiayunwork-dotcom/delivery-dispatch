<template>
  <div class="orders-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>订单管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            新建订单
          </el-button>
        </div>
      </template>

      <el-form :inline="true" class="filter-form">
        <el-form-item label="状态">
          <el-select v-model="filterStatus" placeholder="全部" clearable @change="fetchOrders">
            <el-option label="待分配" value="pending" />
            <el-option label="已分配" value="assigned" />
            <el-option label="取货中" value="picking" />
            <el-option label="配送中" value="delivering" />
            <el-option label="已送达" value="delivered" />
            <el-option label="已取消" value="cancelled" />
          </el-select>
        </el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="filterPriority" placeholder="全部" clearable>
            <el-option label="普通" value="normal" />
            <el-option label="加急" value="urgent" />
            <el-option label="VIP" value="vip" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="fetchOrders">查询</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="allOrders" v-loading="loading" class="order-table">
        <el-table-column prop="order_no" label="订单号" width="150" />
        <el-table-column label="取货地址" min-width="150">
          <template #default="{ row }">
            {{ row.pickup_address || `${row.pickup_lat?.toFixed(4)}, ${row.pickup_lng?.toFixed(4)}` }}
          </template>
        </el-table-column>
        <el-table-column label="送货地址" min-width="150">
          <template #default="{ row }">
            {{ row.delivery_address || `${row.delivery_lat?.toFixed(4)}, ${row.delivery_lng?.toFixed(4)}` }}
          </template>
        </el-table-column>
        <el-table-column prop="priority" label="优先级" width="100">
          <template #default="{ row }">
            <el-tag :type="getPriorityType(row.priority)" size="small">
              {{ getPriorityLabel(row.priority) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="承诺送达" width="160">
          <template #default="{ row }">
            {{ formatTime(row.promised_time) }}
          </template>
        </el-table-column>
        <el-table-column prop="weight" label="重量" width="80" />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="viewOrder(row)">详情</el-button>
            <el-button
              v-if="row.status === 'pending'"
              size="small"
              type="primary"
              @click="assignOrder(row)"
            >
              分配
            </el-button>
            <el-button
              v-if="row.status === 'assigned'"
              size="small"
              @click="completeOrder(row)"
            >
              完成
            </el-button>
            <el-button
              v-if="row.status !== 'delivered' && row.status !== 'cancelled'"
              size="small"
              type="danger"
              @click="cancelOrder(row)"
            >
              取消
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showCreateDialog" title="新建订单" width="500px">
      <el-form :model="newOrder" label-width="100px">
        <el-form-item label="取货纬度">
          <el-input-number v-model="newOrder.pickup_lat" :precision="6" />
        </el-form-item>
        <el-form-item label="取货经度">
          <el-input-number v-model="newOrder.pickup_lng" :precision="6" />
        </el-form-item>
        <el-form-item label="送货纬度">
          <el-input-number v-model="newOrder.delivery_lat" :precision="6" />
        </el-form-item>
        <el-form-item label="送货经度">
          <el-input-number v-model="newOrder.delivery_lng" :precision="6" />
        </el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="newOrder.priority">
            <el-option label="普通" value="normal" />
            <el-option label="加急" value="urgent" />
            <el-option label="VIP" value="vip" />
          </el-select>
        </el-form-item>
        <el-form-item label="重量">
          <el-input-number v-model="newOrder.weight" :min="1" />
        </el-form-item>
        <el-form-item label="承诺分钟">
          <el-input-number v-model="newOrder.promised_minutes" :min="15" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createOrder">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showAssignDialog" title="手动派单" width="400px">
      <el-form label-width="80px">
        <el-form-item label="选择骑手">
          <el-select v-model="selectedRider" placeholder="请选择骑手">
            <el-option
              v-for="rider in availableRiders"
              :key="rider.id"
              :label="`${rider.name} (${rider.current_load}/${rider.max_capacity})`"
              :value="rider.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAssignDialog = false">取消</el-button>
        <el-button type="primary" @click="confirmAssign">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useDispatchStore } from '@/stores/dispatch'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/utils/api'
import dayjs from 'dayjs'

const dispatchStore = useDispatchStore()
const { allOrders, riders } = storeToRefs(dispatchStore)

const loading = ref(false)
const filterStatus = ref('')
const filterPriority = ref('')
const showCreateDialog = ref(false)
const showAssignDialog = ref(false)
const selectedOrder = ref(null)
const selectedRider = ref('')

const newOrder = ref({
  pickup_lat: 39.9042,
  pickup_lng: 116.4074,
  delivery_lat: 39.9142,
  delivery_lng: 116.4174,
  priority: 'normal',
  weight: 1,
  promised_minutes: 45
})

const availableRiders = computed(() => {
  return riders.filter(r => r.status !== 'offline' && r.status !== 'resting')
})

onMounted(() => {
  fetchOrders()
  dispatchStore.fetchRiders()
})

async function fetchOrders() {
  loading.value = true
  await dispatchStore.fetchAllOrders(filterStatus.value)
  loading.value = false
}

function resetFilters() {
  filterStatus.value = ''
  filterPriority.value = ''
  fetchOrders()
}

async function createOrder() {
  try {
    await api.post('/orders', newOrder.value)
    ElMessage.success('订单创建成功')
    showCreateDialog.value = false
    fetchOrders()
  } catch (e) {
    ElMessage.error('创建失败')
  }
}

function assignOrder(order) {
  selectedOrder.value = order
  selectedRider.value = ''
  showAssignDialog.value = true
}

async function confirmAssign() {
  if (!selectedRider.value) {
    ElMessage.warning('请选择骑手')
    return
  }

  try {
    await api.post(`/orders/${selectedOrder.value.id}/assign`, {
      rider_id: selectedRider.value
    })
    ElMessage.success('分配成功')
    showAssignDialog.value = false
    fetchOrders()
  } catch (e) {
    ElMessage.error('分配失败')
  }
}

async function completeOrder(order) {
  try {
    await ElMessageBox.confirm('确定要完成此订单吗？', '提示')
    await api.post(`/orders/${order.id}/complete`)
    ElMessage.success('订单已完成')
    fetchOrders()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

async function cancelOrder(order) {
  try {
    await ElMessageBox.confirm('确定要取消此订单吗？', '提示')
    await api.post(`/orders/${order.id}/cancel`)
    ElMessage.success('订单已取消')
    fetchOrders()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('操作失败')
    }
  }
}

function viewOrder(order) {
  console.log('View order:', order)
}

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
    case 'pending': return 'info'
    case 'assigned': return ''
    case 'picking': return 'warning'
    case 'delivering': return 'primary'
    case 'delivered': return 'success'
    case 'cancelled': return 'danger'
    default: return 'info'
  }
}

function getStatusLabel(status) {
  switch (status) {
    case 'pending': return '待分配'
    case 'assigned': return '已分配'
    case 'picking': return '取货中'
    case 'delivering': return '配送中'
    case 'delivered': return '已送达'
    case 'cancelled': return '已取消'
    default: return status
  }
}

function formatTime(time) {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm') : ' - '
}
</script>

<style scoped>
.filter-form {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>

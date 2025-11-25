<template>
  <div>
    <el-card>
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <span>排课列表</span>
          <el-button type="primary" @click="handleAdd" v-if="canEdit">
            <el-icon><Plus /></el-icon>
            新增排课
          </el-button>
        </div>
      </template>
      
      <el-table :data="schedules" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="课程" width="150">
          <template #default="{ row }">
            {{ row.course?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="教师" width="120">
          <template #default="{ row }">
            {{ row.teacher?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="开始时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.start_time) }}
          </template>
        </el-table-column>
        <el-table-column label="结束时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.end_time) }}
          </template>
        </el-table-column>
        <el-table-column prop="classroom" label="教室" width="100" />
        <el-table-column prop="capacity" label="容量" width="80" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button link type="primary" @click="viewAttendance(row)">签到</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import axios from '../utils/axios'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()
const schedules = ref([])
const loading = ref(false)

const canEdit = computed(() => {
  return ['admin', 'teacher'].includes(authStore.user?.role)
})

const loadSchedules = async () => {
  loading.value = true
  try {
    const { data } = await axios.get('/api/v1/schedules')
    schedules.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

const getStatusType = (status) => {
  const map = {
    'pending': 'info',
    'ongoing': 'warning',
    'completed': 'success',
    'cancelled': 'danger'
  }
  return map[status] || 'info'
}

const getStatusText = (status) => {
  const map = {
    'pending': '未开始',
    'ongoing': '进行中',
    'completed': '已完成',
    'cancelled': '已取消'
  }
  return map[status] || status
}

const handleAdd = () => {
  // 新增排课功能
}

const viewAttendance = (row) => {
  router.push(`/attendance?schedule_id=${row.id}`)
}

onMounted(() => {
  loadSchedules()
})
</script>

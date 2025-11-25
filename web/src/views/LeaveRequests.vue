<template>
  <div>
    <el-card>
      <template #header>
        <span>请假管理</span>
      </template>
      
      <el-table :data="leaves" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="学员">
          <template #default="{ row }">
            {{ row.student?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="课程">
          <template #default="{ row }">
            {{ row.schedule?.course?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="上课时间">
          <template #default="{ row }">
            {{ formatDateTime(row.schedule?.start_time) }}
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="请假原因" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="审批人">
          <template #default="{ row }">
            {{ row.approver?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="申请时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" v-if="canApprove">
          <template #default="{ row }">
            <template v-if="row.status === 'pending'">
              <el-button link type="success" @click="handleApprove(row.id)">
                批准
              </el-button>
              <el-button link type="danger" @click="handleReject(row.id)">
                拒绝
              </el-button>
            </template>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import axios from '../utils/axios'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()
const leaves = ref([])
const loading = ref(false)

const canApprove = computed(() => {
  return ['admin', 'teacher'].includes(authStore.user?.role)
})

const loadLeaves = async () => {
  loading.value = true
  try {
    const { data } = await axios.get('/api/v1/leave-requests')
    leaves.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handleApprove = async (id) => {
  try {
    await ElMessageBox.confirm('确认批准该请假申请？', '提示', {
      type: 'warning'
    })
    
    await axios.put(`/api/v1/leave-requests/${id}/approve`)
    ElMessage.success('已批准')
    loadLeaves()
  } catch (error) {
    if (error !== 'cancel') {
      console.error(error)
    }
  }
}

const handleReject = async (id) => {
  try {
    await ElMessageBox.confirm('确认拒绝该请假申请？', '提示', {
      type: 'warning'
    })
    
    await axios.put(`/api/v1/leave-requests/${id}/reject`)
    ElMessage.success('已拒绝')
    loadLeaves()
  } catch (error) {
    if (error !== 'cancel') {
      console.error(error)
    }
  }
}

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const getStatusType = (status) => {
  const map = {
    'pending': 'warning',
    'approved': 'success',
    'rejected': 'danger'
  }
  return map[status] || 'info'
}

const getStatusText = (status) => {
  const map = {
    'pending': '待审批',
    'approved': '已批准',
    'rejected': '已拒绝'
  }
  return map[status] || status
}

onMounted(() => {
  loadLeaves()
})
</script>

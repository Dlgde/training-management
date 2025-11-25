<template>
  <div>
    <el-card>
      <template #header>
        <div style="display: flex; justify-content: space-between; align-items: center;">
          <span>签到管理</span>
          <el-button type="primary" @click="dialogVisible = true">
            <el-icon><Plus /></el-icon>
            学员签到
          </el-button>
        </div>
      </template>
      
      <el-form inline style="margin-bottom: 20px;">
        <el-form-item label="排课">
          <el-select v-model="scheduleId" placeholder="选择排课" @change="loadAttendances">
            <el-option 
              v-for="schedule in schedules" 
              :key="schedule.id" 
              :label="`${schedule.course?.name} - ${formatDateTime(schedule.start_time)}`"
              :value="schedule.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      
      <el-table :data="attendances" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="学员" width="120">
          <template #default="{ row }">
            {{ row.student?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="签到时间" width="180">
          <template #default="{ row }">
            {{ formatDateTime(row.check_in_time) }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ getStatusText(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作员" width="120">
          <template #default="{ row }">
            {{ row.operator?.name || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" />
      </el-table>
    </el-card>
    
    <el-dialog v-model="dialogVisible" title="学员签到" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="排课">
          <el-select v-model="form.schedule_id" placeholder="选择排课">
            <el-option 
              v-for="schedule in schedules" 
              :key="schedule.id" 
              :label="`${schedule.course?.name} - ${formatDateTime(schedule.start_time)}`"
              :value="schedule.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="学员ID">
          <el-input-number v-model="form.student_id" :min="1" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status">
            <el-option label="正常" value="normal" />
            <el-option label="迟到" value="late" />
            <el-option label="请假" value="leave" />
            <el-option label="缺勤" value="absent" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.remark" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleCheckIn" :loading="submitting">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import axios from '../utils/axios'

const route = useRoute()
const schedules = ref([])
const attendances = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const submitting = ref(false)
const scheduleId = ref(null)

const form = ref({
  schedule_id: null,
  student_id: null,
  status: 'normal',
  remark: ''
})

const loadSchedules = async () => {
  try {
    const { data } = await axios.get('/api/v1/schedules')
    schedules.value = data.data || []
    
    if (route.query.schedule_id) {
      scheduleId.value = parseInt(route.query.schedule_id)
      loadAttendances()
    }
  } catch (error) {
    console.error(error)
  }
}

const loadAttendances = async () => {
  if (!scheduleId.value) return
  
  loading.value = true
  try {
    const { data } = await axios.get(`/api/v1/attendances/schedule/${scheduleId.value}`)
    attendances.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const handleCheckIn = async () => {
  submitting.value = true
  try {
    await axios.post('/api/v1/attendances/check-in', form.value)
    ElMessage.success('签到成功')
    dialogVisible.value = false
    loadAttendances()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-'
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN')
}

const getStatusType = (status) => {
  const map = {
    'normal': 'success',
    'late': 'warning',
    'leave': 'info',
    'absent': 'danger'
  }
  return map[status] || 'info'
}

const getStatusText = (status) => {
  const map = {
    'normal': '正常',
    'late': '迟到',
    'leave': '请假',
    'absent': '缺勤'
  }
  return map[status] || status
}

onMounted(() => {
  loadSchedules()
})
</script>

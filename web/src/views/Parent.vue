<template>
  <div>
    <el-card>
      <template #header>
        <span>我的孩子</span>
      </template>
      
      <el-table :data="students" v-loading="loading">
        <el-table-column prop="name" label="姓名" />
        <el-table-column prop="gender" label="性别" width="80" />
        <el-table-column label="出生日期" width="120">
          <template #default="{ row }">
            {{ row.birthday ? new Date(row.birthday).toLocaleDateString() : '-' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="300">
          <template #default="{ row }">
            <el-button link type="primary" @click="viewSchedules(row)">课程安排</el-button>
            <el-button link type="primary" @click="viewAttendances(row)">签到记录</el-button>
            <el-button link type="primary" @click="viewPackages(row)">课程包</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    
    <el-card style="margin-top: 20px;" v-if="selectedStudent">
      <template #header>
        <span>{{ selectedStudent.name }} - {{ currentView }}</span>
      </template>
      
      <el-table :data="currentData" v-loading="detailLoading">
        <template v-if="currentView === '课程安排'">
          <el-table-column label="课程">
            <template #default="{ row }">
              {{ row.course?.name || '-' }}
            </template>
          </el-table-column>
          <el-table-column label="教师">
            <template #default="{ row }">
              {{ row.teacher?.name || '-' }}
            </template>
          </el-table-column>
          <el-table-column label="上课时间">
            <template #default="{ row }">
              {{ formatDateTime(row.start_time) }}
            </template>
          </el-table-column>
          <el-table-column prop="classroom" label="教室" />
          <el-table-column label="操作" width="120">
            <template #default="{ row }">
              <el-button link type="primary" @click="requestLeave(row)">请假</el-button>
            </template>
          </el-table-column>
        </template>
        
        <template v-else-if="currentView === '签到记录'">
          <el-table-column label="课程">
            <template #default="{ row }">
              {{ row.schedule?.course?.name || '-' }}
            </template>
          </el-table-column>
          <el-table-column label="签到时间">
            <template #default="{ row }">
              {{ formatDateTime(row.check_in_time) }}
            </template>
          </el-table-column>
          <el-table-column label="状态">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)">
                {{ getStatusText(row.status) }}
              </el-tag>
            </template>
          </el-table-column>
        </template>
        
        <template v-else-if="currentView === '课程包'">
          <el-table-column label="课程">
            <template #default="{ row }">
              {{ row.course?.name || '-' }}
            </template>
          </el-table-column>
          <el-table-column prop="total_hours" label="总课时" />
          <el-table-column prop="remaining_hours" label="剩余课时" />
          <el-table-column label="有效期">
            <template #default="{ row }">
              {{ formatDate(row.valid_from) }} ~ {{ formatDate(row.valid_until) }}
            </template>
          </el-table-column>
          <el-table-column label="状态">
            <template #default="{ row }">
              <el-tag :type="row.active ? 'success' : 'info'">
                {{ row.active ? '有效' : '失效' }}
              </el-tag>
            </template>
          </el-table-column>
        </template>
      </el-table>
    </el-card>
    
    <el-dialog v-model="leaveDialogVisible" title="请假申请" width="500px">
      <el-form :model="leaveForm" label-width="100px">
        <el-form-item label="请假原因">
          <el-input v-model="leaveForm.reason" type="textarea" :rows="4" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="leaveDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitLeave" :loading="submitting">
          提交
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import axios from '../utils/axios'

const students = ref([])
const loading = ref(false)
const selectedStudent = ref(null)
const currentView = ref('')
const currentData = ref([])
const detailLoading = ref(false)
const leaveDialogVisible = ref(false)
const submitting = ref(false)

const leaveForm = ref({
  student_id: null,
  schedule_id: null,
  reason: ''
})

const loadStudents = async () => {
  loading.value = true
  try {
    const { data } = await axios.get('/api/v1/parent/students')
    students.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    loading.value = false
  }
}

const viewSchedules = async (student) => {
  selectedStudent.value = student
  currentView.value = '课程安排'
  detailLoading.value = true
  try {
    const { data } = await axios.get(`/api/v1/parent/students/${student.id}/schedules`)
    currentData.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    detailLoading.value = false
  }
}

const viewAttendances = async (student) => {
  selectedStudent.value = student
  currentView.value = '签到记录'
  detailLoading.value = true
  try {
    const { data } = await axios.get(`/api/v1/parent/students/${student.id}/attendances`)
    currentData.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    detailLoading.value = false
  }
}

const viewPackages = async (student) => {
  selectedStudent.value = student
  currentView.value = '课程包'
  detailLoading.value = true
  try {
    const { data } = await axios.get(`/api/v1/parent/students/${student.id}/packages`)
    currentData.value = data.data || []
  } catch (error) {
    console.error(error)
  } finally {
    detailLoading.value = false
  }
}

const requestLeave = (schedule) => {
  leaveForm.value = {
    student_id: selectedStudent.value.id,
    schedule_id: schedule.id,
    reason: ''
  }
  leaveDialogVisible.value = true
}

const submitLeave = async () => {
  submitting.value = true
  try {
    await axios.post('/api/v1/parent/leave-requests', leaveForm.value)
    ElMessage.success('请假申请已提交')
    leaveDialogVisible.value = false
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

const formatDateTime = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleDateString('zh-CN')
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
  loadStudents()
})
</script>

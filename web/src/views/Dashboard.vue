<template>
  <div>
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card>
          <el-statistic title="课程总数" :value="stats.courses">
            <template #prefix>
              <el-icon><Reading /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card>
          <el-statistic title="学员总数" :value="stats.students">
            <template #prefix>
              <el-icon><User /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card>
          <el-statistic title="今日签到" :value="stats.todayAttendance">
            <template #prefix>
              <el-icon><CircleCheck /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
      
      <el-col :span="6">
        <el-card>
          <el-statistic title="待审批请假" :value="stats.pendingLeaves">
            <template #prefix>
              <el-icon><Document /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
    </el-row>
    
    <el-card style="margin-top: 20px;">
      <template #header>
        <span>欢迎使用培训机构管理系统</span>
      </template>
      <p>当前用户：{{ authStore.user?.name }} ({{ getRoleName(authStore.user?.role) }})</p>
      <p>所属机构：{{ authStore.user?.institution_id || '超级管理员' }}</p>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()

const stats = ref({
  courses: 0,
  students: 0,
  todayAttendance: 0,
  pendingLeaves: 0
})

const getRoleName = (role) => {
  const roleMap = {
    'super_admin': '超级管理员',
    'admin': '机构管理员',
    'teacher': '教师',
    'parent': '家长'
  }
  return roleMap[role] || role
}

onMounted(() => {
  // 这里可以加载统计数据
  stats.value = {
    courses: 3,
    students: 3,
    todayAttendance: 0,
    pendingLeaves: 0
  }
})
</script>

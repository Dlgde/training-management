<template>
  <el-container class="layout-container">
    <el-aside width="200px">
      <div class="logo">
        <h3>培训管理系统</h3>
      </div>
      
      <el-menu
        :default-active="$route.path"
        router
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409EFF"
      >
        <el-menu-item index="/dashboard">
          <el-icon><HomeFilled /></el-icon>
          <span>首页</span>
        </el-menu-item>
        
        <el-menu-item index="/courses">
          <el-icon><Reading /></el-icon>
          <span>课程管理</span>
        </el-menu-item>
        
        <el-menu-item index="/students" v-if="isAdminOrTeacher">
          <el-icon><User /></el-icon>
          <span>学员管理</span>
        </el-menu-item>
        
        <el-menu-item index="/schedules">
          <el-icon><Calendar /></el-icon>
          <span>排课管理</span>
        </el-menu-item>
        
        <el-menu-item index="/attendance" v-if="isAdminOrTeacher">
          <el-icon><CircleCheck /></el-icon>
          <span>签到管理</span>
        </el-menu-item>
        
        <el-menu-item index="/parent" v-if="isParent">
          <el-icon><User /></el-icon>
          <span>我的孩子</span>
        </el-menu-item>
        
        <el-menu-item index="/leave-requests">
          <el-icon><Document /></el-icon>
          <span>请假管理</span>
        </el-menu-item>
      </el-menu>
    </el-aside>
    
    <el-container>
      <el-header>
        <div class="header-content">
          <span class="page-title">{{ $route.meta.title || '首页' }}</span>
          <div class="user-info">
            <el-dropdown @command="handleCommand">
              <span class="user-name">
                {{ authStore.user?.name }}
                <el-icon><ArrowDown /></el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="logout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </div>
      </el-header>
      
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const isAdminOrTeacher = computed(() => {
  return ['admin', 'teacher'].includes(authStore.user?.role)
})

const isParent = computed(() => {
  return authStore.user?.role === 'parent'
})

const handleCommand = (command) => {
  if (command === 'logout') {
    authStore.logout()
    router.push('/login')
  }
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.el-aside {
  background-color: #304156;
  color: #fff;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #2b3a4a;
}

.logo h3 {
  margin: 0;
  color: #fff;
  font-size: 16px;
}

.el-header {
  background-color: #fff;
  box-shadow: 0 1px 4px rgba(0,21,41,.08);
  display: flex;
  align-items: center;
  padding: 0 20px;
}

.header-content {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.page-title {
  font-size: 18px;
  font-weight: 500;
}

.user-name {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 5px;
}

.el-main {
  background-color: #f0f2f5;
  padding: 20px;
}
</style>

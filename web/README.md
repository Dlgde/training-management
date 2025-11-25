# 培训机构管理系统 - 前端

基于 Vue 3 + Element Plus 的培训机构管理系统前端应用。

## 技术栈

- Vue 3 - 渐进式 JavaScript 框架
- Vite - 下一代前端构建工具
- Vue Router - 官方路由管理器
- Pinia - Vue 状态管理
- Element Plus - Vue 3 组件库
- Axios - HTTP 客户端

## 功能特性

### 管理员/教师端
- ✅ 课程管理：创建、编辑课程
- ✅ 学员管理：学员信息管理
- ✅ 排课管理：查看课程安排
- ✅ 签到管理：学员签到、自动销课
- ✅ 请假审批：审批家长请假申请

### 家长端
- ✅ 查看孩子信息
- ✅ 查看课程安排
- ✅ 查看签到记录
- ✅ 查看课程包和剩余课时
- ✅ 提交请假申请

## 快速开始

### 1. 安装依赖

```bash
cd web
npm install
```

### 2. 启动开发服务器

```bash
npm run dev
```

前端将在 `http://localhost:3000` 启动。

### 3. 构建生产版本

```bash
npm run build
```

构建产物将生成在 `dist` 目录。

## 测试账号

| 用户名 | 密码 | 角色 | 说明 |
|--------|------|------|------|
| admin | password123 | 机构管理员 | 可以管理所有功能 |
| teacher1 | password123 | 教师 | 可以管理课程、签到 |
| parent1 | password123 | 家长 | 可以查看孩子信息 |

## 项目结构

```
web/
├── src/
│   ├── assets/          # 静态资源
│   ├── components/      # 公共组件
│   ├── layouts/         # 布局组件
│   │   └── MainLayout.vue
│   ├── router/          # 路由配置
│   │   └── index.js
│   ├── stores/          # 状态管理
│   │   └── auth.js
│   ├── utils/           # 工具函数
│   │   └── axios.js
│   ├── views/           # 页面组件
│   │   ├── Login.vue
│   │   ├── Dashboard.vue
│   │   ├── Courses.vue
│   │   ├── Students.vue
│   │   ├── Schedules.vue
│   │   ├── Attendance.vue
│   │   ├── Parent.vue
│   │   └── LeaveRequests.vue
│   ├── App.vue
│   └── main.js
├── index.html
├── package.json
├── vite.config.js
└── README.md
```

## 开发说明

### API 代理配置

开发环境下，API 请求会自动代理到后端服务器（`http://localhost:8080`）。

配置文件：`vite.config.js`

```javascript
server: {
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true
    }
  }
}
```

### 路由守卫

所有路由都需要登录认证，未登录用户会自动跳转到登录页。

配置文件：`src/router/index.js`

### 状态管理

使用 Pinia 管理全局状态，目前包含：
- 用户认证状态（token、用户信息）
- 登录/登出方法

配置文件：`src/stores/auth.js`

### HTTP 请求

使用 Axios 封装 HTTP 请求，自动添加认证 Token，统一处理错误。

配置文件：`src/utils/axios.js`

## 页面说明

### 登录页 (Login.vue)
- 用户登录
- 显示测试账号信息

### 首页 (Dashboard.vue)
- 显示统计数据
- 欢迎信息

### 课程管理 (Courses.vue)
- 课程列表
- 创建/编辑课程（管理员、教师）

### 学员管理 (Students.vue)
- 学员列表
- 创建/编辑学员（管理员、教师）
- 查看课程包

### 排课管理 (Schedules.vue)
- 排课列表
- 查看课程详情
- 跳转到签到页面

### 签到管理 (Attendance.vue)
- 学员签到
- 查看签到记录
- 支持正常、迟到、请假、缺勤状态

### 家长端 (Parent.vue)
- 查看孩子列表
- 查看课程安排
- 查看签到记录
- 查看课程包
- 提交请假申请

### 请假管理 (LeaveRequests.vue)
- 请假申请列表
- 审批请假（管理员、教师）

## 注意事项

1. 确保后端服务已启动（`http://localhost:8080`）
2. 首次登录需要使用测试账号
3. Token 存储在 localStorage 中
4. 不同角色看到的菜单和功能不同

## 浏览器支持

- Chrome (推荐)
- Firefox
- Safari
- Edge

## License

MIT

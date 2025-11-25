# 前端使用指南

## 快速启动

### 1. 安装依赖

```bash
cd web
npm install
```

### 2. 启动前端开发服务器

```bash
npm run dev
```

前端将在 **http://localhost:3000** 启动。

### 3. 访问系统

在浏览器中打开：http://localhost:3000

## 测试账号

| 用户名 | 密码 | 角色 | 功能 |
|--------|------|------|------|
| admin | password123 | 机构管理员 | 所有管理功能 |
| teacher1 | password123 | 教师 | 课程、学员、签到管理 |
| parent1 | password123 | 家长 | 查看孩子信息、请假 |

## 功能演示

### 管理员/教师功能

1. **课程管理**
   - 查看课程列表
   - 创建新课程
   - 编辑课程信息

2. **学员管理**
   - 查看学员列表
   - 添加新学员
   - 编辑学员信息
   - 查看学员课程包

3. **排课管理**
   - 查看所有排课
   - 查看课程详情
   - 跳转到签到页面

4. **签到管理**
   - 选择排课
   - 学员签到（正常/迟到/请假/缺勤）
   - 查看签到记录
   - 自动销课

5. **请假审批**
   - 查看请假申请列表
   - 批准/拒绝请假申请

### 家长功能

1. **我的孩子**
   - 查看孩子基本信息
   - 查看课程安排
   - 查看签到记录
   - 查看课程包和剩余课时
   - 提交请假申请

## 系统截图说明

### 登录页面
- 输入用户名和密码
- 显示测试账号信息
- 点击登录按钮

### 首页
- 显示统计数据（课程数、学员数等）
- 显示当前用户信息

### 课程管理
- 表格展示所有课程
- 点击"新增课程"按钮创建课程
- 点击"编辑"按钮修改课程

### 学员管理
- 表格展示所有学员
- 显示学员基本信息和家长信息
- 点击"新增学员"按钮添加学员

### 签到管理
- 选择排课后显示签到记录
- 点击"学员签到"按钮进行签到
- 选择签到状态（正常/迟到/请假/缺勤）
- 正常和迟到会自动扣除课时

### 家长端
- 显示孩子列表
- 点击"课程安排"查看未来的课程
- 点击"签到记录"查看历史签到
- 点击"课程包"查看剩余课时
- 点击"请假"提交请假申请

## 技术特性

### 响应式设计
- 自适应不同屏幕尺寸
- 移动端友好

### 权限控制
- 不同角色看到不同菜单
- 自动隐藏无权限的功能

### 用户体验
- 加载状态提示
- 操作成功/失败提示
- 确认对话框
- 表单验证

### 数据交互
- 自动添加认证 Token
- 统一错误处理
- 自动跳转登录页（Token 过期）

## 开发说明

### 添加新页面

1. 在 `src/views/` 创建新的 Vue 组件
2. 在 `src/router/index.js` 添加路由配置
3. 在 `src/layouts/MainLayout.vue` 添加菜单项

### 调用 API

```javascript
import axios from '../utils/axios'

// GET 请求
const { data } = await axios.get('/api/v1/courses')

// POST 请求
await axios.post('/api/v1/courses', {
  name: '课程名称',
  type: '课程类型'
})

// PUT 请求
await axios.put('/api/v1/courses/1', {
  name: '新名称'
})

// DELETE 请求
await axios.delete('/api/v1/courses/1')
```

### 状态管理

```javascript
import { useAuthStore } from '../stores/auth'

const authStore = useAuthStore()

// 获取用户信息
console.log(authStore.user)

// 获取 Token
console.log(authStore.token)

// 登出
authStore.logout()
```

## 常见问题

### Q: 前端启动后无法访问？
A: 检查端口 3000 是否被占用，可以在 `vite.config.js` 中修改端口。

### Q: API 请求失败？
A: 确保后端服务已启动在 `http://localhost:8080`。

### Q: 登录后立即跳转到登录页？
A: 检查后端是否正常运行，Token 是否正确返回。

### Q: 某些功能看不到？
A: 检查当前登录用户的角色权限，不同角色看到的功能不同。

### Q: 如何修改 API 地址？
A: 修改 `vite.config.js` 中的 proxy 配置。

## 生产部署

### 构建

```bash
cd web
npm run build
```

### 部署

将 `dist` 目录部署到 Web 服务器（如 Nginx）：

```nginx
server {
    listen 80;
    server_name your-domain.com;
    
    root /path/to/dist;
    index index.html;
    
    location / {
        try_files $uri $uri/ /index.html;
    }
    
    location /api {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

## 下一步

- [ ] 添加更多统计图表
- [ ] 完善课程包管理
- [ ] 添加消息通知功能
- [ ] 优化移动端体验
- [ ] 添加数据导出功能

## 技术支持

如有问题，请查看：
- 后端 API 文档：http://localhost:8080/swagger/index.html
- 项目 README：`README.md`
- API 文档：`API.md`

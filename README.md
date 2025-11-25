# 培训机构课程记录管理系统

基于 Golang + Gin 框架的培训机构课程记录管理系统，支持课程管理、学员签到、销课记录等功能。

## 功能特性

### 核心功能
- 课程管理：创建课程、排课、课程包管理
- 学员管理：学员信息、课程包、剩余课时
- 签到功能：扫码签到、手动签到、迟到/请假/缺勤管理
- 销课功能：自动销课、手动销课、销课记录
- 请假审批：家长申请、教师/管理员审批

### 用户角色
- 超级管理员：系统配置、机构管理
- 机构管理员：机构内所有功能管理
- 教师/教务：课程管理、签到销课
- 家长：查看孩子信息、请假申请

## 技术栈

- Golang 1.21+
- Gin Web Framework
- GORM (ORM)
- MySQL
- JWT 认证

## 项目结构

```
.
├── cmd/server/          # 后端应用入口
├── internal/            # 后端业务逻辑
├── web/                 # 前端项目
├── docs/                # Swagger 文档
├── scripts/             # 脚本文件
├── API.md               # API 文档
├── SWAGGER.md           # Swagger 使用说明
├── FRONTEND.md          # 前端使用指南
└── README.md
```

## 快速开始

### 后端启动

#### 1. 安装依赖

```bash
go mod download
```

### 2. 配置数据库

创建 MySQL 数据库：

```sql
CREATE DATABASE training_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

复制配置文件并修改：

```bash
cp .env.example .env
# 编辑 .env 文件，配置数据库连接信息
```

#### 3. 运行后端服务

```bash
go run cmd/server/main.go
```

后端服务将在 `http://localhost:8080` 启动。

### 前端启动

#### 1. 安装依赖

```bash
cd web
npm install
```

#### 2. 启动开发服务器

```bash
npm run dev
```

前端将在 `http://localhost:3000` 启动。

### 访问系统

- **前端界面**：http://localhost:3000
- **Swagger 文档**：http://localhost:8080/swagger/index.html
- **健康检查**：http://localhost:8080/health

## API 文档

### 认证接口

#### 登录
```
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "password"
}
```

### 机构管理（超级管理员）

```
POST   /api/v1/institutions      创建机构
GET    /api/v1/institutions      机构列表
GET    /api/v1/institutions/:id  机构详情
PUT    /api/v1/institutions/:id  更新机构
DELETE /api/v1/institutions/:id  删除机构
```

### 学员管理

```
POST /api/v1/students      创建学员
GET  /api/v1/students      学员列表
GET  /api/v1/students/:id  学员详情
PUT  /api/v1/students/:id  更新学员
```

### 课程管理

```
POST /api/v1/courses      创建课程
GET  /api/v1/courses      课程列表
GET  /api/v1/courses/:id  课程详情
PUT  /api/v1/courses/:id  更新课程
```

### 排课管理

```
POST /api/v1/schedules      创建排课
GET  /api/v1/schedules      排课列表
GET  /api/v1/schedules/:id  排课详情
PUT  /api/v1/schedules/:id  更新排课
```

### 签到管理

```
POST /api/v1/attendances/check-in                学员签到
GET  /api/v1/attendances/schedule/:schedule_id   查询排课签到记录
PUT  /api/v1/attendances/:id                     更新签到记录
```

签到请求示例：
```json
{
  "schedule_id": 1,
  "student_id": 1,
  "status": "normal",
  "remark": ""
}
```

状态值：`normal`（正常）、`late`（迟到）、`leave`（请假）、`absent`（缺勤）

### 销课记录

```
GET /api/v1/consumptions                    销课记录列表
GET /api/v1/consumptions/student/:student_id  学员销课记录
```

### 家长端接口

```
GET  /api/v1/parent/students                    我的孩子列表
GET  /api/v1/parent/students/:id/schedules      孩子的课程安排
GET  /api/v1/parent/students/:id/attendances    孩子的签到记录
GET  /api/v1/parent/students/:id/packages       孩子的课程包
POST /api/v1/parent/leave-requests              提交请假申请
```

### 请假审批

```
GET /api/v1/leave-requests           请假申请列表
PUT /api/v1/leave-requests/:id/approve  批准请假
PUT /api/v1/leave-requests/:id/reject   拒绝请假
```

## 项目结构

```
.
├── cmd/
│   └── server/          # 应用入口
├── internal/
│   ├── config/          # 配置管理
│   ├── database/        # 数据库初始化
│   ├── handlers/        # HTTP 处理器
│   ├── middleware/      # 中间件
│   ├── models/          # 数据模型
│   ├── router/          # 路由配置
│   └── utils/           # 工具函数
├── .env.example         # 配置示例
├── go.mod
└── README.md
```

## 业务规则

### 签到规则
- 签到时自动销课（正常、迟到状态）
- 请假不销课
- 缺勤是否销课可配置

### 销课规则
- 签到成功自动扣除课时
- 优先使用即将过期的课程包
- 课时不足时签到失败

### 数据隔离
- 不同机构数据严格隔离
- 家长只能查看自己孩子的信息
- 教师只能操作本机构数据

## 开发说明

### 添加新功能
1. 在 `internal/models/` 添加数据模型
2. 在 `internal/handlers/` 添加处理器
3. 在 `internal/router/router.go` 注册路由
4. 更新数据库迁移

### 认证说明
除登录接口外，所有接口都需要在 Header 中携带 JWT Token：

```
Authorization: Bearer <token>
```

## 文档

- **API 文档**：`API.md` - 完整的 RESTful API 文档
- **Swagger 文档**：`SWAGGER.md` - Swagger UI 使用说明
- **前端文档**：`FRONTEND.md` - 前端使用指南
- **前端 README**：`web/README.md` - 前端项目说明

## 技术栈

### 后端
- Golang 1.21+
- Gin Web Framework
- GORM (ORM)
- MySQL
- JWT 认证
- Swagger 文档

### 前端
- Vue 3
- Vite
- Vue Router
- Pinia
- Element Plus
- Axios

## 功能特性

### 核心功能
✅ 用户认证和权限管理  
✅ 课程管理  
✅ 学员管理  
✅ 排课管理  
✅ 签到管理（自动销课）  
✅ 课程包管理  
✅ 请假审批  
✅ 家长端功能  
✅ Swagger API 文档  
✅ 前端管理界面  

### 用户角色
- **超级管理员**：系统配置、机构管理
- **机构管理员**：机构内所有功能管理
- **教师/教务**：课程管理、签到销课
- **家长**：查看孩子信息、请假申请

## 测试账号

所有测试账号的密码都是：`password123`

| 用户名 | 角色 | 说明 |
|--------|------|------|
| superadmin | 超级管理员 | 可以管理所有机构 |
| admin | 机构管理员 | 可以管理机构内所有功能 |
| teacher1 | 教师 | 可以管理课程、签到销课 |
| parent1 | 家长 | 可以查看孩子信息、请假 |

## 开发说明

### 后端开发

添加新的 API 接口：
1. 在 `internal/models/` 添加数据模型
2. 在 `internal/handlers/` 添加处理器
3. 在 `internal/router/router.go` 注册路由
4. 添加 Swagger 注解
5. 重新生成文档：`swag init -g cmd/server/main.go -o docs`

### 前端开发

添加新页面：
1. 在 `web/src/views/` 创建 Vue 组件
2. 在 `web/src/router/index.js` 添加路由
3. 在 `web/src/layouts/MainLayout.vue` 添加菜单

## 生产部署

### 后端部署

```bash
# 构建
go build -o training-server cmd/server/main.go

# 运行
./training-server
```

### 前端部署

```bash
cd web
npm run build
# 将 dist 目录部署到 Web 服务器
```

## License

MIT

效果图

![alt text](image-1.png)

![alt text](image.png)


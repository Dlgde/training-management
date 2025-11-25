# 快速上手指南

## 系统概述

培训机构课程记录管理系统是一个完整的全栈应用，包含：
- **后端**：Golang + Gin + MySQL
- **前端**：Vue 3 + Element Plus
- **文档**：Swagger API 文档

## 一键启动

### 前提条件

1. 已安装 Go 1.21+
2. 已安装 Node.js 16+
3. 已安装 MySQL 5.7+
4. MySQL 已创建数据库 `training_management`

### 启动步骤

#### 1. 启动后端（终端 1）

```bash
# 安装依赖
go mod download

# 配置数据库（编辑 .env 文件）
# DB_PASSWORD=你的MySQL密码

# 启动服务
go run cmd/server/main.go
```

后端启动在：http://localhost:8080

#### 2. 启动前端（终端 2）

```bash
# 进入前端目录
cd web

# 安装依赖（首次运行）
npm install

# 启动开发服务器
npm run dev
```

前端启动在：http://localhost:3000

#### 3. 访问系统

打开浏览器访问：**http://localhost:3000**

使用测试账号登录：
- 用户名：`admin`
- 密码：`password123`

## 功能演示

### 1. 管理员登录

1. 访问 http://localhost:3000
2. 输入用户名：`admin`，密码：`password123`
3. 点击登录

### 2. 查看课程

1. 点击左侧菜单"课程管理"
2. 查看已有的 3 门课程
3. 点击"新增课程"可以创建新课程

### 3. 查看学员

1. 点击左侧菜单"学员管理"
2. 查看已有的 3 个学员
3. 可以看到学员的家长信息

### 4. 查看排课

1. 点击左侧菜单"排课管理"
2. 查看未来的课程安排
3. 点击"签到"可以跳转到签到页面

### 5. 学员签到

1. 点击左侧菜单"签到管理"
2. 选择一个排课
3. 点击"学员签到"
4. 填写学员 ID（如：1）
5. 选择状态（正常/迟到/请假/缺勤）
6. 点击确定
7. 正常和迟到会自动扣除课时

### 6. 家长端功能

1. 退出登录
2. 使用家长账号登录：`parent1` / `password123`
3. 点击"我的孩子"
4. 查看孩子的课程安排、签到记录、课程包
5. 可以提交请假申请

### 7. 请假审批

1. 使用管理员账号登录
2. 点击"请假管理"
3. 查看待审批的请假申请
4. 点击"批准"或"拒绝"

## API 文档

### Swagger UI

访问：http://localhost:8080/swagger/index.html

1. 点击右上角"Authorize"按钮
2. 先调用 `/api/v1/auth/login` 接口获取 token
3. 输入 `Bearer <token>`
4. 现在可以测试所有接口了

### Markdown 文档

查看 `API.md` 文件，包含所有 31 个接口的详细说明。

## 测试数据

系统已预置测试数据：

### 用户账号
- `superadmin` / `password123` - 超级管理员
- `admin` / `password123` - 机构管理员
- `teacher1` / `password123` - 教师
- `teacher2` / `password123` - 教师
- `parent1` / `password123` - 家长（张三）
- `parent2` / `password123` - 家长（李四）

### 课程
- 少儿编程入门
- 数学思维训练
- 英语口语

### 学员
- 张小明（家长：张三）
- 张小红（家长：张三）
- 李小华（家长：李四）

### 课程包
- 每个学员都有对应的课程包和剩余课时

### 排课
- 已安排未来的 4 节课

## 目录结构

```
training-management/
├── cmd/server/              # 后端入口
├── internal/
│   ├── config/             # 配置
│   ├── database/           # 数据库
│   ├── handlers/           # 处理器
│   ├── middleware/         # 中间件
│   ├── models/             # 数据模型
│   ├── router/             # 路由
│   └── utils/              # 工具
├── web/                    # 前端项目
│   ├── src/
│   │   ├── layouts/       # 布局
│   │   ├── router/        # 路由
│   │   ├── stores/        # 状态管理
│   │   ├── utils/         # 工具
│   │   └── views/         # 页面
│   ├── package.json
│   └── vite.config.js
├── docs/                   # Swagger 文档
├── scripts/                # 脚本
├── .env                    # 环境配置
├── go.mod                  # Go 依赖
├── API.md                  # API 文档
├── SWAGGER.md              # Swagger 说明
├── FRONTEND.md             # 前端指南
└── README.md               # 项目说明
```

## 常见问题

### Q: 后端启动失败，提示数据库连接错误？
A: 检查 `.env` 文件中的数据库配置，确保 MySQL 已启动且密码正确。

### Q: 前端启动失败？
A: 确保已安装 Node.js，并在 `web` 目录下运行 `npm install`。

### Q: 登录后提示 401 错误？
A: 确保后端服务已启动，检查浏览器控制台的网络请求。

### Q: 签到后没有自动销课？
A: 检查学员是否有有效的课程包，且剩余课时大于 0。

### Q: 如何重置测试数据？
A: 重新执行 `scripts/init_data.sql` 文件。

```bash
mysql -u root -p909923 training_management < scripts/init_data.sql
```

## 下一步

### 学习资源
- **Go 语言**：https://go.dev/doc/
- **Gin 框架**：https://gin-gonic.com/
- **Vue 3**：https://vuejs.org/
- **Element Plus**：https://element-plus.org/

### 扩展功能
- [ ] 添加数据统计图表
- [ ] 完善课程包购买流程
- [ ] 添加消息通知功能
- [ ] 支持扫码签到
- [ ] 添加财务管理模块
- [ ] 支持多机构管理

### 开发建议
1. 先熟悉现有功能
2. 查看 API 文档了解接口
3. 阅读代码理解业务逻辑
4. 尝试添加新功能
5. 参考 Swagger 注解规范

## 技术支持

如有问题，请查看：
- `README.md` - 项目总览
- `API.md` - API 接口文档
- `SWAGGER.md` - Swagger 使用说明
- `FRONTEND.md` - 前端使用指南
- `web/README.md` - 前端项目说明

## 祝你使用愉快！🎉

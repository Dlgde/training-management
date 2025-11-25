# Swagger API 文档使用说明

## 访问地址

Swagger UI 文档地址：**http://localhost:8080/swagger/index.html**

## 使用步骤

### 1. 访问 Swagger UI

在浏览器中打开：`http://localhost:8080/swagger/index.html`

你会看到一个交互式的 API 文档界面，列出了所有可用的 API 接口。

### 2. 认证设置

大部分接口需要认证才能访问。按照以下步骤设置认证：

1. 点击页面右上角的 **Authorize** 按钮（或锁图标）
2. 在弹出的对话框中输入：`Bearer <your_token>`
   - 注意：需要先调用登录接口获取 token
3. 点击 **Authorize** 按钮确认
4. 点击 **Close** 关闭对话框

### 3. 获取 Token

#### 方法一：使用 Swagger UI

1. 找到 **认证** 分组下的 `POST /api/v1/auth/login` 接口
2. 点击展开
3. 点击 **Try it out** 按钮
4. 在 Request body 中输入：
```json
{
  "username": "admin",
  "password": "password123"
}
```
5. 点击 **Execute** 按钮
6. 在 Response 中复制返回的 `token` 值
7. 点击页面右上角的 **Authorize** 按钮，输入 `Bearer <复制的token>`

#### 方法二：使用 curl

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"password123"}'
```

### 4. 测试接口

认证设置完成后，你可以测试任何接口：

1. 找到你想测试的接口
2. 点击展开
3. 点击 **Try it out** 按钮
4. 填写必要的参数
5. 点击 **Execute** 按钮
6. 查看 Response 结果

## 测试账号

所有测试账号的密码都是：`password123`

| 用户名 | 角色 | 说明 |
|--------|------|------|
| superadmin | 超级管理员 | 可以管理所有机构 |
| admin | 机构管理员 | 可以管理机构内所有功能 |
| teacher1 | 教师 | 可以管理课程、签到销课 |
| teacher2 | 教师 | 可以管理课程、签到销课 |
| parent1 | 家长 | 可以查看孩子信息、请假 |
| parent2 | 家长 | 可以查看孩子信息、请假 |

## API 分组说明

### 认证
- `POST /auth/login` - 用户登录

### 课程管理
- `GET /courses` - 课程列表
- `POST /courses` - 创建课程
- `GET /courses/{id}` - 课程详情
- `PUT /courses/{id}` - 更新课程

### 学员管理
- `GET /students` - 学员列表
- `POST /students` - 创建学员
- `GET /students/{id}` - 学员详情
- `PUT /students/{id}` - 更新学员

### 签到管理
- `POST /attendances/check-in` - 学员签到
- `GET /attendances/schedule/{schedule_id}` - 查询排课签到记录
- `PUT /attendances/{id}` - 更新签到记录

### 家长端
- `GET /parent/students` - 我的孩子列表
- `GET /parent/students/{id}/schedules` - 孩子的课程安排
- `GET /parent/students/{id}/attendances` - 孩子的签到记录
- `GET /parent/students/{id}/packages` - 孩子的课程包
- `POST /parent/leave-requests` - 提交请假申请

## 常见问题

### Q: 为什么接口返回 401 Unauthorized？
A: 需要先登录获取 token，然后在 Swagger UI 右上角点击 Authorize 按钮设置认证。

### Q: 为什么接口返回 403 Forbidden？
A: 当前用户没有权限访问该接口。请使用有相应权限的账号登录。

### Q: 如何重新生成 Swagger 文档？
A: 在项目根目录执行：
```bash
swag init -g cmd/server/main.go -o docs
```

### Q: 如何添加新的 API 文档？
A: 在 handler 函数上方添加 Swagger 注解，然后重新生成文档。例如：
```go
// FunctionName 函数说明
// @Summary 简短描述
// @Description 详细描述
// @Tags 标签分组
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param paramName body Type true "参数说明"
// @Success 200 {object} ResponseType "成功响应"
// @Failure 400 {object} map[string]string "错误响应"
// @Router /path [method]
func (h *Handler) FunctionName(c *gin.Context) {
    // 函数实现
}
```

## 其他文档格式

除了 Swagger UI，你还可以访问：

- JSON 格式：http://localhost:8080/swagger/doc.json
- YAML 格式：查看 `docs/swagger.yaml` 文件

## 导出 API 文档

你可以将 Swagger 文档导出为其他格式：

1. 访问 http://localhost:8080/swagger/doc.json
2. 复制 JSON 内容
3. 导入到 Postman、Insomnia 等 API 测试工具

或者使用在线工具：
- https://editor.swagger.io/ - 在线编辑和预览
- https://www.postman.com/ - 导入到 Postman

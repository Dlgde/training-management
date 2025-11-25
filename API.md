# API 接口文档

## 基础信息

- 基础URL: `http://localhost:8080`
- 所有接口（除登录外）需要在 Header 中携带 JWT Token
- Token 格式: `Authorization: Bearer <token>`

## 认证接口

### 1. 用户登录

**接口**: `POST /api/v1/auth/login`

**请求体**:
```json
{
  "username": "admin",
  "password": "password123"
}
```

**响应**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "admin",
    "name": "管理员",
    "role": "admin",
    "institution_id": 1
  }
}
```

---

## 机构管理（超级管理员）

### 2. 创建机构

**接口**: `POST /api/v1/institutions`

**权限**: super_admin

**请求体**:
```json
{
  "name": "阳光培训机构",
  "address": "北京市朝阳区xxx路xxx号",
  "phone": "010-12345678",
  "active": true
}
```

**响应**:
```json
{
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "阳光培训机构",
    "address": "北京市朝阳区xxx路xxx号",
    "phone": "010-12345678",
    "active": true,
    "created_at": "2025-11-25T16:00:00Z",
    "updated_at": "2025-11-25T16:00:00Z"
  }
}
```

### 3. 机构列表

**接口**: `GET /api/v1/institutions`

**权限**: super_admin

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "name": "阳光培训机构",
      "address": "北京市朝阳区xxx路xxx号",
      "phone": "010-12345678",
      "active": true,
      "created_at": "2025-11-25T16:00:00Z",
      "updated_at": "2025-11-25T16:00:00Z"
    }
  ]
}
```

### 4. 机构详情

**接口**: `GET /api/v1/institutions/:id`

**权限**: super_admin

### 5. 更新机构

**接口**: `PUT /api/v1/institutions/:id`

**权限**: super_admin

### 6. 删除机构

**接口**: `DELETE /api/v1/institutions/:id`

**权限**: super_admin

---

## 学员管理

### 7. 创建学员

**接口**: `POST /api/v1/students`

**权限**: admin, teacher

**请求体**:
```json
{
  "name": "张小明",
  "gender": "男",
  "birthday": "2015-05-20T00:00:00Z",
  "parent_id": 2,
  "active": true
}
```

**响应**:
```json
{
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "张小明",
    "gender": "男",
    "birthday": "2015-05-20T00:00:00Z",
    "institution_id": 1,
    "parent_id": 2,
    "active": true,
    "created_at": "2025-11-25T16:00:00Z",
    "updated_at": "2025-11-25T16:00:00Z"
  }
}
```

### 8. 学员列表

**接口**: `GET /api/v1/students`

**权限**: admin, teacher

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "name": "张小明",
      "gender": "男",
      "birthday": "2015-05-20T00:00:00Z",
      "institution_id": 1,
      "parent_id": 2,
      "active": true,
      "parent": {
        "id": 2,
        "username": "parent001",
        "name": "张三",
        "phone": "13800138000",
        "role": "parent"
      }
    }
  ]
}
```

### 9. 学员详情

**接口**: `GET /api/v1/students/:id`

**权限**: admin, teacher

### 10. 更新学员

**接口**: `PUT /api/v1/students/:id`

**权限**: admin, teacher

---

## 课程管理

### 11. 创建课程

**接口**: `POST /api/v1/courses`

**权限**: admin, teacher

**请求体**:
```json
{
  "name": "少儿编程入门",
  "type": "编程",
  "description": "适合6-12岁儿童的编程启蒙课程",
  "active": true
}
```

**响应**:
```json
{
  "message": "创建成功",
  "data": {
    "id": 1,
    "name": "少儿编程入门",
    "type": "编程",
    "description": "适合6-12岁儿童的编程启蒙课程",
    "institution_id": 1,
    "active": true,
    "created_at": "2025-11-25T16:00:00Z",
    "updated_at": "2025-11-25T16:00:00Z"
  }
}
```

### 12. 课程列表

**接口**: `GET /api/v1/courses`

**权限**: 所有已认证用户

### 13. 课程详情

**接口**: `GET /api/v1/courses/:id`

**权限**: 所有已认证用户

### 14. 更新课程

**接口**: `PUT /api/v1/courses/:id`

**权限**: admin, teacher

---

## 排课管理

### 15. 创建排课

**接口**: `POST /api/v1/schedules`

**权限**: admin, teacher

**请求体**:
```json
{
  "course_id": 1,
  "teacher_id": 3,
  "start_time": "2025-11-26T14:00:00Z",
  "end_time": "2025-11-26T16:00:00Z",
  "classroom": "A101",
  "capacity": 20,
  "status": "pending"
}
```

**响应**:
```json
{
  "message": "创建成功",
  "data": {
    "id": 1,
    "course_id": 1,
    "teacher_id": 3,
    "start_time": "2025-11-26T14:00:00Z",
    "end_time": "2025-11-26T16:00:00Z",
    "classroom": "A101",
    "capacity": 20,
    "status": "pending",
    "institution_id": 1,
    "created_at": "2025-11-25T16:00:00Z",
    "updated_at": "2025-11-25T16:00:00Z"
  }
}
```

### 16. 排课列表

**接口**: `GET /api/v1/schedules`

**权限**: 所有已认证用户

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "course_id": 1,
      "teacher_id": 3,
      "start_time": "2025-11-26T14:00:00Z",
      "end_time": "2025-11-26T16:00:00Z",
      "classroom": "A101",
      "capacity": 20,
      "status": "pending",
      "course": {
        "id": 1,
        "name": "少儿编程入门"
      },
      "teacher": {
        "id": 3,
        "name": "李老师"
      }
    }
  ]
}
```

### 17. 排课详情

**接口**: `GET /api/v1/schedules/:id`

**权限**: 所有已认证用户

### 18. 更新排课

**接口**: `PUT /api/v1/schedules/:id`

**权限**: admin, teacher

---

## 签到管理

### 19. 学员签到

**接口**: `POST /api/v1/attendances/check-in`

**权限**: admin, teacher

**请求体**:
```json
{
  "schedule_id": 1,
  "student_id": 1,
  "status": "normal",
  "remark": ""
}
```

**状态值**:
- `normal`: 正常
- `late`: 迟到
- `leave`: 请假
- `absent`: 缺勤

**响应**:
```json
{
  "message": "签到成功",
  "data": {
    "id": 1,
    "schedule_id": 1,
    "student_id": 1,
    "check_in_time": "2025-11-26T14:05:00Z",
    "status": "normal",
    "operator_id": 3,
    "remark": "",
    "created_at": "2025-11-26T14:05:00Z",
    "updated_at": "2025-11-26T14:05:00Z"
  }
}
```

**说明**: 
- 正常签到和迟到会自动销课（扣除1课时）
- 请假和缺勤不会自动销课

### 20. 查询排课签到记录

**接口**: `GET /api/v1/attendances/schedule/:schedule_id`

**权限**: admin, teacher

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "schedule_id": 1,
      "student_id": 1,
      "check_in_time": "2025-11-26T14:05:00Z",
      "status": "normal",
      "operator_id": 3,
      "student": {
        "id": 1,
        "name": "张小明"
      },
      "operator": {
        "id": 3,
        "name": "李老师"
      }
    }
  ]
}
```

### 21. 更新签到记录

**接口**: `PUT /api/v1/attendances/:id`

**权限**: admin, teacher

**请求体**:
```json
{
  "status": "late",
  "remark": "迟到10分钟"
}
```

---

## 销课记录

### 22. 销课记录列表

**接口**: `GET /api/v1/consumptions`

**权限**: 所有已认证用户

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "package_id": 1,
      "student_id": 1,
      "schedule_id": 1,
      "hours": 1,
      "operator_id": 3,
      "remark": "签到自动销课",
      "student": {
        "id": 1,
        "name": "张小明"
      },
      "schedule": {
        "id": 1,
        "start_time": "2025-11-26T14:00:00Z"
      },
      "operator": {
        "id": 3,
        "name": "李老师"
      },
      "created_at": "2025-11-26T14:05:00Z"
    }
  ]
}
```

### 23. 学员销课记录

**接口**: `GET /api/v1/consumptions/student/:student_id`

**权限**: 所有已认证用户

---

## 家长端接口

### 24. 我的孩子列表

**接口**: `GET /api/v1/parent/students`

**权限**: parent

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "name": "张小明",
      "gender": "男",
      "birthday": "2015-05-20T00:00:00Z",
      "institution_id": 1,
      "parent_id": 2,
      "active": true
    }
  ]
}
```

### 25. 孩子的课程安排

**接口**: `GET /api/v1/parent/students/:id/schedules`

**权限**: parent

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "course_id": 1,
      "start_time": "2025-11-26T14:00:00Z",
      "end_time": "2025-11-26T16:00:00Z",
      "classroom": "A101",
      "course": {
        "id": 1,
        "name": "少儿编程入门"
      },
      "teacher": {
        "id": 3,
        "name": "李老师"
      }
    }
  ]
}
```

### 26. 孩子的签到记录

**接口**: `GET /api/v1/parent/students/:id/attendances`

**权限**: parent

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "schedule_id": 1,
      "student_id": 1,
      "check_in_time": "2025-11-26T14:05:00Z",
      "status": "normal",
      "schedule": {
        "id": 1,
        "start_time": "2025-11-26T14:00:00Z",
        "course": {
          "id": 1,
          "name": "少儿编程入门"
        }
      }
    }
  ]
}
```

### 27. 孩子的课程包

**接口**: `GET /api/v1/parent/students/:id/packages`

**权限**: parent

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "student_id": 1,
      "course_id": 1,
      "total_hours": 20,
      "remaining_hours": 15,
      "price": 2000.00,
      "valid_from": "2025-11-01T00:00:00Z",
      "valid_until": "2026-11-01T00:00:00Z",
      "active": true,
      "course": {
        "id": 1,
        "name": "少儿编程入门"
      }
    }
  ]
}
```

### 28. 提交请假申请

**接口**: `POST /api/v1/parent/leave-requests`

**权限**: parent

**请求体**:
```json
{
  "student_id": 1,
  "schedule_id": 1,
  "reason": "孩子身体不适，需要请假"
}
```

**响应**:
```json
{
  "message": "请假申请已提交",
  "data": {
    "id": 1,
    "student_id": 1,
    "schedule_id": 1,
    "reason": "孩子身体不适，需要请假",
    "status": "pending",
    "created_at": "2025-11-25T16:00:00Z"
  }
}
```

---

## 请假审批

### 29. 请假申请列表

**接口**: `GET /api/v1/leave-requests`

**权限**: 所有已认证用户

**响应**:
```json
{
  "data": [
    {
      "id": 1,
      "student_id": 1,
      "schedule_id": 1,
      "reason": "孩子身体不适，需要请假",
      "status": "pending",
      "student": {
        "id": 1,
        "name": "张小明"
      },
      "schedule": {
        "id": 1,
        "start_time": "2025-11-26T14:00:00Z"
      },
      "created_at": "2025-11-25T16:00:00Z"
    }
  ]
}
```

### 30. 批准请假

**接口**: `PUT /api/v1/leave-requests/:id/approve`

**权限**: admin, teacher

**响应**:
```json
{
  "message": "审批通过",
  "data": {
    "id": 1,
    "student_id": 1,
    "schedule_id": 1,
    "reason": "孩子身体不适，需要请假",
    "status": "approved",
    "approver_id": 3,
    "approved_at": "2025-11-25T16:30:00Z"
  }
}
```

**说明**: 批准后会自动创建请假状态的签到记录

### 31. 拒绝请假

**接口**: `PUT /api/v1/leave-requests/:id/reject`

**权限**: admin, teacher

**响应**:
```json
{
  "message": "已拒绝",
  "data": {
    "id": 1,
    "status": "rejected",
    "approver_id": 3,
    "approved_at": "2025-11-25T16:30:00Z"
  }
}
```

---

## 错误响应格式

所有错误响应格式统一为：

```json
{
  "error": "错误信息描述"
}
```

常见 HTTP 状态码：
- `200`: 成功
- `400`: 请求参数错误
- `401`: 未认证或令牌无效
- `403`: 权限不足
- `404`: 资源不存在
- `500`: 服务器内部错误

---

## 使用示例

### 完整流程示例

1. **登录获取 Token**
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"password123"}'
```

2. **创建学员**
```bash
curl -X POST http://localhost:8080/api/v1/students \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{
    "name": "张小明",
    "gender": "男",
    "parent_id": 2
  }'
```

3. **学员签到**
```bash
curl -X POST http://localhost:8080/api/v1/attendances/check-in \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{
    "schedule_id": 1,
    "student_id": 1,
    "status": "normal"
  }'
```

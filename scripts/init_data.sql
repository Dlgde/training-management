-- 初始化测试数据

-- 1. 创建机构
INSERT INTO institutions (name, address, phone, active, created_at, updated_at) VALUES
('阳光培训机构', '北京市朝阳区xxx路xxx号', '010-12345678', 1, NOW(), NOW());

-- 2. 创建用户（密码都是 password123，已加密）
-- 超级管理员
INSERT INTO users (username, password, name, phone, role, institution_id, active, created_at, updated_at) VALUES
('superadmin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '超级管理员', '13900000000', 'super_admin', NULL, 1, NOW(), NOW());

-- 机构管理员
INSERT INTO users (username, password, name, phone, role, institution_id, active, created_at, updated_at) VALUES
('admin', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '张管理', '13900000001', 'admin', 1, 1, NOW(), NOW());

-- 教师
INSERT INTO users (username, password, name, phone, role, institution_id, active, created_at, updated_at) VALUES
('teacher1', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '李老师', '13900000002', 'teacher', 1, 1, NOW(), NOW()),
('teacher2', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '王老师', '13900000003', 'teacher', 1, 1, NOW(), NOW());

-- 家长
INSERT INTO users (username, password, name, phone, role, institution_id, active, created_at, updated_at) VALUES
('parent1', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '张三', '13800138001', 'parent', 1, 1, NOW(), NOW()),
('parent2', '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy', '李四', '13800138002', 'parent', 1, 1, NOW(), NOW());

-- 3. 创建学员
INSERT INTO students (name, gender, birthday, institution_id, parent_id, active, created_at, updated_at) VALUES
('张小明', '男', '2015-05-20', 1, 5, 1, NOW(), NOW()),
('张小红', '女', '2016-08-15', 1, 5, 1, NOW(), NOW()),
('李小华', '男', '2014-03-10', 1, 6, 1, NOW(), NOW());

-- 4. 创建课程
INSERT INTO courses (name, type, description, institution_id, active, created_at, updated_at) VALUES
('少儿编程入门', '编程', '适合6-12岁儿童的编程启蒙课程', 1, 1, NOW(), NOW()),
('数学思维训练', '数学', '培养孩子的数学思维能力', 1, 1, NOW(), NOW()),
('英语口语', '英语', '提升英语口语表达能力', 1, 1, NOW(), NOW());

-- 5. 创建课程包
INSERT INTO course_packages (student_id, course_id, total_hours, remaining_hours, price, valid_from, valid_until, active, created_at, updated_at) VALUES
(1, 1, 20, 20, 2000.00, '2025-11-01', '2026-11-01', 1, NOW(), NOW()),
(1, 2, 15, 15, 1500.00, '2025-11-01', '2026-11-01', 1, NOW(), NOW()),
(2, 1, 20, 18, 2000.00, '2025-11-01', '2026-11-01', 1, NOW(), NOW()),
(3, 3, 30, 25, 3000.00, '2025-11-01', '2026-11-01', 1, NOW(), NOW());

-- 6. 创建排课（未来的课程）
INSERT INTO schedules (course_id, teacher_id, start_time, end_time, classroom, capacity, status, institution_id, created_at, updated_at) VALUES
(1, 3, '2025-11-26 14:00:00', '2025-11-26 16:00:00', 'A101', 20, 'pending', 1, NOW(), NOW()),
(1, 3, '2025-11-27 14:00:00', '2025-11-27 16:00:00', 'A101', 20, 'pending', 1, NOW(), NOW()),
(2, 4, '2025-11-26 10:00:00', '2025-11-26 12:00:00', 'B201', 15, 'pending', 1, NOW(), NOW()),
(3, 4, '2025-11-28 15:00:00', '2025-11-28 17:00:00', 'C301', 10, 'pending', 1, NOW(), NOW());

-- 完成
SELECT '测试数据初始化完成！' as message;
SELECT '所有用户的密码都是: password123' as note;

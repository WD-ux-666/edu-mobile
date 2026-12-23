-- ============================================================
-- 毕设演示用假数据
-- 密码统一为 123456（bcrypt 哈希）
-- ============================================================

USE edu_mobile;

-- 关外键检查，用 TRUNCATE 重置自增 ID 到 1
SET FOREIGN_KEY_CHECKS = 0;
TRUNCATE TABLE schedules;
TRUNCATE TABLE scores;
TRUNCATE TABLE courses;
TRUNCATE TABLE users;
TRUNCATE TABLE announcements;
SET FOREIGN_KEY_CHECKS = 1;

-- --- 用户 ---
INSERT INTO users (username, password, name, role, college, major, grade, class_name) VALUES
('20260001', '$2a$10$BiAiKoZRxVC4wK3XrXDbauHpAQliObCS5LxmqKYT6tIzmcFu9QfNe', '张三', 'student', '计算机学院', '软件工程', '2024', '软工2401'),
('20260002', '$2a$10$BiAiKoZRxVC4wK3XrXDbauHpAQliObCS5LxmqKYT6tIzmcFu9QfNe', '李四', 'student', '计算机学院', '软件工程', '2024', '软工2401'),
('admin',     '$2a$10$BiAiKoZRxVC4wK3XrXDbauHpAQliObCS5LxmqKYT6tIzmcFu9QfNe', '系统管理员', 'admin',   NULL,          NULL,      NULL,   NULL);

-- --- 课程 ---
INSERT INTO courses (course_code, name, teacher, credit, semester) VALUES
('CS101', '高等数学',   '张老师', 4.0, '2026-2027-1'),
('CS102', '大学英语',   '李老师', 3.0, '2026-2027-1'),
('CS103', '程序设计',   '王老师', 4.0, '2026-2027-1'),
('CS104', '操作系统',   '周老师', 3.5, '2026-2027-1'),
('CS105', '数据库原理', '吴老师', 3.0, '2026-2027-1'),
('PE001', '体育',       '赵老师', 1.0, '2026-2027-1');

-- --- 张三的课表（第 15 周为例，覆盖 1-16 周） ---
-- 假设 张三 id=1, 课程 id 对应上面插入顺序
INSERT INTO schedules (user_id, course_id, week, day_of_week, start_period, end_period, classroom) VALUES
-- 周一：高数 + 英语
(1, 1, 15, 1, 1, 2, 'A101'),
(1, 2, 15, 1, 3, 4, 'A102'),
-- 周二：程序设计
(1, 3, 15, 2, 1, 2, '机房3'),
-- 周三：体育
(1, 6, 15, 3, 5, 6, '操场'),
-- 周四：操作系统
(1, 4, 15, 4, 1, 4, 'A201'),
-- 周五：数据库
(1, 5, 15, 5, 3, 4, '机房2'),
-- 同样课表复制到 1-16 周（除了第 15 周之外也有课）
(1, 1, 14, 1, 1, 2, 'A101'),
(1, 2, 14, 1, 3, 4, 'A102'),
(1, 3, 14, 2, 1, 2, '机房3'),
(1, 4, 14, 4, 1, 4, 'A201'),
(1, 5, 14, 5, 3, 4, '机房2');

-- --- 成绩 ---
INSERT INTO scores (user_id, course_id, score, semester) VALUES
(1, 1, 92.5, '2026-2027-1'),
(1, 2, 85.0, '2026-2027-1'),
(1, 3, 88.0, '2026-2027-1'),
(1, 4, NULL, '2026-2027-1'),  -- 还没考完
(1, 5, NULL, '2026-2027-1'),
(1, 6, 78.0, '2026-2027-1'),
-- 上学期历史成绩
(1, 1, 87.0, '2025-2026-2'),
(1, 3, 91.0, '2025-2026-2');

INSERT INTO announcements (title, content, category, published_at) VALUES
('关于 2026-2027 学年第一学期期末考试安排的通知',
 '各位同学：\n\n本学期期末考试将于第 17 周进行，具体安排请登录教务系统查看。\n\n请提前做好复习准备。',
 '教务', '2026-12-18 09:00:00'),
('图书馆元旦开放时间调整',
 '元旦假期期间，图书馆开放时间调整为 9:00-17:00，请各位同学合理安排学习时间。',
 '通知', '2026-12-20 14:30:00'),
('校园歌手大赛开始报名',
 '校园歌手大赛即日起开始报名，报名截止时间为 12 月 30 日，欢迎同学们踊跃参加。',
 '活动', '2026-12-22 10:00:00');
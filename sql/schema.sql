-- ============================================================
-- 教务系统 · 毕设数据库初始化脚本
-- MySQL 8.4
-- 运行方式：mysql -u root -p < sql/schema.sql
-- 或在 MySQL Workbench 里直接执行本文件
-- ============================================================

CREATE DATABASE IF NOT EXISTS edu_mobile
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE edu_mobile;

-- ------------------------------------------------------------
-- 1. 用户表（学生 / 老师 / 管理员，毕设只实现学生端）
-- ------------------------------------------------------------
DROP TABLE IF EXISTS users;
CREATE TABLE users (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  username     VARCHAR(32)  NOT NULL UNIQUE COMMENT '学号 / 工号',
  password     VARCHAR(128) NOT NULL COMMENT 'bcrypt 哈希',
  name         VARCHAR(32)  NOT NULL COMMENT '姓名',
  role         VARCHAR(16)  NOT NULL DEFAULT 'student' COMMENT 'student | teacher | admin',
  college      VARCHAR(64)  DEFAULT NULL COMMENT '学院',
  major        VARCHAR(64)  DEFAULT NULL COMMENT '专业',
  grade        VARCHAR(16)  DEFAULT NULL COMMENT '年级 / 入学年份',
  class_name   VARCHAR(32)  DEFAULT NULL COMMENT '班级',
  created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  INDEX idx_role (role)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- ------------------------------------------------------------
-- 2. 课程表（一门课程的元信息）
-- ------------------------------------------------------------
DROP TABLE IF EXISTS courses;
CREATE TABLE courses (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  course_code  VARCHAR(16)  NOT NULL UNIQUE COMMENT '课程代码，如 CS101',
  name         VARCHAR(64)  NOT NULL COMMENT '课程名',
  teacher      VARCHAR(32)  NOT NULL COMMENT '授课老师',
  credit       DECIMAL(3,1) NOT NULL DEFAULT 0 COMMENT '学分',
  semester     VARCHAR(16)  NOT NULL COMMENT '2026-2027-1',
  created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  INDEX idx_semester (semester)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='课程表';

-- ------------------------------------------------------------
-- 3. 课表表（某周、某天、某节的上课记录）
-- ------------------------------------------------------------
DROP TABLE IF EXISTS schedules;
CREATE TABLE schedules (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id      BIGINT UNSIGNED NOT NULL COMMENT '属于哪个学生',
  course_id    BIGINT UNSIGNED NOT NULL,
  week         TINYINT UNSIGNED NOT NULL COMMENT '第几周（1-25）',
  day_of_week  TINYINT UNSIGNED NOT NULL COMMENT '周几（1=周一 ... 7=周日）',
  start_period TINYINT UNSIGNED NOT NULL COMMENT '开始节次（1-12）',
  end_period   TINYINT UNSIGNED NOT NULL COMMENT '结束节次',
  classroom    VARCHAR(64)  DEFAULT NULL COMMENT '教室',
  created_at   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_user_week_day_period (user_id, week, day_of_week, start_period),
  INDEX idx_user_week (user_id, week),
  CONSTRAINT fk_schedules_user   FOREIGN KEY (user_id)   REFERENCES users   (id) ON DELETE CASCADE,
  CONSTRAINT fk_schedules_course FOREIGN KEY (course_id) REFERENCES courses (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='课表表';

-- ------------------------------------------------------------
-- 4. 成绩表
-- ------------------------------------------------------------
DROP TABLE IF EXISTS scores;
CREATE TABLE scores (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  user_id      BIGINT UNSIGNED NOT NULL,
  course_id    BIGINT UNSIGNED NOT NULL,
  score        DECIMAL(5,2)  DEFAULT NULL COMMENT '百分制成绩',
  semester     VARCHAR(16)   NOT NULL,
  created_at   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE KEY uk_user_course_semester (user_id, course_id, semester),
  INDEX idx_user_semester (user_id, semester),
  CONSTRAINT fk_scores_user   FOREIGN KEY (user_id)   REFERENCES users   (id) ON DELETE CASCADE,
  CONSTRAINT fk_scores_course FOREIGN KEY (course_id) REFERENCES courses (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='成绩表';

CREATE TABLE announcements (
  id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  title        VARCHAR(128) NOT NULL COMMENT '标题',
  content      TEXT NOT NULL COMMENT '正文',
  category     VARCHAR(32) NOT NULL DEFAULT '通知' COMMENT '通知 | 教务 | 活动',
  published_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '发布时间',
  INDEX idx_published_at (published_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='公告表';
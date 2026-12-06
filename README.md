# 教务系统移动端

本科毕业设计项目。将现有 PC 端教务系统改造为移动端（H5）适配版本，前后端同仓库维护。

## 技术栈

| 层 | 选型 |
| --- | --- |
| 前端 | Vue 3 + Vite + Vue Router + Pinia + Vant 4（移动端 UI）+ Axios |
| 后端 | Node.js + Express + mysql2 + JSON Web Token |
| 数据库 | MySQL 8.4 |
| 工程 | pnpm workspace（`frontend/` + `backend/`） |

## 目录结构

```
edu-mobile/
├─ frontend/          # 移动端 H5
│  └─ src/
│     ├─ api/         # 接口封装
│     ├─ router/      # 路由
│     ├─ stores/      # Pinia 状态
│     ├─ utils/       # 请求封装等
│     └─ views/       # 页面
├─ backend/           # 接口服务
│  ├─ scripts/        # 数据库初始化脚本
│  └─ src/
│     ├─ middleware/  # 中间件（鉴权等）
│     ├─ routes/      # 路由
│     └─ utils/       # 工具
├─ sql/               # 建表与初始数据脚本
└─ docs/              # 需求、设计、接口文档
```

## 本地开发

```bash
# 1. 安装依赖（仓库根目录执行，一次装好前后端）
pnpm install

# 2. 启动 MySQL 服务
net start MySQL84

# 3. 初始化数据库
node backend/scripts/init-db.mjs --seed

# 4. 同时启动前端与后端
pnpm dev
```

- 前端：<http://localhost:5173>
- 后端：<http://localhost:3000/api/health>

> 手机真机调试：手机与电脑连同一 WiFi，浏览器打开 `http://<电脑局域网IP>:5173`。

## 约定

- 接口统一前缀 `/api`，前端通过 Vite 代理转发到 3000 端口。
- 统一响应体：`{ "code": 0, "message": "ok", "data": ... }`。
- 移动端按 375px 设计稿，`px` 在构建时自动转 `vw`。

# 教务系统小程序版

本科毕业设计项目。将现有 PC 端教务系统改造为微信小程序版，前后端同仓库维护。

## 技术栈

| 层 | 选型 |
| --- | --- |
| 前端 | 原生微信小程序（WXML / WXSS / JS）+ `wx.request` |
| 后端 | Node.js + Express + mysql2 + JSON Web Token |
| 数据库 | MySQL 8.4 |
| 工具 | 微信开发者工具（Stable 版）|

## 目录结构

```
edu-mobile/
├─ miniprogram/          # 微信小程序端（原 frontend/ 改名而来）
│  ├─ app.js / app.json / app.wxss
│  ├─ project.config.json  # 微信开发者工具项目配置
│  ├─ sitemap.json
│  ├─ api/                # 后端接口封装
│  ├─ utils/              # 请求封装等
│  ├─ components/         # 自定义组件
│  └─ pages/              # 页面
│     ├─ login/           # 登录
│     ├─ index/           # 首页（个人中心）
│     ├─ schedule/        # 课表
│     ├─ score/           # 成绩
│     └─ mine/            # 我的
├─ backend/              # Express 接口服务（与小程序/H5 共享）
│  ├─ scripts/            # 数据库初始化脚本
│  └─ src/
│     ├─ middleware/      # 鉴权等中间件
│     ├─ routes/          # 路由
│     └─ utils/           # 工具
├─ sql/                  # 建表与初始数据脚本
└─ docs/                 # 需求、设计、接口文档
```

## 本地开发

### 1. 启动后端

```bash
# 安装依赖（第一次）
cd backend
npm install

# 启动 MySQL
net start MySQL84

# 初始化数据库
node scripts/init-db.mjs --seed

# 启动服务（http://localhost:3000）
npm run dev
```

### 2. 启动小程序

1. 打开 **微信开发者工具**（Stable 版）
2. 选择「导入项目」→ 目录选择仓库根目录下的 `miniprogram/`
3. AppID 可以先选「测试号」（免注册）
4. 开发者工具右上角「详情 → 本地设置」勾选 **不校验合法域名**
5. 点击编译预览

> 真机调试：手机与电脑连同一 WiFi，后端的 `BASE_URL`（`miniprogram/utils/request.js`）把 `localhost` 改成电脑局域网 IP（如 `http://192.168.1.100:3000`）。正式发布时必须改成公网 HTTPS 域名。

## 约定

- 后端接口统一前缀 `/api`，统一响应体 `{ code: 0, message: "ok", data: ... }`
- `utils/request.js` 是唯一的请求入口，换真实接口或换 H5 端只改这一处
- 小程序不使用 cookie，登录态用 JWT 放在 `Authorization: Bearer xxx` 请求头
- 主题色 `#3a4a6b`（与原 PC 端保持一致）

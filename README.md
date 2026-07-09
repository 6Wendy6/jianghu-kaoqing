# 江湖考勤

江湖考勤是江湖Agent小工具中的人事考勤系统。当前已经从单个静态 HTML 原型升级为前后端项目：

- `frontend/`：Vue 3 + Vite + TypeScript
- `backend/`：Go + Gin + PostgreSQL
- `legacy/index.html`：旧版单文件原型备份

## 功能范围

- 月报数据：按月展示月报、查看人员明细、生成统计。
- 考勤统计：按月按考勤分组生成统计结果。
- 直播/特殊考勤：对直播或特殊人工单独统计。
- 花名册维护：维护人员信息、离职时间、无需统计、人员类型和考勤分组。
- 考勤规则：维护分组、人员归属和应出勤天数。

## 本地启动

后端：

```bash
cd backend
cp .env.example .env
go run ./cmd/server
```

前端：

```bash
cd frontend
cp .env.example .env.local
npm install
npm run dev
```

默认地址：

```text
前端：http://localhost:5173
后端：http://localhost:8080/api
```

## PostgreSQL

后端会读取 `backend/.env` 中的 `DATABASE_URL`。如果没有配置或连接失败，会自动退回内存存储，方便本地预览。

```env
DATABASE_URL=postgres://user:password@localhost:5432/jianghu_kaoqing?sslmode=disable
```

当前数据库采用 `app_state` JSONB 状态表，后续可以按业务增长拆成正式关系表。

## 验证命令

前端：

```bash
cd frontend
npm run build
```

后端：

```bash
cd backend
go test ./... -count=1
go vet ./...
```

## 企业微信接入说明

后续接入企业微信工作台时，推荐路径：

```text
企业微信工作台 -> HTTPS 域名 -> Vue 前端 -> Go 后端 -> 企业微信 OAuth / 通讯录接口
```

企业微信凭据只能放在后端 `.env`，不要写入前端或提交到仓库。

# MEMORY.md

## Project Facts

- Project name: jianghu-kaoqing.
- Repository: `6Wendy6/jianghu-kaoqing`.
- Workspace root: `/Users/chaoyun/Desktop/meimeng/jianghu-kaoqing`.
- Date initialized: 2026-07-09.
- Current implementation: Vue 3 + Vite + TypeScript frontend in `frontend/`, Go + Gin backend in `backend/`, and legacy static prototype at `legacy/index.html`.
- Primary scope: 人事考勤工具，包括月报数据、考勤统计、直播/特殊考勤、花名册维护、考勤规则。

## Decisions

- 2026-07-09: Initialized the empty GitHub repository with `AGENTS.md`, `MEMORY.md`, `README.md`, and the current static attendance-tool `index.html`.
- 2026-07-09: Do not store Enterprise WeChat credential values in the repository; future values should live in backend `.env` only.
- 2026-07-09: Migrated the attendance tool from a single static HTML file into a frontend/backend structure: `frontend/` uses Vue 3 + Vite + TypeScript, `backend/` uses Go + Gin and can persist state to PostgreSQL via a JSONB `app_state` table. The old static file was moved to `legacy/index.html`.

## Pitfalls / Constraints

- `legacy/index.html` is only a reference prototype. The active implementation is `frontend/` + `backend/`.
- If `DATABASE_URL` is empty or unavailable, the backend falls back to in-memory storage for local preview.
- Current source data files remain in the research workspace and were not copied into this repository.
- Enterprise WeChat Workbench can provide app entry and identity, but it does not host this static page or backend service.

## External Resource Locations

- Source workspace: `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划`.
- Source attendance rule document: `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/江湖考勤自动核算-核对说明.md`.
- Source May attendance files:
  - `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/2026.5总部打卡月报.xlsx`
  - `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/江湖考勤-5月.xlsx`

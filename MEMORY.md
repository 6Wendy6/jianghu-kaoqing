# MEMORY.md

## Project Facts

- Project name: jianghu-kaoqing.
- Repository: `6Wendy6/jianghu-kaoqing`.
- Workspace root: `/Users/chaoyun/Desktop/meimeng/jianghu-kaoqing`.
- Date initialized: 2026-07-09.
- Current implementation: standalone static `index.html` copied from `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/index.html`.
- Primary scope: 人事考勤工具，包括月报数据、考勤统计、直播/特殊考勤、花名册维护、考勤规则。

## Decisions

- 2026-07-09: Initialized the empty GitHub repository with `AGENTS.md`, `MEMORY.md`, `README.md`, and the current static attendance-tool `index.html`.
- 2026-07-09: Do not store Enterprise WeChat credential values in the repository; future values should live in backend `.env` only.

## Pitfalls / Constraints

- `index.html` is currently a static prototype and includes browser-side state. Do not assume it has production backend persistence yet.
- Current source data files remain in the research workspace and were not copied into this repository.
- Enterprise WeChat Workbench can provide app entry and identity, but it does not host this static page or backend service.

## External Resource Locations

- Source workspace: `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划`.
- Source attendance rule document: `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/江湖考勤自动核算-核对说明.md`.
- Source May attendance files:
  - `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/2026.5总部打卡月报.xlsx`
  - `/Users/chaoyun/Desktop/meimeng/美梦调研与优化计划/江湖考勤-5月.xlsx`

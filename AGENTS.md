# AGENTS.md

## Project

- Project name: jianghu-kaoqing
- Repository: `6Wendy6/jianghu-kaoqing`
- Workspace root: `/Users/chaoyun/Desktop/meimeng/jianghu-kaoqing`
- Last updated: 2026-07-09

## Owner Preferences

- Default language: Chinese.
- Explain decisions with "why" and user/business impact, not only implementation details.
- Start from first principles: clarify the real problem, choose the direct path, and point out flawed assumptions.
- For work requests, read `AGENTS.md` and `MEMORY.md` before changing files or external state.
- Update `MEMORY.md` when learning durable project facts, decisions, pitfalls, user corrections, or external resource locations.
- Do not store credential values in memory; record only credential locations.

## Project Context

- This repository contains the Jianghu attendance tool prototype for HR attendance monthly report import, roster maintenance, attendance rules, monthly statistics, and export.
- Current delivery is a Vue 3 + Vite + TypeScript frontend in `frontend/` and a Go + Gin backend in `backend/`.
- The old standalone static HTML prototype is preserved at `legacy/index.html`.
- The app is intended to become an Enterprise WeChat Workbench entry later; Enterprise WeChat secrets must stay in backend `.env` files, never in frontend code.

## Engineering Rules

- Preserve source attendance spreadsheets and HR rule documents in the original research workspace unless Wendy explicitly asks to copy them here.
- Keep `legacy/index.html` as reference material unless Wendy explicitly asks to delete it.
- Frontend changes should stay inside `frontend/`; backend changes should stay inside `backend/`.
- Do not commit real Enterprise WeChat CorpID, AgentId, Secret, database credentials, or JWT secrets.
- Prefer small scoped changes and verify browser-visible behavior after UI edits.

## Verification

- Frontend: `cd frontend && npm run build`.
- Backend: `cd backend && go test ./... -count=1 && go vet ./...`.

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
- Current delivery is a standalone static HTML prototype in `index.html`.
- The app is intended to become an Enterprise WeChat Workbench entry later; Enterprise WeChat secrets must stay in backend `.env` files, never in frontend code.

## Engineering Rules

- Preserve source attendance spreadsheets and HR rule documents in the original research workspace unless Wendy explicitly asks to copy them here.
- Keep the static prototype runnable by opening `index.html` directly unless the project is intentionally migrated to a build framework.
- Do not commit real Enterprise WeChat CorpID, AgentId, Secret, database credentials, or JWT secrets.
- Prefer small scoped changes and verify browser-visible behavior after UI edits.

## Verification

- For the current static prototype, run a lightweight script syntax check after edits.
- If this repository is migrated to Vue/Vite or a backend later, add the real build/test commands here.

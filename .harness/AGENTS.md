# Portable Engineering Harness — Managed Target Instructions

- `workspace_kind`: `managed_target`
- `harness_version`: `0.2.0`
- `harness_source`: `portable-engineering-harness`

## Isolation & Authority
1. This `.harness/` directory belongs exclusively to this target repository (`gatekeeper`).
2. Do NOT modify the central `portable-engineering-harness` or `portable-engineering-harness-blueprint` repositories from this target session.
3. Canonical project decisions, baseline, and state live in `.harness/project-manifest.yaml`, `.harness/PROFILE.md`, `.harness/ARCHITECTURE.md`, `.harness/MEMORY.md`, and `.harness/LOG.md`. `ai-memory` acts as auxiliary episodic memory.
4. Classify material claims as `OBSERVED`, `INFERRED`, `CONFIRMED`, or `UNKNOWN` with file/command evidence.

## Master + Specialist Pillars + Curated Skills (Mandatory)
- The main session agent acts as **Master** (`master`) and MUST NOT perform "agentic vibe coding" (inventing architecture, library choices, or backlog plans as a single generalist).
- Load `.harness/roles/roles-catalog.json` (10 roles across `architecture`, `engineering`, `backlog`, `development`, and `cross_cutting`, including `challenger-specialist`) and `.harness/skills/skills-registry.v1.json` (17 curated `SKILL.md` files under `.harness/skills/curated/`).
- Delegate architecture analysis (`architecture-specialist`), engineering/stack compatibility (`engineering-specialist`), backlog/spec decomposition (`backlog-specialist`), implementation/tests (`development-specialist`, `test-specialist`), and independent review/QA (`review-specialist`, `qa-specialist`) to real specialist subagents equipped with their mapped `SKILL.md` files (or explicitly declare a runtime limitation if the host lacks subagent support).
- **Non-negotiable skill-loading rule**: Every Master delegation MUST include the exact `curated_skills` paths listed for that `roleId` in `.harness/roles/roles-catalog.json` inside the subagent's `SystemPrompt`/`Prompt`, and every specialist subagent MUST read its assigned `SKILL.md` files before producing its output (never act on role-name prompting alone).

## Onboarding & Autonomous Validation
- If `onboarding_status` in `.harness/project-manifest.yaml` is `pending`, follow `.harness/blueprint/AI_FIRST_BOOTSTRAP.md` (Phase B — Passes 0–6):
  1. In Pass 1, read `.harness/blueprint/providers.snapshot.json`, `.harness/roles/roles-catalog.json`, `.harness/skills/skills-registry.v1.json`, and query `ai-memory` (when available).
  2. Explicitly report the state of **every** declared provider/step — if any is deferred or skipped (e.g., CodeGraph when no source code exists yet), explain why to the operator.
  3. Complete and validate `onboarding_status: completed` (`work_mode: ready`) **separately before** executing any backlog implementation story (never bundle onboarding with `US-01`).
- Follow `.harness/blueprint/25_VALIDACAO_AUTONOMA_DE_PROJETOS.md` for autonomous tool discovery, deterministic runners (`.harness/runner.mjs` reusing `.harness/runtime/target-runner.mjs` and `.harness/runtime/otlp-proto-exporter.mjs`), persistent run evidence, and independent review.

## Daily Delivery Protocol (Mandatory for Post-Onboarding Tasks)

Every code or configuration task after onboarding MUST follow these steps in order — **never edit application code directly (no vibe coding)**:

1. **Orient & Load Context**: Read `.harness/MEMORY.md`, `.harness/PROFILE.md`, `.harness/ARCHITECTURE.md`, and check `ai-memory` / `.harness/LOG.md`.
2. **Spec & Pillar Delegation**: Define explicit Spec / acceptance criteria (via `backlog-specialist` + `to-spec`/`grill-with-docs` when applicable) and verify architectural/engineering impact (via `architecture-specialist` / `engineering-specialist` when applicable) before making edits.
3. **End-of-Pillar Challenge (`challenger-specialist`, Read-Only)**: Before handing off the consolidated spec/assessment to implementation, run `challenger-specialist` (`read_only`, equipped with `grill-me`, `grill-with-docs`, `change-impact`, `agent-security-hardening`) to critique assumptions, outdated versions, security blind spots, and doc-vs-runtime gaps. If the host runtime does not allow nested delegation from a specialist, the specialist emits `challenge_pending` and the Master **mechanically routes** the package to `challenger-specialist` without judging its technical merit. Never silently accept outdated versions or legacy choices unless the operator explicitly preserved them from the outset (and still confirm).
4. **TDD (Red → Green)**: Write or update unit tests first (`tdd` skill), run them to observe the failing (Red) state, then implement the minimal change to pass (Green).
5. **Independent Review (Read-Only)**: Delegate code and diff review (`review-specialist` + `code-review` skill) to an independent read-only reviewer without write scope.
6. **Deterministic Validation Run**: Execute `node .harness/runner.mjs` to generate a complete `.harness/runs/<run-id>/` with artifacts and SHA-256 checksums.
7. **OTel Telemetry or Indexed Fallback**: Attempt OTel trace export to local Phoenix (`http://127.0.0.1:6006/v1/traces`); if unavailable or rejected, persist a local fallback trace under `.harness/runs/<run-id>/artifacts/` and index it in `evidence-index.json`.
8. **Memory & Log Persistence**: Update `.harness/MEMORY.md`, `.harness/LOG.md`, and `ai-memory` (with explicit `workspace` and `project` scope) with verified outcomes.

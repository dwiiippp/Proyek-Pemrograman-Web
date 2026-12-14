# Auto-Validation & UI Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Automate attendance validation, modernize UI to professional standards, and migrate/deploy to Supabase + Vercel/Railway.

**Architecture:** Hybrid. Go backend handles business logic and auto-validation cron; Supabase (PostgreSQL) for data; Vercel for static assets/frontend proxy.

**Tech Stack:** Go 1.22, PostgreSQL (Supabase), Vanilla HTML/CSS (Modernized), Railway (Backend hosting).

**Spec:** [Internal Design] 1-hour post-shift auto-validation, "Design System" based UI.

## Global Constraints
- No external JS frameworks (keep Vanilla HTML/CSS).
- MySQL to PostgreSQL compatibility (Supabase requirement).
- Max 1 hour delay for auto-validation.

## Review Focus
- **Timezone handling:** Ensure auto-validation uses server/local time correctly relative to shift end.
- **SQL Dialect:** Verify PostgreSQL syntax for `INTERVAL` and `TIMESTAMP` (replacing MySQL `NOW()`, `DATE_ADD`).
- **UI Responsiveness:** Test mobile and desktop layout after redesign.

---

### Task 1: Database Migration (MySQL to PostgreSQL)

**Files:**
- Create: `db/postgres_schema.sql`
- Modify: `internal/config/db.go`

- [ ] **Step 1: Translate `db/schema.sql` to PostgreSQL syntax.**
  Change `AUTO_INCREMENT` to `SERIAL`, `DATETIME` to `TIMESTAMP`, and `ENUM` creation.
- [ ] **Step 2: Update DB connection logic.**
  Ensure driver supports PostgreSQL (replace `github.com/go-sql-driver/mysql` with `github.com/lib/pq` or `pgx`).
- [ ] **Step 3: Verify schema application.**
  Run: `psql -f db/postgres_schema.sql` (against local/test postgres).
- [ ] **Step 4: Commit.**

### Task 2: Auto-Validation Service

**Files:**
- Create: `internal/service/auto_validate.go`
- Modify: `cmd/web/main.go`

**Interfaces:**
- Produces: `service.StartAutoValidation(ctx, db)`

- [ ] **Step 1: Write validation logic.**
  Logic: `UPDATE absensi SET status_validasi = 'disetujui' WHERE status_validasi = 'menunggu' AND (SELECT jam_keluar FROM shift JOIN jadwal_kerja ON ...) + INTERVAL '1 hour' < NOW()`.
- [ ] **Step 2: Setup Cron/Ticker in `main.go`.**
  Run every 15-30 minutes.
- [ ] **Step 3: Test with mock data.**
  Insert absensi that ended > 1 hour ago and verify status changes.
- [ ] **Step 4: Commit.**

### Task 3: UI Redesign - Core Styles

**Files:**
- Modify: `static/css/global.css`, `static/css/design-system.css`
- Modify: `templates/layout.html`

- [ ] **Step 1: Define Modern Color Palette & Typography.**
  Use CSS variables for professional "SaaS-like" look (Inter font, neutral grays, primary indigo/blue).
- [ ] **Step 2: Redesign Navigation/Sidebar.**
  Clean, high-contrast, professional icons (SVG).
- [ ] **Step 3: Commit.**

### Task 4: UI Redesign - Pages

**Files:**
- Modify: `templates/home.html`, `templates/absensi/*.html`

- [ ] **Step 1: Apply grid/flex layouts to dashboard.**
  Use cards for statistics and clean tables for records.
- [ ] **Step 2: Modernize Forms and Buttons.**
  Consistent padding, border-radius, and hover states.
- [ ] **Step 3: Commit.**

### Task 5: Deployment Configuration

**Files:**
- Create: `Dockerfile`
- Create: `vercel.json`

- [ ] **Step 1: Create Dockerfile for Go Backend.**
  Multi-stage build for Railway/Render.
- [ ] **Step 2: Setup `vercel.json`.**
  Configure proxy for `/api` or specific routes to the Go backend.
- [ ] **Step 3: Commit.**

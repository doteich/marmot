# AGENTS.md — Marmot SCADA / HMI Engineering Guide

> **Target Audience:** Autonomous coding agents, AI pair programmers, and core contributors.
> **Repository:** `canvas-line-viewer` (Marmot SCADA / HMI)
> **Status:** Active Development — Advancing from Engineering Prototype to Production v1.0.
> **Last Updated:** 2026-12-20
> **Primary Maintainer:** `meich` (collaborative preference: keep `meich` in the loop on architectural decisions and reasoning)

---

## 1. Project Mission & High-Level Architecture

Marmot is an industrial SCADA/HMI canvas line viewer and visual designer tailored for discrete manufacturing, assembly lines, and process engineering plants. It bridges shopfloor IoT telemetry (OPC UA, MQTT, PLC registers) with high-performance web visualization and interactive layout authoring.

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                                 MARMOT SYSTEM TOPOLOGY                                 │
├────────────────────────────────┬───────────────────────────────────────────────────────┤
│        PLANT FLOOR / EDGE      │                   MARMOT CLOUD                        │
│                                │                                                       │
│  [ PLCs / Machines ]           │   ┌───────────────────────────────────────────────┐   │
│         │ (OPC UA / Modbus)    │   │               PostgreSQL 16                   │   │
│         ▼                      │   │       (TimescaleDB Hypertables)               │   │
│  [ Mosquitto MQTT ]            │   │   - line_telemetry  - machine_layouts         │   │
│         │ (tcp://:1883)        │   │   - edge_datapoints - extensions / dashboards │   │
│         ▼                      │   └──────────────────────┬────────────────────────┘   │
│  [ marmot-edge Gateway ]       │                          │                            │
│    - Go microservice (:3001)   │   ┌──────────────────────┴────────────────────────┐   │
│    - MQTT subscriber           │   │             marmot-cloud REST API             │   │
│    - WS broadcaster (/ws) ─────┼───►   - Go Chi router (:3000)                     │   │
│    - Datapoint catalog sync    │   │   - MinIO Object Storage (SVGs & Bundles)     │   │
│                                │   └──────────────────────┬────────────────────────┘   │
│                                │                          │ (REST / SSE / WS)          │
│                                │                          ▼                            │
│                                │   ┌───────────────────────────────────────────────┐   │
│                                │   │             Frontend SPA (Vue 3)              │   │
│                                │   │   - /designer (Canvas Line Authoring)         │   │
│                                │   │   - /dashboards (Saved Dashboards Overview)   │   │
│                                │   │   - /viewer/:id (Kiosk Shopfloor Display)     │   │
│                                │   │   - /admin (Extensions, Sites, Diagnostics)   │   │
│                                │   └───────────────────────────────────────────────┘   │
└────────────────────────────────┴───────────────────────────────────────────────────────┘
```

### Key Architectural Pillars
1. **Designer & Viewer Canvas:** Infinite 2D artboard with pan, zoom, coordinate transformation, component layering (`zIndex`), multi-select, and shape manipulation powered by `vue3-moveable`.
2. **Hybrid Telemetry Engine (Hub & Spoke):**
   - **Real-time Tail:** Edge gateways (`marmot-edge`) ingest plant MQTT messages and broadcast low-latency WebSockets directly to active client browsers.
   - **Historical Analytics:** Central PostgreSQL with TimescaleDB hypertables downsamples metrics using dynamic `time_bucket('auto')` aggregation for instant trend rendering.
   - **Catalog Synchronization:** Edge gateways periodically push known data point definitions to the cloud via `POST /api/edge/datapoints`.
3. **Interactive Industrial SVG Binding:** Engineering CAD and draw.io vector schematics are uploaded to MinIO, sanitized via Go parser, and made interactive on canvas. Users can click any SVG node or compound group to attach dynamic `fill`/`stroke` color rules tied to live PLC telemetry.
4. **Resilient Extension SDK:** Third-party micro-frontend widgets (e.g. specialized tank gauges, custom robotic cell monitors) are uploaded as zip bundles containing ESM JavaScript and `manifest.json`. Bundles execute dynamically via browser ESM `import()` within host error boundaries (`WidgetErrorFallback.vue`).

---

## 2. Technology Stack & Runtime Matrix

| Subsystem | Technology | Version / Tooling | Key Libraries / Notes |
|---|---|---|---|
| **Frontend Framework** | Vue 3 | `^3.5.40` | Composition API (`<script setup lang="ts">`), `sit-onyx` design system (`^1.20.0`), `vue-router` (`^5.2.0`), `vue3-moveable` (`^0.28.0`) |
| **Frontend Tooling** | Vite | `^8.1.5` | `vue-tsc` (`^3.3.7`), `@sit-onyx/icons` (`^1.12.0`), `date-fns` (`^4.4.0`), `chart.js` (`^4.5.1`) |
| **Backend Cloud API** | Go | `1.27` / `1.22+` | `github.com/go-chi/chi/v5`, `github.com/danielgtaylor/huma/v2`, `github.com/jackc/pgx/v5`, `github.com/minio/minio-go/v7` |
| **Edge Gateway** | Go (`marmot-edge`) | `1.27` / `1.22+` | `github.com/eclipse/paho.mqtt.golang`, `github.com/gorilla/websocket` |
| **Time-Series Database** | TimescaleDB | PostgreSQL 16 | Hypertable `line_telemetry`, dynamic downsampling queries |
| **Object Storage** | MinIO / Silo S3 | Latest | Buckets: `dashboards`, `svgs`, `plugins` / `extensions` |
| **Industrial Messaging** | Mosquitto MQTT | Latest | TCP broker `:1883`, WebSocket bridge `:9002` |
| **Package Manager** | PNPM | Latest / Node 22+ | Monorepo / multi-directory workspace (`frontend`, `samples/tank-level`) |

---

## 3. Environment & Build / Test Commands

### 3.1 Infrastructure Setup (Docker Compose)
From the repository root:
```bash
# Start TimescaleDB, MinIO, MinIO Initializer, and Mosquitto MQTT
docker compose up -d

# Verify healthy status
docker compose ps
```
- **PostgreSQL / TimescaleDB:** `localhost:5432` (`postgres:postgres`, DB: `marmot`)
- **MinIO S3 API:** `localhost:9000` (`minioadmin:minioadmin`)
- **MinIO Web Console:** `http://localhost:9001`
- **MQTT Broker:** `localhost:1883` (WS bridge: `localhost:9002`)

### 3.2 Backend Cloud Service (`marmot-cloud`)
Directory: [`backend/`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend)
```bash
cd backend

# Run the cloud backend service (listens on http://127.0.0.1:3000)
go run .
# or run with explicit files:
go run main.go timeseries.go telemetry_history.go svg_handlers.go svg_sanitizer.go extensions.go dashboards.go

# Run Go automated unit tests
go test ./...

# Run env-gated PostgreSQL dashboard integration tests (requires Docker TimescaleDB running)
$env:MARMOT_TEST_DB='1'; go test -run TestIntegrationDashboard -v .

# Build standalone production executable
go build -ldflags="-w -s" -o marmot-cloud.exe .
```
API documentation is automatically exposed at `http://127.0.0.1:3000/docs` (via Huma OpenAPI).

### 3.3 Plant Edge Gateway (`marmot-edge`)
Directory: [`backend/cmd/marmot-edge`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/cmd/marmot-edge)
```bash
cd backend
go run cmd/marmot-edge/main.go

# Run edge WebSocket hub & catalog concurrency tests
go test -v -race ./internal/edge/...
```
- Listens on `http://127.0.0.1:3001`
- Exposes WebSocket telemetry tail at `ws://127.0.0.1:3001/ws` (with per-client `writePump`, 25s/60s Ping/Pong keepalive, slow-client eviction, and atomic Last-Known-Value replay on connect)
- Exposes diagnostics at `GET /health` (including `connected_clients`, `tracked_datapoints`, `cached_lkv`) and `GET /api/edge/catalog`
- Subscribes to MQTT topics (`#` or `line_telemetry/#`) and caches/broadcasts live telemetry messages. *(Note: MQTT → TimescaleDB persistence into `line_telemetry` is handled by an external service outside this repository.)*

### 3.4 Frontend Application
Directory: [`frontend/`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend)
```bash
# Install dependencies
pnpm --dir frontend install

# Start Vite development server (http://localhost:5173)
pnpm --dir frontend dev

# Run TypeScript type validation
pnpm --dir frontend type-check

# Build frontend production bundle
pnpm --dir frontend build

# Run linter and formatter
pnpm --dir frontend lint
pnpm --dir frontend format
```

### 3.5 Extension Samples & Widget Scaffolder
Reference widgets live in [`samples/`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples):
- [`samples/tank-level`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/tank-level) — SVG vessel gauge, `<clipPath>` liquid fill.
- [`samples/trend-counter`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/trend-counter) — numeric readout with ▲/▼/◆ trend from a sliding window of live samples.
- [`samples/alarm-bar`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/alarm-bar) — live-value state machine (alarm / ok / not connected) driven by the SDK bridge.
- [`samples/stats-card`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/stats-card) — historical min / average / max over the dashboard time range (TimescaleDB).

```bash
# Start local widget dev workbench (theme switcher + simulated telemetry)
pnpm --dir samples/tank-level dev

# Type-check and compile ESM bundle (dist/bundle.js)
pnpm --dir samples/tank-level build

# Build and package ready-to-upload zip archive (<id>-<version>.zip)
pnpm --dir samples/tank-level run package
```

Scaffold a new widget project from the extension SDK tooling
([`packages/create-marmot-widget`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/packages/create-marmot-widget)):
```bash
# Interactive scaffold (templates: minimal | counter | tank | stats)
pnpm create marmot-widget my-widget

# Non-interactive with an explicit template
node packages/create-marmot-widget/index.js my-widget --template counter --category indicator --yes

# Then inside the generated project:
pnpm install && pnpm dev     # develop
pnpm build && pnpm package   # produce my-widget-1.0.0.zip for Admin Panel upload
```
Full developer guide: [`docs/EXTENSION_SDK.md`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/docs/EXTENSION_SDK.md).

---

## 4. Key Architectural Patterns & Conventions

### 4.1 Global Extension SDK & Dynamic Module Loading
Third-party widgets must not bundle duplicate instances of core frameworks (Vue, Chart.js, Onyx icons) because multiple reactive instances break reactivity and inflate bundle size.

1. **Host SDK Bridge:** [`frontend/src/main.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/main.ts#L73-L84) exposes:
   ```ts
   window.__MARMOT_SDK__ = {
     vue: Vue,
     icons: OnyxIcons,
     chartjs: ChartJS,
     onyx: { OnyxIcon, OnyxBadge, OnyxButton },
     telemetry: telemetryHelpers, // getTelemetryNumber / getTelemetryString / getTelemetryBool (useTelemetryHelpers.ts)
     history: historyApi,         // fetch / getTimeRange / onTimeRangeChange
   }
   ```
   - `frontend/src/plugins/chart.ts` pre-registers `chartjs-plugin-annotation` and `chartjs-plugin-datalabels` on the shared `Chart` instance.
   - `manifest.json` supports an optional `icon` field (an `@sit-onyx/icons` name string such as `"iconPalletBoxes"`). The host resolves it at runtime via the shared icon set and falls back to `iconComputerSettings` with a warning if unknown. In the widget palette, custom extensions are visually differentiated using `--app-accent`.
2. **Import Map:** [`frontend/index.html`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/index.html#L15-L21) maps `"vue"` to `/vendor/vue.js`.
3. **Runtime from Bridge, Types from devDeps (Rollup Externals):** Widget bundlers must externalize **only** `vue` in `vite.config.ts`, and read `chartjs`, `onyx`, `icons`, `telemetry`, and `history` from `window.__MARMOT_SDK__` at runtime (do **not** externalize `chart.js` or `sit-onyx`, as they have no browser import map entry):
   ```ts
   rollupOptions: {
     external: ['vue'],
     output: {
       globals: {
         vue: 'window.__MARMOT_SDK__.vue',
       },
     },
   }
   ```
4. **CSS Injection Plugin:** External widgets bundle styles directly into `bundle.js` using a custom post-build Rollup hook (`cssInjectedByJsPlugin`) that dynamically appends `<style data-extension="...">` to `document.head`.
5. **Host Error Boundaries:** All dynamic imports run inside [`useExtensionManager.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useExtensionManager.ts#L54-L105). If an external widget throws a syntax error, fails module resolution, or panics during rendering, the registry automatically swaps in [`WidgetErrorFallback.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/components/widgets/WidgetErrorFallback.vue) and [`WidgetErrorConfig.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/components/widgets/WidgetErrorConfig.vue) without crashing the canvas.

### 4.2 Zero-CSS Policy for Extension Property Inspectors
- **Rule:** External widget config components (`*Config.vue`) must **NOT** package proprietary CSS design systems or styled component libraries.
- **Implementation:** They must utilize host standard CSS classes exposed globally in [`frontend/src/assets/main.css`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/assets/main.css#L203-L345):
  - Containers: `.marmot-config-stack`, `.section-card`, `.section-title`
  - Form Layout: `.form-row`, `.grid-2x2`, `.field-item`
  - Controls: `.inspector-input`, `.inspector-select`, `.color-row`, `.color-picker`, `.color-presets`, `.color-btn`, `.hex-input`
- For local preview in widget workbenches, include [`marmot-theme.css`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/tank-level/src/dev/marmot-theme.css) exclusively in dev mode.

### 4.3 Vue Reactivity & Dynamic Component Registration
- **Caution with Dynamic Components:** Storing raw Vue component objects directly inside deeply reactive objects triggers runtime warnings:
  `[Vue warn]: Vue received a Component that was made a reactive object.`
- **Convention:** Always wrap dynamic component definitions in `markRaw()` (e.g., `markRaw(WidgetErrorFallback)`) or use `shallowRef()`.

### 4.4 SVG Coordinate Transformations & Clipping Paths
- **The SVG Defs / Transform Trap:** When applying `<clipPath id="...">` to an SVG element, any `transform` attribute (such as `transform="rotate(90,40,55)"`) on the clipped element causes clip coordinates to evaluate within the element's local transformed coordinate matrix.
- **Convention:** 
  1. Store base SVG paths in absolute, unrotated coordinate space whenever possible.
  2. If clipping dynamic liquid levels, wrap the element in an untransformed `<g :clip-path="`url(#${clipId})`">` to guarantee clean vertical clipping relative to the root artboard.

### 4.5 Telemetry Subscription & Coalescing
- **Real-Time Data Flow:** [`useTelemetry.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useTelemetry.ts) maintains a reactive singleton map `telemetryState[dataPointId] = value`. Because Vue 3 tracks reactive property reads at the dependency-graph level, passing `telemetryValues` into widgets already subscribes each widget only to the specific `dataPoint` key it accesses — no explicit live subscription registry is required. Use the shared coercion helpers in `useTelemetryHelpers.ts` (`getTelemetryNumber`, `getTelemetryString`, `getTelemetryBool`) exposed via `window.__MARMOT_SDK__.telemetry`.
- **Historical Batch Coordinator:** [`useTelemetryCoordinator.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useTelemetryCoordinator.ts) debounces mounting widgets (50ms window), batches multiple `datapointId` subscriptions into a single HTTP request (`GET /api/telemetry/history?datapointId=dp1,dp2&from=1h&bucket=auto&agg=avg`, explicitly using `agg=avg` rather than the backend's implicit `max`), and exposes `onTimeRangeChange(cb) → unsubscribe`. It is shared by both Designer and [`ViewerView.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/views/ViewerView.vue) (where `configureAutoRefresh(10)` runs with `onUnmounted` cleanup, and historical widgets self-register on mount).

### 4.6 Industrial Theming & Styling Tokens
- Marmot provides two industrial canvas themes:
  - `industrial-dark`: dark slate / zinc backgrounds (`#18181b`), emerald/sky status highlights.
  - `cleanroom-light`: clean light laboratory background (`#f8fafc`).
- Visual component surfaces support:
  - `.widget-glass`: Frosted glassmorphism (`backdrop-filter: blur(12px)`, translucent fill, border line).
  - `.widget-solid`: Opaque industrial surfaces.
  - Custom user overrides via `props.backgroundColor`.

### 4.7 Dashboard Config Contract (Envelope vs. Props)

The `dashboards.config` JSONB column stores a **component array**. The backend
deliberately enforces only a fixed *envelope* and leaves widget configuration
free-form, so a new built-in widget, a new prop, or a third-party extension
never requires a backend change.

```jsonc
[
  {
    // Fixed envelope — validated by validateConfigArray() in backend/dashboards.go
    "id":     "gauge-1732890123456",   // non-empty; how the picker/registry targets it
    "type":   "gauge",                 // non-empty; registry key, may be an extension id
    "name":   "Extruder Temp",
    "x": 1050, "y": 180,
    "width":  260,                     // must be > 0
    "height": 260,                     // must be > 0
    "rotation": 0,
    "zIndex": 2,
    // Free-form — NEVER validated by the backend
    "props": { "min": 0, "max": 120, "unit": "°C", "dataPoint": "ns=2;s=…" }
  }
]
```

- **Validation is structural only.** Rejected: a non-array `config`, non-object
  or `null` elements, blank `id`/`type`, and non-positive `width`/`height`.
  These are the failure modes that would otherwise surface only as a broken
  canvas (untargetable element, unresolvable type, invisible zero-size widget).
- **`props` is intentionally opaque.** It is the extension contract, owned by
  each widget's `manifest.json#defaultProps` and its `*Config.vue` inspector.
  Do **not** add a Go struct mirroring `DashboardComponent.props` — that would
  tax every widget author with a backend release.
- **`type` is not restricted to a known list.** External extensions (`tank-level`,
  `stats-card`, …) are valid type values.
- The frontend `DashboardConfig`/`DashboardComponent` types in
  [`frontend/src/types/dashboard.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/types/dashboard.ts)
  are the source of truth for the shape.

#### Additional Persistence Rules
1. **Time range:** `time_range` (`VARCHAR(16) DEFAULT '1h'`, validated by `^\d{1,4}[smhdw]$`) is persisted per dashboard and auto-migrated via `ALTER TABLE dashboards ADD COLUMN IF NOT EXISTS`.
2. **`site_id` update semantics:** Absent (`NULL`) keeps the current site; `""` clears it via `CASE WHEN $4::text IS NULL THEN site_id ELSE NULLIF($4::text, '') END` (the `::text` cast is required to avoid Postgres `42P08`); any non-empty value reassigns (FK checked).
3. **Single source of truth (no dashboard `localStorage`):** All dashboard `localStorage` caching and legacy migration code has been intentionally removed to prevent drift and accidental overwrites. Only `useTheme.ts` (`marmot-theme`) still uses `localStorage`.

### 4.8 SVG Sanitization & HTTP/Proxy Stability
- **AI-Generated SVG Auto-IDs:** [`backend/svg_sanitizer.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/svg_sanitizer.go) automatically assigns deterministic IDs to SVG elements and `<g>` groups that lack `data-cell-id`, `id`, or `name`, so flat AI-generated SVGs (e.g. PNG → SVG conversions) work in the interactive picker alongside draw.io schematics (covered by `backend/svg_sanitizer_test.go`).
- **HTTP & Vite Dev Proxy Stability:**
  - [`backend/main.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/main.go) configures an explicit `http.Server` (`ReadHeaderTimeout: 10s`, `ReadTimeout: 60s`, `WriteTimeout: 60s`, `IdleTimeout: 15s`) so idle keep-alive sockets are retired predictably rather than left open indefinitely.
  - [`frontend/vite.config.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/vite.config.ts) sets `agent: false` on the `/api` proxy to disable keep-alive socket reuse and prevent intermittent `502` / `read ECONNRESET` errors caused by racing Go's `IdleTimeout`.
  - [`backend/extensions.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/extensions.go) serves `GET /api/extensions/{id}/bundle` with `Cache-Control: public, max-age=3600` (safe because clients version-bust via `?t=<updatedAt>`) and `io.Copy(w, io.LimitReader(obj, stat.Size))`.

---

## 5. Complete Production Rollout Roadmap (Incorporated from plan.md)

```
┌─────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                   PRODUCTION ROLLOUT MILESTONES                                 │
├────────────────────────────────┬────────────────────────────────┬──────────────────────────────┤
│  PHASE 1: STORAGE & MANAGEMENT │  PHASE 2: PRODUCTION VIEWER    │  PHASE 3: SECURITY & OIDC    │
│  - PostgreSQL Dashboard Table  │  - Responsive Auto-Scaling     │  - OpenID Connect (PKCE)     │
│  - Dashboard CRUD REST API     │  - Kiosk & Fullscreen Modes    │  - RBAC (Admin/Eng/Viewer)   │
│  - Dashboard Library / Modals  │  - Edge WebSocket Binding      │  - Backend JWT Validation    │
│  - Quick-Save & Versioning     │  - TV Wall Multi-Dash Rotation │  - Route Guards & Audit Log  │
├────────────────────────────────┴────────────────────────────────┴──────────────────────────────┤
│  PHASE 4: SDK, EXAMPLES & TOOLING                                PHASE 5: I18N & PRODUCTION OPS│
│  - Full Developer Guide (`docs/EXTENSION_SDK.md`)                - English & German Locales    │
│  - Reference Widget Example (`examples/tank-level-widget`)       - Multi-Stage Docker Build    │
│  - Optional CLI Scaffolder (`npm create marmot-widget`)          - Reverse Proxy & Automated TLS│
└─────────────────────────────────────────────────────────────────────────────────────────────────┘
```

### Phase 1: Dashboard Persistence & Database Storage — ✅ Delivered

#### Target Architecture
Move dashboard configurations from transient `localStorage` into PostgreSQL, supporting multi-dashboard management, version counter, persisted default time range, and instantaneous team sharing.

#### 1. Database Schema (`dashboards` table)
Auto-initialized by `InitDashboardsTable()` in [`backend/dashboards.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/dashboards.go) (must run after `InitEdgeDatapointsTable()` because `site_id` references `sites(id)`):
```sql
CREATE TABLE IF NOT EXISTS dashboards (
    id            VARCHAR(64) PRIMARY KEY,
    name          VARCHAR(255) NOT NULL,
    description   TEXT,
    site_id       VARCHAR(64) REFERENCES sites(id) ON DELETE SET NULL,
    theme         VARCHAR(64) DEFAULT 'industrial-dark',
    width         INTEGER NOT NULL DEFAULT 1920,
    height        INTEGER NOT NULL DEFAULT 1080,
    background    VARCHAR(64) DEFAULT '#18181b',
    time_range    VARCHAR(16) DEFAULT '1h',
    config        JSONB NOT NULL,
    thumbnail_url TEXT,
    version       INTEGER NOT NULL DEFAULT 1,
    created_by    VARCHAR(128) DEFAULT 'system',
    updated_by    VARCHAR(128) DEFAULT 'system',
    created_at    TIMESTAMPTZ DEFAULT NOW(),
    updated_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_dashboards_site_id ON dashboards(site_id);
CREATE INDEX IF NOT EXISTS idx_dashboards_updated_at ON dashboards(updated_at DESC);
```

#### 2. Backend REST Endpoints (Go Chi + PostgreSQL)
| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/api/dashboards` | List dashboards with metadata (ID, name, site, dimensions, timeRange, updated time) |
| `POST` | `/api/dashboards` | Create a new dashboard record and persist initial JSON config |
| `GET` | `/api/dashboards/{id}` | Retrieve complete dashboard document including all component nodes and bindings |
| `PUT` | `/api/dashboards/{id}` | Update existing dashboard, increment version counter, update timestamp |
| `DELETE` | `/api/dashboards/{id}` | Permanently delete a dashboard |
| `POST` | `/api/dashboards/{id}/duplicate` | Clone dashboard with a new ID (e.g. `Copy of Line 1`) |

#### 3. Frontend Lifecycle Management
- **Dedicated Overview Page (`/dashboards`):** [`frontend/src/views/DashboardsView.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/views/DashboardsView.vue) replaces the former `DashboardLibraryModal.vue`. Searchable table with columns: Name (+ version/description), Created, Updated, User (`createdBy`), and Actions: **Edit** (`/designer?dashboard=<id>`), **View** (`/viewer/:id`), **Delete** (two-step inline confirm).
- **Save Modal:** [`SaveDashboardModal.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/components/designer/SaveDashboardModal.vue) captures Name, Site selector, and Description (no user selector — backend owns `created_by`/`updated_by` for future JWT integration).
- **State & Shortcuts:** [`useDashboards.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useDashboards.ts) singleton HTTP composable; [`useDesigner.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useDesigner.ts) tracks `isDirty`, `savedDashboardId`, and syncs `timeRange` with `useTelemetryCoordinator`; [`DesignerHeader.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/components/designer/DesignerHeader.vue) binds `Ctrl+S` (quick-save / Save As), `Ctrl+O` (navigates to `/dashboards`), orange dirty dot, and `beforeunload` warning.
- **No `localStorage` Dashboard Persistence:** Removed intentionally; dashboards must be saved to PostgreSQL to be viewed.

---

### Phase 2: Production Viewer Experience (`ViewerView.vue`) — 🟡 In Progress

#### 1. Real Dynamic Route Resolution & Historical Polling — ✅ Done
- Route `/viewer/:id` fetches from `GET /api/dashboards/:id` via `useDashboards.ts`, with a `loadError` state ("Dashboard not found") and built-in `demo` / `current` sample fallback.
- Applies persisted `dashboard.timeRange` default, calls `coordinator.configureAutoRefresh(10)` (stopped in `onUnmounted`), and provides a session-only Time pill override (read-only; does not write back to the DB).
- Top bar includes an **All Dashboards** link back to `/dashboards`.
- ⬜ Automatic site WebSocket URL resolution (`GET /api/sites/:siteId` → `site.wsUrl`) is still pending.

#### 2. Responsive Auto-Scaling ("Fit to Screen") — ⬜ Pending
- Compute aspect ratio scaling factor via `ResizeObserver` + CSS `transform: scale()`:
  ```ts
  const scale = Math.min(
    viewportWidth / dashboard.width,
    viewportHeight / dashboard.height
  )
  ```
- Center artboard without horizontal/vertical scrollbars.
- Modes: `Fit to Screen` (default), `Original (100%)`, `Fill Screen`.

#### 3. Kiosk Mode & Floating Controls — ⬜ Pending
- Support `?kiosk=true` URL query to strip header, menus, and borders.
- Floating autohide control pill (fades out after 3s idle): fullscreen toggle (`F11`), data refresh, dashboard switcher, live connection health indicator.

#### 4. Multi-Dashboard Carousel Rotation (TV Wall) — ⬜ Pending
- URL format: `/viewer?rotate=dash-1,dash-2,dash-3&interval=30s`
- Cross-fade transition without reloading assets or dropping WebSocket connections.

---

### Phase 3: Authentication & Authorization (OIDC + RBAC) — ⬜ Planned

*(Note: A route guard skeleton already exists in [`frontend/src/router/index.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/router/index.ts) with `authEnforced = false` by default.)*

#### 1. Configuration & Standards
- OpenID Connect (OIDC) / OAuth2 Authorization Code Flow with PKCE.
- Compatible with Keycloak, Authentik, Azure AD / Microsoft Entra ID.

#### 2. Role-Based Access Control (RBAC)
| Permission / Action | Admin | Operator / Engineer | Viewer / Shopfloor |
|---|:---:|:---:|:---:|
| View Dashboards (`/viewer/:id`) | ✅ | ✅ | ✅ |
| Live Telemetry Subscription | ✅ | ✅ | ✅ |
| Design & Modify Dashboards | ✅ | ✅ | ❌ |
| Create / Delete Dashboards | ✅ | ✅ | ❌ |
| Manage Plant Sites & Gateways | ✅ | ❌ | ❌ |
| Upload / Delete Widget Extensions | ✅ | ❌ | ❌ |
| System Diagnostics Access | ✅ | ❌ | ❌ |

#### 3. Backend JWT Middleware (Go Chi)
- Validate `Authorization: Bearer <token>` against OIDC Provider JWKS endpoint (`/.well-known/jwks.json`).
- Verify expiration, audience, issuer; inject user claims (`sub`, `roles`) into context.

---

### Phase 4: Extension SDK Documentation & Tooling — ✅ Delivered

1. ✅ **`docs/EXTENSION_SDK.md`:** Complete third-party developer guide — manifest reference, host prop contracts (`telemetryValues`, `dataPoint`, `backgroundColor`), theme CSS variables (canvas theming is delivered via `data-canvas-theme` CSS variables, not a component prop), the host CSS class library, Vite configuration rationale, packaging/upload workflow, runtime error boundaries, limits, and troubleshooting.
2. ✅ **Second reference widget:** [`samples/trend-counter`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/trend-counter) — a numeric readout whose trend (▲/▼/◆) is computed from a sliding window of the last N live samples. Complements `samples/tank-level` (SVG `<clipPath>` geometry) by demonstrating internal derived state.
3. ✅ **Scaffolder CLI:** [`packages/create-marmot-widget`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/packages/create-marmot-widget) — `npm create marmot-widget <name>` with four templates (`minimal`, `counter`, `tank`, `stats`), pre-configured Vite lib-mode externals, CSS-in-JS injection, manifest generation, dev workbench, and a cross-platform packaging script.
4. ⬜ **Shared Types Package (`@marmot/widget-sdk`):** Optional; a standalone types package publishing the widget/config prop interfaces. Not yet implemented.

---

### Phase 5: Internationalization (i18n) & Production Ops

1. **i18n:** `vue-i18n` with English (`en`) and German (`de`) locales covering designer toolbars, property inspector, admin views, and widgets.
2. **Multi-Stage Dockerfile:** Minimal production runner embedding frontend assets inside Go binary serving container.
3. **Production Docker Compose (`docker-compose.prod.yml`):** Unified orchestration with reverse proxy (Nginx or Caddy) handling automated TLS.

---

## 6. Implementation Sequence & Priority

```mermaid
flowchart TD
    subgraph Phase 1: Persistence & Core UX
        A["1. PostgreSQL Dashboard Table & Go REST API"] --> B["2. Dashboard Library & Open/Save Modals"]
        B --> C["3. Production Viewer (/viewer/:id & Fit-to-Screen)"]
    end

    subgraph Phase 2: Developer Ecosystem
        C --> D["4. Extension SDK Documentation & Reference Example"]
        D --> E["5. Optional CLI Tool (npm create marmot-widget)"]
    end

    subgraph Phase 3: Security & Enterprise Readiness
        E --> F["6. OIDC Provider Integration (Keycloak/Azure)"]
        F --> G["7. Backend JWT Middleware & RBAC Enforcement"]
    end

    subgraph Phase 4: Operations & Polish
        G --> H["8. Internationalization (en / de)"]
        H --> I["9. Production Docker & Deployment Verification"]
    end

    style A fill:#0284c7,stroke:#38bdf8,stroke-width:2px,color:#fff
    style B fill:#0284c7,stroke:#38bdf8,stroke-width:2px,color:#fff
    style C fill:#0284c7,stroke:#38bdf8,stroke-width:2px,color:#fff
    style D fill:#10b981,stroke:#34d399,stroke-width:2px,color:#fff
    style E fill:#64748b,stroke:#94a3b8,stroke-width:2px,color:#fff
    style F fill:#f59e0b,stroke:#fbbf24,stroke-width:2px,color:#fff
    style G fill:#f59e0b,stroke:#fbbf24,stroke-width:2px,color:#fff
    style H fill:#8b5cf6,stroke:#a78bfa,stroke-width:2px,color:#fff
    style I fill:#06b6d4,stroke:#22d3ee,stroke-width:2px,color:#fff
```

---

## 7. Project Status, Session Summary, Open Bugs & Next Steps (Updated: 2026-12-20)

> **Synthesized Sources:** OpenCode session `ses_e43d15f11ffedPfv5KQ1gHxUGx` (`eager-panda`, `2026-11-08`–`2026-12-20`), [`.opencode/HANDOFF.md`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/.opencode/HANDOFF.md), git commits `5ea6821..e9b279f`, and the current uncommitted working tree.  
> **External System Boundary:** Ingestion from MQTT into the TimescaleDB `line_telemetry` hypertable is handled by an external service outside this repository. All Marmot changes must keep the existing `line_telemetry` schema intact.

### 7.1 Maturity Scorecard

| Area | Rating | Current Status |
|---|---|---|
| **Overall Architecture** | **B+** | Clean Edge-to-Cloud split (Go + TimescaleDB + MinIO + Vue 3). Phase 1 PostgreSQL dashboard persistence (`dashboards` table, REST API, overview page) is now in place with no competing `localStorage` cache. |
| **Machine Data (Live & History)** | **B-** | `marmot-edge` WebSocket stability/LKV replay (`P0.1`), coordinator `agg=avg` + `onTimeRangeChange`, and `ViewerView` historical polling (`configureAutoRefresh(10)`) + persisted `time_range` are done. `4h`/`8h` intervals, `BarChart` direct query, `onRefresh` SDK hook, and OPC UA `quality` remain open (`P0.2`). |
| **Ease of Use (Non-Tech Users)** | **B-** | Dedicated `/dashboards` overview table, `SaveDashboardModal`, `Ctrl+S`/`Ctrl+O`, dirty tracking, `/designer?dashboard=<id>`, and AI-generated SVG auto-IDs are implemented. Viewer fit-to-screen/kiosk scaling, widget font scaling, and Designer Undo/Redo/Snap/Duplicate remain open. |
| **Extensibility (Custom Widgets)** | **B+** | Complete Phase 4 SDK (`create-marmot-widget` 4 templates, 4 reference samples, `docs/EXTENSION_SDK.md`), manifest `icon` + `--app-accent` palette styling, and `__MARMOT_SDK__` (`vue`, `icons`, `onyx`, `chartjs`, `telemetry`, `history`). Minor host/template hardening remains (`P1`). |
| **Code Quality & Security** | **C+** | Go unit/integration tests and HTTP/proxy stability fixes (`IdleTimeout: 15s`, `agent: false`, `max-age=3600`) are in place, but backend exits `0` without `.env`, endpoints lack auth/RBAC, SVG sanitizer has XSS gaps, and frontend has no automated test suite (`P0.0`, `P2`). |

### 7.2 Completed Work Summary (Nov–Dec 2026)

1. **Phase 4 — Extension SDK Ecosystem & Samples**
   - Built [`packages/create-marmot-widget`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/packages/create-marmot-widget) (zero-dep Node CLI, 4 templates: `minimal`, `counter`, `tank`, `stats`), [`docs/EXTENSION_SDK.md`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/docs/EXTENSION_SDK.md), and reference samples [`samples/trend-counter`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/trend-counter), [`samples/alarm-bar`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/alarm-bar), and [`samples/stats-card`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/samples/stats-card).
   - Added manifest `icon` support (`@sit-onyx/icons` name resolution with `iconComputerSettings` fallback) and `--app-accent` palette highlighting for custom extensions.
   - Added `useTelemetryHelpers.ts` (`getTelemetryNumber`, `getTelemetryString`, `getTelemetryBool`), published `telemetry`, `onyx` (`OnyxIcon`, `OnyxBadge`, `OnyxButton`), and `history` on `window.__MARMOT_SDK__`, and pre-registered `chartjs-plugin-annotation` + `chartjs-plugin-datalabels` in `frontend/src/plugins/chart.ts`.
   - Fixed `useTelemetryCoordinator.ts` batch fetches to send `agg=avg` (instead of implicit `max`) and added `onTimeRangeChange(cb)`.
2. **`marmot-edge` WebSocket Stability & LKV Cache (`P0.1`)**
   - `backend/internal/edge/hub.go`, `mqtt.go`, `catalog.go`, `hub_test.go`, `cmd/marmot-edge/main.go`: per-client `writePump`/`readPump`, `25s` Ping / `60s` Pong heartbeat, slow-client eviction, atomic LKV replay on connect (capped at `50,000` keys), metadata updates on `CatalogTracker.Track`, and `cached_lkv` in `GET /health`.
3. **HTTP Server & Vite Dev Proxy Stability**
   - Added explicit `http.Server` timeouts (`IdleTimeout: 15s`, `ReadHeaderTimeout: 10s`, `Read/WriteTimeout: 60s`) in [`backend/main.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/main.go).
   - Set `agent: false` on Vite's `/api` proxy in [`frontend/vite.config.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/vite.config.ts) to stop keep-alive `502` / `read ECONNRESET` races.
   - Updated `GetExtensionBundleHandler` in [`backend/extensions.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/extensions.go) to send `Cache-Control: public, max-age=3600` and bound reads with `io.LimitReader(obj, stat.Size)`.
4. **AI-Generated SVG Auto-ID Sanitization**
   - Updated [`backend/svg_sanitizer.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/svg_sanitizer.go) (with `backend/svg_sanitizer_test.go`) to auto-assign IDs to elements/groups lacking `data-cell-id`/`id`/`name`, enabling shape picking in AI-generated SVGs.
5. **Phase 1 — Dashboard Persistence & Overview Page**
   - Implemented [`backend/dashboards.go`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/backend/dashboards.go), `dashboards_test.go`, and `dashboards_integration_test.go` (env-gated by `MARMOT_TEST_DB=1`): `InitDashboardsTable()`, 6 CRUD/duplicate endpoints, structural `validateConfigArray()`, `site_id` `CASE WHEN $4::text IS NULL THEN site_id ELSE NULLIF($4::text, '') END` round-trip fix, and persisted `time_range` column with `ALTER TABLE ... ADD COLUMN IF NOT EXISTS`.
   - Built [`useDashboards.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useDashboards.ts), `SaveDashboardModal.vue`, [`DashboardsView.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/views/DashboardsView.vue) (`/dashboards`), dirty/timeRange tracking in [`useDesigner.ts`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/composables/useDesigner.ts), `/designer?dashboard=<id>` loading in `DesignerView.vue`, and removed `DashboardLibraryModal.vue` plus all dashboard `localStorage` code.
6. **Phase 2 (Partial) — Viewer API & Historical Polling**
   - Updated [`ViewerView.vue`](file:///C:/Users/meich/Desktop/Development/WebDev/canvas-line-viewer/frontend/src/views/ViewerView.vue) to fetch real dashboards from `GET /api/dashboards/:id` (with `loadError` + `demo` fallback), apply persisted `timeRange`, run `coordinator.configureAutoRefresh(10)` (stopped on unmount), provide a session-only Time pill override, and link to `/dashboards`.

### 7.3 Current Working Tree & Immediate Verification Needed

- **Git state:** Branch `main`, HEAD at `e9b279f`. The latest session changes (14 modified/deleted tracked files including `backend/dashboards.go`, `backend/extensions.go`, `frontend/vite.config.ts`, `ViewerView.vue`, `DesignerView.vue`, `DesignerHeader.vue`, deleted `DashboardLibraryModal.vue`, plus new `frontend/src/views/DashboardsView.vue` and sample READMEs) are currently **uncommitted**.
- **Three immediate checks before further feature work:**
  1. **Run DB-backed dashboard integration tests:** Start Docker Desktop and execute:
     ```powershell
     cd backend
     $env:MARMOT_TEST_DB='1'; go test -run TestIntegrationDashboard -v .
     ```
     `TestIntegrationDashboardTimeRangeRoundTrip` and the `ALTER TABLE` migration have not yet been verified against live Postgres (Docker was stopped on 2026-12-13).
  2. **Restart Go backend & Vite dev server** and confirm `/api/extensions/*/bundle` `ECONNRESET` bursts are gone. If resets persist, check for process crashes or `main.go:31` (`os.Exit(0)` when `.env` is missing).
  3. **Ignore `.opencode/` in `.gitignore`** (or keep it untracked) so `.opencode/opencode.db` is never accidentally committed.

### 7.4 Open Bugs & Prioritized Next Steps

#### Next Up — Complete Phase 2 Viewer (Milestone B Remainder)
- Responsive Fit-to-Screen / Original (100%) / Fill scaling in `ViewerView.vue` (`ResizeObserver` + `transform: scale()`).
- `?kiosk=true` mode with autohide floating control pill (fullscreen, refresh, switcher, connection health).
- Automatic site WebSocket URL resolution (`GET /api/sites/:siteId` → `site.wsUrl`).
- TV Wall multi-dashboard rotation (`/viewer?rotate=...&interval=30s`).

#### User-Flagged Product Priorities
- **Responsive widget scaling:** Font sizes and internal widget layouts currently do not scale when a widget is resized on the canvas.
- **Additional IoT chart types:** Scatter plot, stepped line chart, and multi-series line chart.
- **SVG `<line>` binding & hover support:** Extend `applyBindings` and hover styles in `SvgMachineWidget.vue` (currently lines only respond to `stroke`), and apply `CSS.escape(elId)` at `SvgMachineWidget.vue:73,131,169`.

#### P0 — Core Reliability & Usability Blockers
1. **P0.0 — Config, Startup & Multi-Site Hygiene**
   - `backend/main.go:27-32, 159` & `backend/cmd/marmot-edge/main.go:111`: Remove `os.Exit(0)` when `.env` is missing (blocks Docker/CI and `go test`), and make bind address/port configurable (`0.0.0.0`).
   - Align default `SITE_ID` (`factory-edge-01` vs `plant-edge-01` in `cmd/marmot-edge/main.go:52`), default `wsUrl` (`ws://localhost:3001/ws` instead of Mosquitto's `:9002` in `backend/timeseries.go:160` & `AdminView.vue:39`), and MinIO bucket initialization (`extensions` vs `plugins` in `docker-compose.yml:51`).
   - Key `edge_datapoints` by `(site_id, datapoint_id)` (`backend/timeseries.go:44-52, 249-260`) so multiple sites with matching PLC node IDs do not collide.
2. **P0.2 — Historical Query Correctness, Live Tail & Quality**
   - `backend/telemetry_history.go`: Support `4h` and `8h` intervals in `bucketToInterval()` (used by `BarChartConfig.vue`); fix `raw` `LIMIT 3000` to keep the *newest* 3,000 samples (`ORDER BY time DESC LIMIT 3000` wrapped in `ASC`); batch queries with `WHERE datapoint_id = ANY($1)`; return HTTP `500` on query errors; always emit `count`/`min`/`max` for bucketed rows.
   - `frontend/src/components/widgets/BarChartWidget.vue`: Query its own `bucket`/`agg` directly via `fetchTelemetryHistory` instead of summing/averaging `useTelemetryCoordinator`'s pre-bucketed `1h`/`10s` averages.
   - `frontend/src/composables/useTelemetryCoordinator.ts`: Add `onRefresh` hook (and expose `window.__MARMOT_SDK__.history.subscribeRefresh`) so custom historical widgets (`stats-card`) refresh alongside built-ins.
   - `frontend/src/components/widgets/TrendChartWidget.vue`: Accumulate a bounded live tail between historical polls instead of overwriting a single point.
   - `frontend/src/composables/useTelemetry.ts`: Retain OPC UA `quality` and `timestamp` alongside `telemetryState` (e.g., `telemetryMeta`) so widgets can flag `Bad`/`Uncertain` or stale tags.
3. **P0.5 — Non-Tech Designer UX Essentials**
   - Surface a top-level **Live Data ON/OFF** header toggle (default ON), extract a shared searchable `<DataPointSelect>` with automatic `unit`/`title` fill, add Undo/Redo, Duplicate (`Ctrl+D`), Delete key, `Moveable` grid/element snapping, viewport-centered drops, and editable component names.

#### P1 — Extensibility & SDK Hardening
- **Host Integration:** Move `<script type="importmap">` to the top of `<head>` (`frontend/index.html:15-21`); add a per-widget `<WidgetErrorBoundary>` wrapper in `DesignerCanvas.vue` and `ViewerView.vue`; fix `WidgetErrorFallback` VNode registration (`useExtensionManager.ts:131-135`) and `WidgetErrorConfig.vue:3` (`component` vs `element` prop); clean up `<style data-extension="<id>">` on re-upload/disable/delete and update `target.updatedAt` in `toggleExtension`; add `border-radius: 8px` to `.widget-card` and fix light-mode `.color-btn.active` in `frontend/src/assets/main.css`.
- **SDK Templates & Samples:** Align `backgroundColor` (`'glass' | 'solid' | <hex>`) across built-ins and SDK templates; ship complete `marmot-sdk.d.ts` and `marmot-sdk-shim.ts` (using `reactive({})` in-place mutation to match host) in `packages/create-marmot-widget/templates/base/`; replace PowerShell/`zip` shell-outs in `scripts/package.mjs` with pure Node `node:zlib`; fix `create-marmot-widget` reserved-ID check, digit-leading CSS selectors, and single-quote escaping in `App.vue`; clean up `samples/alarm-bar` (leftover `counter-widget`/`counter-label` classes, `manifest.json` `defaultProps`, missing `:data-points` in workbench) and `samples/tank-level` (workbench telemetry, manual value control); resolve dual lockfiles in `samples/alarm-bar/`.

#### P2 — Security, Diagnostics, Auth & Production Ops
- **SVG Security:** Strip `<foreignObject>`, `javascript:` URLs in `href`/`xlink:href`, and SMIL `<set>`/`<animate>` in `backend/svg_sanitizer.go`; sanitize or avoid raw `v-html` preview before upload in `SvgUploadModal.vue:141`.
- **Upload & API Hardening:** Wrap zip entry reads in `io.LimitReader(rc, MaxUncompressedBytes+1)` (`backend/extensions.go:285,313`) to prevent header-spoofed zip bombs; fix always-healthy MinIO check and hardcoded `Online` site badges in `AdminView.vue:165-171, 496`; consolidate remaining Chi handlers into Huma OpenAPI for complete `/docs`; gate mutating/upload endpoints behind OIDC JWT/RBAC middleware (Phase 3); clean up `.gitignore` (`*.md*` ignores new markdown files) and committed `samples/tank-level/tank-level-1.0.0.zip`.
- **Phase 5 Ops:** Add `vue-i18n` (`en` / `de`), multi-stage Dockerfile, and production Docker Compose with reverse proxy / automated TLS.

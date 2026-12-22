# Stats Card

Min / average / max of a data point over the dashboard time range

A [Marmot SCADA/HMI](https://github.com/) extension widget. `id: stats-card` · `category: indicator` · `v1.0.0`.

## Getting started

```sh
pnpm install
pnpm dev          # local workbench with a mock history API
```

`pnpm dev` opens a workbench that renders your widget on a canvas artboard
(with Industrial Dark / Cleanroom Light themes) next to a simulated property
inspector, so you can develop the widget and its config in isolation.

## Project layout

```
stats-card/
├─ manifest.json            # extension metadata (name, category, palette icon)
├─ vite.config.ts           # lib-mode build + CSS-in-JS injection + vue external
├─ scripts/package.mjs      # builds the uploadable .zip archive
└─ src/
   ├─ index.ts              # exports { widgetComponent, configComponent }
   ├─ StatsCard.vue # the on-canvas widget
   ├─ StatsCardConfig.vue # the property inspector panel
   ├─ App.vue # dev-only workbench (not bundled)
   ├─ main.ts # dev-only entry (not bundled)
   ├─ marmot-sdk.d.ts # typed surface of window.__MARMOT_SDK__
   └─ dev/
      ├─ marmot-theme.css # dev-only host theme simulation (not bundled)
      └─ marmot-sdk-shim.ts # dev-only mock history API (not bundled)
```

Only `src/index.ts` and everything it imports are compiled into `bundle.js`.
The workbench files (`App.vue`, `main.ts`, `dev/`) never ship to production.

## How it works

This widget reads **historical** data rather than live values, through the host
bridge:

```ts
const history = window.__MARMOT_SDK__?.history

const series = await history.fetch(dataPoint, {
  from: history.getTimeRange(), // the dashboard's "Time" pill
  bucket: 'auto',
  agg: 'avg',
})
```

Two backend behaviours matter here, and both are easy to get wrong:

- The default bucket aggregation is **`max`**, not `avg` — a mean requires
  `agg: 'avg'`.
- `min` / `max` / `count` are always the **true extremes of the raw samples** in
  each bucket, whatever `agg` does to `value`. One request therefore yields an
  exact min, an exact max *and* a correctly weighted average.

The widget also subscribes to `subscribeTimeRange()` so it follows the
dashboard's time selector, and uses a request token to discard stale responses
when the data point or window changes mid-flight.

Full explanation:
[`docs/EXTENSION_SDK.md` § 6.3 Historical telemetry](../../docs/EXTENSION_SDK.md#63-historical-telemetry).

## Building & packaging

```sh
pnpm build        # type-check + emit dist/bundle.js
pnpm package      # build, then zip dist/bundle.js + manifest.json
```

Upload the resulting `stats-card-1.0.0.zip` through the Marmot
**Admin Panel → Extensions → Upload**. Once enabled it appears in the designer
widget palette, with its name tinted in the accent colour and its card showing
the `icon` declared in `manifest.json`.

## Contracts

### Widget component (`src/StatsCard.vue`)

Receives its props from the component's saved `props` object plus the host
injected `telemetryValues` map:

| Prop | Source | Notes |
| --- | --- | --- |
| `telemetryValues` | host | `{ [dataPointId]: latestValue }`, injected automatically |
| `backgroundColor` | host / config | empty string falls back to the `.widget-glass` frosted surface |
| _your custom props_ | config | declared in `manifest.json#defaultProps` |

Read the live value for a bound `dataPoint` like this:

```ts
const value = props.dataPoint ? props.telemetryValues?.[props.dataPoint] : undefined
```

Canvas theming is delivered through CSS variables on the artboard
(`--canvas-theme-text`, `--canvas-theme-border`, …) plus the shared widget
surfaces `.widget-glass` and `.widget-solid`.

### Config component (`src/StatsCardConfig.vue`)

Receives `component`, `dataPoints`, and `groupedDataPoints`, and emits
`update` with a partial props object:

```ts
emit('update', { fillColor: '#10b981' })
```

> **Zero-CSS rule:** the inspector must not ship its own design system.
> Use the host global classes (`.section-card`, `.form-row`, `.inspector-input`,
> `.inspector-select`, `.color-row`, `.color-picker`, `.color-presets`,
> `.color-btn`, `.hex-input`, `.grid-2x2`, `.field-item`) so every widget
> inspector looks identical.

## Learn more

See `docs/EXTENSION_SDK.md` in the Marmot repository for the full developer
guide, manifest reference and troubleshooting.

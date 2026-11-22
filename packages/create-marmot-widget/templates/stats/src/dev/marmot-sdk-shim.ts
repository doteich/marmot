/**
 * DEV-ONLY Marmot SDK bridge.
 *
 * The Marmot host injects `window.__MARMOT_SDK__`, including the historical
 * telemetry API (`/api/telemetry/history`). A standalone `pnpm dev` workbench
 * has no host and no backend, so this module installs a **mock** history API
 * that returns a synthetic series — letting you build and style the widget
 * without running Postgres or the Go service.
 *
 * Imported by `src/main.ts` only. The production bundle entry is `src/index.ts`,
 * so none of this ships to the canvas.
 *
 * It also exposes `window.__MARMOT_DEV__.setTimeRange()` so the workbench can
 * simulate the dashboard's time-range selector.
 */
import type { HistoryPoint, MarmotHistoryApi, MarmotSdk } from '../marmot-sdk'

type TimeRangeListener = (range: string) => void

const RANGE_MINUTES: Record<string, number> = {
  '15m': 15,
  '1h': 60,
  '8h': 8 * 60,
  '24h': 24 * 60,
  '7d': 7 * 24 * 60,
}

function rangeToMinutes(range: string): number {
  const match = /^(\d+)([smhdw])$/.exec(range.trim().toLowerCase())
  if (!match) return RANGE_MINUTES['1h'] ?? 60
  const amount = Number(match[1])
  const unit = match[2] ?? 'm'
  const perUnit: Record<string, number> = { s: 1 / 60, m: 1, h: 60, d: 1440, w: 10080 }
  return Math.max(1, amount * (perUnit[unit] ?? 1))
}

/**
 * Synthesise a bucketed series. Each bucket carries a `value` (the average, as
 * `agg: 'avg'` would return), plus true `min`/`max`/`count` — mirroring the
 * shape the real backend produces.
 */
function mockPoints(range: string, bucketCount = 40): HistoryPoint[] {
  const spanMs = rangeToMinutes(range) * 60_000
  const now = Date.now()
  const step = spanMs / bucketCount
  const points: HistoryPoint[] = []
  let drift = 0

  for (let i = 0; i < bucketCount; i++) {
    drift += (Math.random() - 0.5) * 1.6
    const centre = 86 + Math.sin(i / 4) * 3 + drift
    const min = Number((centre - 0.6 - Math.random() * 0.9).toFixed(2))
    const max = Number((centre + 0.6 + Math.random() * 0.9).toFixed(2))
    points.push({
      time: new Date(now - spanMs + step * i).toISOString(),
      value: Number(((min + max) / 2).toFixed(2)),
      min,
      max,
      count: 4,
    })
  }

  return points
}

/* -------------------------------------------------------------------------- */
/* Mock dashboard time-range state                                            */
/* -------------------------------------------------------------------------- */

let mockTimeRange = '1h'
const rangeListeners = new Set<TimeRangeListener>()

function setMockTimeRange(range: string) {
  if (range === mockTimeRange) return
  mockTimeRange = range
  for (const listener of rangeListeners) listener(range)
}

const historyApi: MarmotHistoryApi = {
  async fetch(dataPointId, options = {}) {
    if (!dataPointId) return null
    const from = options.from || mockTimeRange

    // Simulate network latency so loading states are visible in the workbench.
    await new Promise((resolve) => setTimeout(resolve, 150))

    return {
      dataPointId,
      dataPointName: dataPointId.split(';').pop() ?? dataPointId,
      machineId: 'Demo_Machine',
      unit: '°C',
      points: mockPoints(from),
    }
  },
  getTimeRange: () => mockTimeRange,
  subscribeTimeRange(callback) {
    rangeListeners.add(callback)
    return () => {
      rangeListeners.delete(callback)
    }
  },
}

if (typeof window !== 'undefined' && !window.__MARMOT_SDK__) {
  const sdk: MarmotSdk = { history: historyApi }
  window.__MARMOT_SDK__ = sdk
  console.info('[Marmot dev] Installed dev-only window.__MARMOT_SDK__ bridge (mock history).')
}

declare global {
  interface Window {
    __MARMOT_DEV__?: { setTimeRange(range: string): void }
  }
}

// Dev-only hook so the workbench can drive the mock dashboard range selector.
if (typeof window !== 'undefined') {
  window.__MARMOT_DEV__ = { setTimeRange: setMockTimeRange }
}

/**
 * Ambient types for the Marmot host SDK bridge (`window.__MARMOT_SDK__`).
 *
 * The host installs this object at runtime — see `frontend/src/main.ts` in the
 * Marmot repository and `docs/EXTENSION_SDK.md`. Everything is optional: the
 * bridge only exists when the widget runs inside Marmot. A standalone dev
 * workbench installs its own (see `src/dev/marmot-sdk-shim.ts`).
 *
 * This sample only leans on the `history` API, but the full surface is declared
 * here so the file can be copied as a starting point for other widgets.
 */

/* -------------------------------------------------------------------------- */
/* Historical telemetry                                                       */
/* -------------------------------------------------------------------------- */

/** One time bucket (or raw sample) of a historical series. */
export interface HistoryPoint {
  /** ISO-8601 bucket start (or sample time in `raw` mode). */
  time: string
  /**
   * The aggregated value of the bucket. Which aggregation this is depends on
   * the `agg` query option.
   */
  value: number
  /**
   * True minimum of the raw samples inside the bucket.
   * Populated in bucketed mode when the bucket contains more than one sample.
   */
  min?: number
  /** True maximum of the raw samples inside the bucket. */
  max?: number
  /** Number of raw samples aggregated into the bucket. */
  count?: number
}

/** A series of historical points for one data point. */
export interface HistorySeries {
  dataPointId: string
  dataPointName?: string
  machineId?: string
  unit?: string
  points: HistoryPoint[]
}

export interface HistoryQueryOptions {
  /** Window start: `'15m' | '1h' | '8h' | '24h' | '7d'` or an ISO timestamp. */
  from?: string
  /** Window end: `'now'` or an ISO timestamp. */
  to?: string
  /** Bucket width: `'auto' | 'raw' | '10s' | '1m' | '5m' | '15m' | '1h'`. */
  bucket?: string
  /**
   * Aggregation applied to `value`. Note `min`/`max`/`count` are always the
   * true extremes of the raw samples, independent of this setting.
   */
  agg?: 'avg' | 'min' | 'max' | 'sum' | 'count' | 'first' | 'last' | 'delta'
}

/** Historical telemetry access provided by the Marmot host. */
export interface MarmotHistoryApi {
  /** Fetch one series. Resolves to `null` when there is no data point. */
  fetch(dataPointId: string, options?: HistoryQueryOptions): Promise<HistorySeries | null>
  /** The dashboard's currently selected time range, e.g. `'1h'`. */
  getTimeRange(): string
  /** Subscribe to dashboard time-range changes. Returns an unsubscribe function. */
  subscribeTimeRange(callback: (range: string) => void): () => void
}

/* -------------------------------------------------------------------------- */
/* The rest of the bridge surface                                             */
/* -------------------------------------------------------------------------- */

/** Typed telemetry coercion helpers for live values. */
export interface MarmotTelemetryHelpers {
  getNumber(
    telemetryValues: Record<string, unknown> | undefined,
    dataPoint: string | undefined,
    fallback?: number,
  ): number
  getString(
    telemetryValues: Record<string, unknown> | undefined,
    dataPoint: string | undefined,
    fallback?: string,
  ): string
  getBool(
    telemetryValues: Record<string, unknown> | undefined,
    dataPoint: string | undefined,
    fallback?: boolean,
  ): boolean
}

export interface MarmotSdk {
  /** The host's Vue runtime (shared instance — never bundle your own). */
  vue?: unknown
  /** The host's Onyx icon set (SVG strings, keyed by export name). */
  icons?: Record<string, unknown>
  /** The host's Chart.js instance. */
  chartjs?: unknown
  /** Shared Onyx components (`OnyxIcon`, `OnyxBadge`, `OnyxButton`). */
  onyx?: Record<string, unknown>
  /** Live value coercion helpers. */
  telemetry?: MarmotTelemetryHelpers
  /** Historical telemetry (batched, TimescaleDB-backed). */
  history?: MarmotHistoryApi
}

declare global {
  interface Window {
    __MARMOT_SDK__?: MarmotSdk
  }
}

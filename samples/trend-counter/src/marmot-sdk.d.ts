/**
 * Ambient types for the Marmot host SDK bridge (`window.__MARMOT_SDK__`).
 *
 * The host installs this object at runtime — see `frontend/src/main.ts` in the
 * Marmot repository and `docs/EXTENSION_SDK.md`. Everything is optional: the
 * bridge only exists when the widget runs inside Marmot. A standalone dev
 * workbench installs its own (see `src/dev/marmot-sdk-shim.ts`).
 */

export interface HistoryPoint {
  time: string
  value: number
  min?: number
  max?: number
  count?: number
}

export interface HistorySeries {
  dataPointId: string
  dataPointName?: string
  machineId?: string
  unit?: string
  points: HistoryPoint[]
}

export interface HistoryQueryOptions {
  from?: string
  to?: string
  bucket?: string
  agg?: 'avg' | 'min' | 'max' | 'sum' | 'count' | 'first' | 'last' | 'delta'
  limit?: number
}

export interface MarmotHistoryApi {
  fetch(dataPointId: string, options?: HistoryQueryOptions): Promise<HistorySeries | null>
  getTimeRange(): string
  subscribeTimeRange(callback: (range: string) => void): () => void
  subscribeRefresh?(callback: () => void): () => void
}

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
  vue?: unknown
  icons?: Record<string, unknown>
  chartjs?: unknown
  onyx?: Record<string, unknown>
  telemetry?: MarmotTelemetryHelpers
  history?: MarmotHistoryApi
}

declare global {
  interface Window {
    __MARMOT_SDK__?: MarmotSdk
  }
}

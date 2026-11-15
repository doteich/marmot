/**
 * Ambient types for the Marmot host SDK bridge (`window.__MARMOT_SDK__`).
 *
 * The host installs this object at runtime (see `frontend/src/main.ts` in the
 * Marmot repository and `docs/EXTENSION_SDK.md`). These declarations let a
 * widget consume the bridge with full type safety.
 *
 * Everything is optional: the bridge only exists when the widget runs inside
 * Marmot. A standalone dev workbench has to install its own (see
 * `src/dev/marmot-sdk-shim.ts`).
 */

/** Typed telemetry coercion helpers provided by the host. */
export interface MarmotTelemetryHelpers {
  /** Read a float/int data point as a finite number. */
  getNumber(
    telemetryValues: Record<string, unknown> | undefined,
    dataPoint: string | undefined,
    fallback?: number,
  ): number
  /** Read a string data point. */
  getString(
    telemetryValues: Record<string, unknown> | undefined,
    dataPoint: string | undefined,
    fallback?: string,
  ): string
  /** Read a boolean data point (accepts booleans, 0/1 and "true"/"false"). */
  getBool(
    telemetryValues: Record<string, unknown> | undefined,
    dataPoint: string | undefined,
    fallback?: boolean,
  ): boolean
}

export interface MarmotOnyxComponents {
  OnyxIcon?: Component
  OnyxBadge?: Component
  OnyxButton?: Component
}

/** The full SDK bridge surface exposed by the Marmot host. */
export interface MarmotSdk {
  /** The host's Vue runtime (shared instance — never bundle your own). */
  vue?: unknown
  /** The host's Onyx icon set. */
  icons?: Record<string, unknown>
  /** The host's Chart.js instance. */
  chartjs?: unknown
  onyx?: MarmotOnyxComponents
  /** Telemetry value coercion helpers. */
  telemetry?: MarmotTelemetryHelpers
}

declare global {
  interface Window {
    __MARMOT_SDK__?: MarmotSdk
  }
}

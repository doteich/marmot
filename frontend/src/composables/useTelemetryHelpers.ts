/**
 * Telemetry value coercion helpers.
 *
 * Despite living in `composables/`, this module is a set of **pure functions**
 * with no reactive state. It is the single source of truth for turning the raw
 * `telemetryValues` map (arbitrary JSON delivered over MQTT/OPC UA) into typed
 * JavaScript values.
 *
 * Widgets read a live value with a single call inside a `computed`:
 *
 * ```ts
 * const value = computed(() =>
 *   getTelemetryNumber(props.telemetryValues, props.dataPoint, props.value ?? 0),
 * )
 * ```
 *
 * Note the single-key access (`telemetryValues[dataPoint]`) — that is exactly
 * what makes this efficient. Vue's Proxy-based reactivity records the one
 * property that was read, so a widget only recomputes when *its* data point
 * changes, never when any other data point does.
 *
 * These helpers are also published on the host SDK bridge so external widgets
 * do not have to re-implement them:
 *
 * ```ts
 * const { getNumber } = window.__MARMOT_SDK__.telemetry
 * ```
 */

/** String tokens accepted as boolean `true` (case-insensitive). */
const TRUE_TOKENS = new Set(['true', 'on', 'yes', 'y'])
/** String tokens accepted as boolean `false` (case-insensitive). */
const FALSE_TOKENS = new Set(['false', 'off', 'no', 'n'])

/**
 * Resolve the raw value for a data point.
 * Returns `undefined` when no data point is bound, no value has arrived, or the
 * stored value is explicitly `null`.
 */
function rawValue(
  telemetryValues: Record<string, unknown> | undefined,
  dataPoint: string | undefined,
): unknown {
  if (!dataPoint || !telemetryValues) return undefined
  const value = telemetryValues[dataPoint]
  return value === null ? undefined : value
}

/** Coerce any telemetry payload into a finite number, else `fallback`. */
function coerceNumber(raw: unknown, fallback: number): number {
  if (typeof raw === 'number') return Number.isFinite(raw) ? raw : fallback
  // PLC booleans are commonly read as numbers elsewhere; 1/0 is the least
  // surprising mapping.
  if (typeof raw === 'boolean') return raw ? 1 : 0
  if (typeof raw === 'string') {
    const trimmed = raw.trim()
    if (trimmed === '') return fallback
    const parsed = Number(trimmed)
    return Number.isFinite(parsed) ? parsed : fallback
  }
  return fallback
}

/** Coerce any telemetry payload into a string, else `fallback`. */
function coerceString(raw: unknown, fallback: string): string {
  if (typeof raw === 'string') return raw
  if (typeof raw === 'number') return Number.isFinite(raw) ? String(raw) : fallback
  if (typeof raw === 'boolean') return raw ? 'true' : 'false'
  return fallback
}

/** Coerce any telemetry payload into a boolean, else `fallback`. */
function coerceBool(raw: unknown, fallback: boolean): boolean {
  if (typeof raw === 'boolean') return raw
  if (typeof raw === 'number') return Number.isFinite(raw) ? raw !== 0 : fallback
  if (typeof raw === 'string') {
    const token = raw.trim().toLowerCase()
    if (token === '') return fallback
    if (TRUE_TOKENS.has(token)) return true
    if (FALSE_TOKENS.has(token)) return false
    // Handles "0", "1", "0.0", "-1", …
    const parsed = Number(token)
    return Number.isFinite(parsed) ? parsed !== 0 : fallback
  }
  return fallback
}

/**
 * Read a numeric telemetry value (float or integer).
 * Always returns a finite `number`.
 *
 * @param telemetryValues The host-injected telemetry map.
 * @param dataPoint       The bound data point id (may be empty when unbound).
 * @param fallback        Returned when unbound, missing or unparsable.
 */
export function getTelemetryNumber(
  telemetryValues: Record<string, unknown> | undefined,
  dataPoint: string | undefined,
  fallback = 0,
): number {
  const safeFallback = Number.isFinite(fallback) ? fallback : 0
  const raw = rawValue(telemetryValues, dataPoint)
  return raw === undefined ? safeFallback : coerceNumber(raw, safeFallback)
}

/**
 * Read a string telemetry value.
 * Always returns a `string`.
 */
export function getTelemetryString(
  telemetryValues: Record<string, unknown> | undefined,
  dataPoint: string | undefined,
  fallback = '',
): string {
  const raw = rawValue(telemetryValues, dataPoint)
  return raw === undefined ? fallback : coerceString(raw, fallback)
}

/**
 * Read a boolean telemetry value.
 * Accepts native booleans, `0`/`1` numerics, and the strings
 * `"true"`/`"false"`/`"on"`/`"off"`/`"yes"`/`"no"`.
 * Always returns a `boolean`.
 */
export function getTelemetryBool(
  telemetryValues: Record<string, unknown> | undefined,
  dataPoint: string | undefined,
  fallback = false,
): boolean {
  const raw = rawValue(telemetryValues, dataPoint)
  return raw === undefined ? fallback : coerceBool(raw, fallback)
}

/** Shape of the telemetry helpers as exposed on `window.__MARMOT_SDK__`. */
export interface TelemetryHelpers {
  getNumber: typeof getTelemetryNumber
  getString: typeof getTelemetryString
  getBool: typeof getTelemetryBool
}

/**
 * Bundle published on the host SDK bridge under `__MARMOT_SDK__.telemetry`.
 * Short member names read better at the call site:
 * `sdk.telemetry.getNumber(values, dataPoint, 0)`.
 */
export const telemetryHelpers: TelemetryHelpers = {
  getNumber: getTelemetryNumber,
  getString: getTelemetryString,
  getBool: getTelemetryBool,
}

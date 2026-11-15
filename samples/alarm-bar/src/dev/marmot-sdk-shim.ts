/**
 * DEV-ONLY Marmot SDK bridge.
 *
 * The Marmot host injects `window.__MARMOT_SDK__` (shared Vue runtime, Onyx
 * icons, Chart.js and the telemetry helpers). A standalone `pnpm dev` workbench
 * has no host, so this module installs a minimal equivalent — including a local
 * mirror of the telemetry coercion helpers — so the widget behaves the same in
 * dev and in production.
 *
 * Scope note: this file is imported by `src/main.ts` only. The production bundle
 * entry is `src/index.ts`, so nothing in here is shipped to the canvas.
 *
 * Keep the coercion rules below in sync with the host implementation in
 * `frontend/src/composables/useTelemetryHelpers.ts`.
 */
import * as Vue from 'vue'
import * as OnyxIcons from '@sit-onyx/icons'
import { OnyxBadge, OnyxButton, OnyxIcon } from 'sit-onyx'
import type { MarmotSdk } from '../marmot-sdk'

const TRUE_TOKENS = new Set(['true', 'on', 'yes', 'y'])
const FALSE_TOKENS = new Set(['false', 'off', 'no', 'n'])

function rawValue(
  telemetryValues: Record<string, unknown> | undefined,
  dataPoint: string | undefined,
): unknown {
  if (!dataPoint || !telemetryValues) return undefined
  const value = telemetryValues[dataPoint]
  return value === null ? undefined : value
}

function coerceNumber(raw: unknown, fallback: number): number {
  if (typeof raw === 'number') return Number.isFinite(raw) ? raw : fallback
  if (typeof raw === 'boolean') return raw ? 1 : 0
  if (typeof raw === 'string') {
    const trimmed = raw.trim()
    if (trimmed === '') return fallback
    const parsed = Number(trimmed)
    return Number.isFinite(parsed) ? parsed : fallback
  }
  return fallback
}

function coerceString(raw: unknown, fallback: string): string {
  if (typeof raw === 'string') return raw
  if (typeof raw === 'number') return Number.isFinite(raw) ? String(raw) : fallback
  if (typeof raw === 'boolean') return raw ? 'true' : 'false'
  return fallback
}

function coerceBool(raw: unknown, fallback: boolean): boolean {
  if (typeof raw === 'boolean') return raw
  if (typeof raw === 'number') return Number.isFinite(raw) ? raw !== 0 : fallback
  if (typeof raw === 'string') {
    const token = raw.trim().toLowerCase()
    if (token === '') return fallback
    if (TRUE_TOKENS.has(token)) return true
    if (FALSE_TOKENS.has(token)) return false
    const parsed = Number(token)
    return Number.isFinite(parsed) ? parsed !== 0 : fallback
  }
  return fallback
}

if (typeof window !== 'undefined' && !window.__MARMOT_SDK__) {
  const sdk: MarmotSdk = {
    vue: Vue,
    icons: OnyxIcons as unknown as Record<string, unknown>,
    onyx: { OnyxIcon, OnyxBadge, OnyxButton },
    telemetry: {
      getNumber: (values, dataPoint, fallback = 0) => {
        const safeFallback = Number.isFinite(fallback) ? fallback : 0
        const raw = rawValue(values, dataPoint)
        return raw === undefined ? safeFallback : coerceNumber(raw, safeFallback)
      },
      getString: (values, dataPoint, fallback = '') => {
        const raw = rawValue(values, dataPoint)
        return raw === undefined ? fallback : coerceString(raw, fallback)
      },
      getBool: (values, dataPoint, fallback = false) => {
        const raw = rawValue(values, dataPoint)
        return raw === undefined ? fallback : coerceBool(raw, fallback)
      },
    },
  }

  window.__MARMOT_SDK__ = sdk
  console.info('[Marmot dev] Installed dev-only window.__MARMOT_SDK__ bridge.')
}

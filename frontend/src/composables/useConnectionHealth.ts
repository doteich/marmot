import { computed, onUnmounted, ref } from 'vue'
import { formatDistanceToNow } from 'date-fns'
import { useTelemetry } from './useTelemetry'

export const TELEMETRY_STALE_THRESHOLD_MS = 15 * 60 * 1000

export type ConnectionHealthState = 'live' | 'stale' | 'disconnected'

export interface ConnectionHealth {
  isHealthy: boolean
  state: ConnectionHealthState
  label: 'LIVE' | 'STALE' | 'OFFLINE'
  tooltip: string
}

/**
 * Evaluates live WebSocket connection health for viewers.
 *
 * Rules:
 * - Red (disconnected) until the initial WebSocket connection succeeds, and
 *   whenever the connection closes.
 * - Once connected, Green (live) while telemetry has arrived within the last
 *   15 minutes (or within 15 minutes of initial connection).
 * - Red (stale) if connected with no message received for over 15 minutes.
 */
export function useConnectionHealth() {
  const { isWsConnected, lastUpdate, connectedAt } = useTelemetry()
  const nowMs = ref(Date.now())

  const tickTimer = setInterval(() => {
    nowMs.value = Date.now()
  }, 15_000)

  onUnmounted(() => {
    clearInterval(tickTimer)
  })

  const health = computed<ConnectionHealth>(() => {
    if (!isWsConnected.value) {
      const tooltip = lastUpdate.value
        ? `WebSocket disconnected • Last message ${formatDistanceToNow(lastUpdate.value, { addSuffix: true })}`
        : 'WebSocket disconnected'
      return {
        isHealthy: false,
        state: 'disconnected',
        label: 'OFFLINE',
        tooltip,
      }
    }

    const referenceTime = lastUpdate.value ?? connectedAt.value
    const elapsedMs = referenceTime ? nowMs.value - referenceTime.getTime() : 0

    if (elapsedMs > TELEMETRY_STALE_THRESHOLD_MS) {
      const tooltip = lastUpdate.value
        ? `Stale telemetry • Last message ${formatDistanceToNow(lastUpdate.value, { addSuffix: true })} (>15 min)`
        : 'Stale telemetry • Connected, no message received for >15 min'
      return {
        isHealthy: false,
        state: 'stale',
        label: 'STALE',
        tooltip,
      }
    }

    const tooltip = lastUpdate.value
      ? `WebSocket connected • Last message ${formatDistanceToNow(lastUpdate.value, { addSuffix: true })}`
      : 'WebSocket connected • Waiting for telemetry'

    return {
      isHealthy: true,
      state: 'live',
      label: 'LIVE',
      tooltip,
    }
  })

  return {
    health,
  }
}

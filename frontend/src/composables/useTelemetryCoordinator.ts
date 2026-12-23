import { ref, reactive, computed, watch, type Ref } from 'vue'
import type { HistoryPoint, HistoryResponse } from './useHistoricalTelemetry'

// Module-level singleton state for the dashboard data coordinator
const seriesCache = reactive<Record<string, HistoryPoint[]>>({})
const metadataCache = reactive<Record<string, { name?: string; unit?: string; machineId?: string }>>({})
const subscriptions = new Map<string, Set<string>>() // datapointId -> Set<widgetId>
const isLoading = ref(false)
const lastFetched = ref<Date | null>(null)
const timeRange = ref<string>('1h') // '15m', '1h', '6h', '8h', '24h', '7d'
const refreshIntervalSeconds = ref<number>(0) // 0 = off (default in designer)

/**
 * Subscribers notified whenever the dashboard time range changes.
 *
 * Used by the SDK bridge so external widgets can follow the designer's "Time"
 * selector without reaching into Vue internals.
 */
const timeRangeListeners = new Set<(range: string) => void>()
const refreshListeners = new Set<() => void>()

watch(timeRange, (range) => {
  for (const listener of timeRangeListeners) {
    try {
      listener(range)
    } catch (err) {
      console.warn('[Coordinator] time-range listener failed:', err)
    }
  }
})

function notifyRefreshListeners() {
  for (const listener of refreshListeners) {
    try {
      listener()
    } catch (err) {
      console.warn('[Coordinator] refresh listener failed:', err)
    }
  }
}

/**
 * Subscribe to dashboard time-range changes.
 * @returns an unsubscribe function.
 */
export function onTimeRangeChange(callback: (range: string) => void): () => void {
  timeRangeListeners.add(callback)
  return () => {
    timeRangeListeners.delete(callback)
  }
}

/**
 * Subscribe to manual and auto-refresh cycles driven by the coordinator.
 * Used by widgets that fetch their own bucket/aggregation directly.
 * @returns an unsubscribe function.
 */
export function onRefresh(callback: () => void): () => void {
  refreshListeners.add(callback)
  return () => {
    refreshListeners.delete(callback)
  }
}

let batchTimer: ReturnType<typeof setTimeout> | null = null
let autoRefreshTimer: ReturnType<typeof setInterval> | null = null
let activeBatchController: AbortController | null = null

async function executeBatchFetch() {
  const activeDatapointIds = Array.from(subscriptions.keys()).filter((id) => {
    const subs = subscriptions.get(id)
    return subs && subs.size > 0
  })

  if (activeDatapointIds.length === 0) {
    return
  }

  activeBatchController?.abort()
  const controller = new AbortController()
  activeBatchController = controller
  const timeoutTimer = setTimeout(() => {
    controller.abort()
  }, 15_000)

  isLoading.value = true

  try {
    const params = new URLSearchParams()
    // Join all subscribed datapoint IDs for a single batched HTTP request
    params.set('datapointId', activeDatapointIds.join(','))
    params.set('from', timeRange.value)
    params.set('bucket', 'auto')
    // Request per-bucket AVERAGES. Without this the backend defaults to MAX(),
    // which is fine for a sparkline but wrong for anything showing a mean.
    // The backend still returns the true MIN/MAX/COUNT of the raw samples in
    // each bucket, whatever aggregation `value` uses.
    params.set('agg', 'avg')

    const res = await fetch(`/api/telemetry/history?${params.toString()}`, {
      signal: controller.signal,
    })
    if (res.ok) {
      const data: HistoryResponse = await res.json()
      if (activeBatchController === controller && data && data.series) {
        for (const s of data.series) {
          seriesCache[s.dataPointId] = s.points || []
          metadataCache[s.dataPointId] = {
            name: s.dataPointName,
            unit: s.unit,
            machineId: s.machineId,
          }
        }
        lastFetched.value = new Date()
      }
    }
  } catch (err) {
    const isAbort = err instanceof DOMException && err.name === 'AbortError'
    if (!isAbort) {
      console.warn('[Coordinator] Batch fetch failed:', err)
    }
  } finally {
    clearTimeout(timeoutTimer)
    if (activeBatchController === controller) {
      activeBatchController = null
      isLoading.value = false
    }
  }
}

/**
 * Schedule a debounced batch fetch so multiple mounting widgets are coalesced into 1 request
 */
function scheduleBatchFetch(delayMs = 50) {
  if (batchTimer) {
    clearTimeout(batchTimer)
  }
  batchTimer = setTimeout(() => {
    executeBatchFetch()
  }, delayMs)
}

function configureAutoRefresh(seconds: number) {
  refreshIntervalSeconds.value = seconds
  if (autoRefreshTimer) {
    clearInterval(autoRefreshTimer)
    autoRefreshTimer = null
  }
  if (seconds > 0) {
    autoRefreshTimer = setInterval(() => {
      notifyRefreshListeners()
      if (!isLoading.value) {
        executeBatchFetch()
      }
    }, seconds * 1000)
  }
}

export function useTelemetryCoordinator() {
  function register(widgetId: string, datapointId: string) {
    if (!datapointId) return

    if (!subscriptions.has(datapointId)) {
      subscriptions.set(datapointId, new Set())
    }
    subscriptions.get(datapointId)!.add(widgetId)

    // In Design Time: fetch once for preview if not in cache yet
    if (!seriesCache[datapointId] || seriesCache[datapointId].length === 0) {
      scheduleBatchFetch()
    }
  }

  function unregister(widgetId: string, datapointId?: string) {
    if (datapointId && subscriptions.has(datapointId)) {
      subscriptions.get(datapointId)!.delete(widgetId)
      if (subscriptions.get(datapointId)!.size === 0) {
        subscriptions.delete(datapointId)
      }
    } else {
      // Remove widget from all subscriptions
      for (const [dpId, subs] of subscriptions.entries()) {
        subs.delete(widgetId)
        if (subs.size === 0) {
          subscriptions.delete(dpId)
        }
      }
    }
  }

  function setTimeRange(range: string) {
    timeRange.value = range
    // Immediate batch refresh with new time window
    scheduleBatchFetch(0)
  }

  function refreshNow() {
    notifyRefreshListeners()
    executeBatchFetch()
  }

  function getSeries(datapointId: Ref<string | undefined> | string | undefined) {
    return computed(() => {
      const id = typeof datapointId === 'object' && 'value' in datapointId ? datapointId.value : datapointId
      if (!id) return []
      return seriesCache[id] || []
    })
  }

  function getMetadata(datapointId: Ref<string | undefined> | string | undefined) {
    return computed(() => {
      const id = typeof datapointId === 'object' && 'value' in datapointId ? datapointId.value : datapointId
      if (!id) return {}
      return metadataCache[id] || {}
    })
  }

  return {
    timeRange,
    refreshIntervalSeconds,
    isLoading,
    lastFetched,
    seriesCache,
    metadataCache,
    register,
    unregister,
    refreshNow,
    onRefresh,
    setTimeRange,
    configureAutoRefresh,
    getSeries,
    getMetadata,
  }
}

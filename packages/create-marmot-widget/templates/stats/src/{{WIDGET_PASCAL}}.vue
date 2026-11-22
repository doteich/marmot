<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import type { HistoryPoint, MarmotHistoryApi } from './marmot-sdk'

/**
 * Stats Card — min / average / max of a data point over a time window.
 *
 * This widget is the reference for **historical** telemetry. Unlike live-value
 * widgets that read `props.telemetryValues`, it asks the host for a bucketed
 * series:
 *
 *     window.__MARMOT_SDK__.history.fetch(dataPoint, { from, bucket: 'auto', agg: 'avg' })
 *
 * Why `agg: 'avg'`? The backend always reports the true `min`, `max` and
 * `count` of the raw samples in each bucket, regardless of the aggregation used
 * for `value`. So a single request gives us everything: bucket averages (for a
 * correct weighted mean) *and* exact extremes.
 */
const props = withDefaults(
  defineProps<{
    /** Title shown in the card header. Falls back to the data point name. */
    label?: string
    /** Telemetry key to analyse. */
    dataPoint?: string
    /** Unit override. When empty the unit reported by the backend is used. */
    unit?: string
    /** Decimal places for all three readouts. */
    precision?: number
    /**
     * Time window override, e.g. `'15m' | '1h' | '8h' | '24h' | '7d'`.
     * When empty the widget follows the dashboard's time-range selector.
     */
    timeRange?: string
    /** Custom background fill; empty string falls back to frosted glass. */
    backgroundColor?: string
  }>(),
  {
    label: '',
    dataPoint: '',
    unit: '',
    precision: 1,
    timeRange: '',
    backgroundColor: '',
  },
)

const sdk = window.__MARMOT_SDK__
const history = sdk?.history as MarmotHistoryApi | undefined

/* -------------------------------------------------------------------------- */
/* Data fetching                                                              */
/* -------------------------------------------------------------------------- */

const points = ref<HistoryPoint[]>([])
const seriesUnit = ref('')
const seriesName = ref('')
const isLoading = ref(false)
const loadError = ref<string | null>(null)

/** Reactive mirror of the dashboard's range so `computed`s can depend on it. */
const dashboardRange = ref<string>(history?.getTimeRange?.() ?? '1h')
let unsubscribeRange: (() => void) | undefined

/** An explicit prop wins; otherwise follow the dashboard selector. */
const effectiveRange = computed(() => props.timeRange || dashboardRange.value)

const hasDataPoint = computed(() => props.dataPoint.trim() !== '')

// Guards against out-of-order responses when the data point or range changes
// rapidly: only the most recent request is allowed to write to state.
let requestToken = 0

async function load(): Promise<void> {
  const token = ++requestToken

  if (!history || !hasDataPoint.value) {
    points.value = []
    seriesUnit.value = ''
    seriesName.value = ''
    loadError.value = null
    isLoading.value = false
    return
  }

  isLoading.value = true
  loadError.value = null

  try {
    const series = await history.fetch(props.dataPoint, {
      from: effectiveRange.value,
      bucket: 'auto',
      agg: 'avg',
    })
    if (token !== requestToken) return // a newer request has superseded this one

    points.value = series?.points ?? []
    seriesUnit.value = series?.unit ?? ''
    seriesName.value = series?.dataPointName ?? ''
  } catch (err) {
    if (token !== requestToken) return
    loadError.value = err instanceof Error ? err.message : String(err)
    points.value = []
  } finally {
    if (token === requestToken) isLoading.value = false
  }
}

onMounted(() => {
  unsubscribeRange = history?.subscribeTimeRange?.((range) => {
    dashboardRange.value = range
  })
  void load()
})

onUnmounted(() => {
  unsubscribeRange?.()
})

// Re-fetch when the binding or the time window changes.
watch([() => props.dataPoint, () => props.timeRange, dashboardRange], () => {
  void load()
})

/* -------------------------------------------------------------------------- */
/* Aggregates                                                                 */
/* -------------------------------------------------------------------------- */

interface Stats {
  buckets: number
  samples: number
  min: number | null
  max: number | null
  avg: number | null
}

const stats = computed<Stats>(() => {
  const list = points.value
  if (list.length === 0) return { buckets: 0, samples: 0, min: null, max: null, avg: null }

  let min = Number.POSITIVE_INFINITY
  let max = Number.NEGATIVE_INFINITY
  let weightedSum = 0
  let sampleCount = 0

  for (const point of list) {
    // `min`/`max` are the extremes of the raw samples. In `raw` mode (short
    // windows) only `value` exists, and each point *is* a single sample.
    min = Math.min(min, point.min ?? point.value)
    max = Math.max(max, point.max ?? point.value)

    // `value` is the bucket average, so weight it by the number of samples it
    // represents to get a correct overall mean.
    const weight = point.count ?? 1
    weightedSum += point.value * weight
    sampleCount += weight
  }

  return {
    buckets: list.length,
    samples: sampleCount,
    min,
    max,
    avg: sampleCount > 0 ? weightedSum / sampleCount : null,
  }
})

/* -------------------------------------------------------------------------- */
/* Presentation                                                               */
/* -------------------------------------------------------------------------- */

const decimals = computed(() => {
  const n = Number(props.precision)
  return Number.isFinite(n) && n >= 0 ? Math.floor(n) : 1
})

const shownUnit = computed(() => props.unit || seriesUnit.value)
const shownLabel = computed(() => props.label || seriesName.value || 'Statistics')
const hasData = computed(() => stats.value.buckets > 0)

function format(value: number | null): string {
  return value === null ? '—' : value.toFixed(decimals.value)
}
</script>

<template>
  <div
    class="widget-card stats-widget"
    :class="props.backgroundColor === '' ? 'widget-glass' : ''"
    :style="{ background: props.backgroundColor }"
  >
    <div class="stats-header">
      <span class="stats-label">{{ shownLabel }}</span>
      <span class="stats-range">{{ effectiveRange }}</span>
    </div>

    <div v-if="!hasDataPoint" class="stats-message">Select a data point</div>
    <div v-else-if="isLoading && !hasData" class="stats-message">Loading…</div>
    <div v-else-if="loadError" class="stats-message stats-error">{{ loadError }}</div>
    <div v-else-if="!hasData" class="stats-message">No data in range</div>

    <template v-else>
      <div class="stats-grid">
        <div class="stats-cell">
          <span class="stats-key">Min</span>
          <span class="stats-value">{{ format(stats.min) }}</span>
        </div>
        <div class="stats-cell">
          <span class="stats-key">Avg</span>
          <span class="stats-value">{{ format(stats.avg) }}</span>
        </div>
        <div class="stats-cell">
          <span class="stats-key">Max</span>
          <span class="stats-value">{{ format(stats.max) }}</span>
        </div>
      </div>

      <div class="stats-footer">
        <span v-if="shownUnit" class="stats-unit">{{ shownUnit }}</span>
        <span class="stats-samples">{{ stats.samples }} samples · {{ stats.buckets }} buckets</span>
      </div>
    </template>
  </div>
</template>

<style scoped>
.stats-widget {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  box-sizing: border-box;
  overflow: hidden;
  user-select: none;
}

.stats-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
}

.stats-label {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.4px;
  text-transform: uppercase;
  opacity: 0.75;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stats-range {
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 600;
  padding: 1px 6px;
  border-radius: 10px;
  background: rgba(127, 127, 127, 0.18);
  opacity: 0.85;
}

.stats-grid {
  flex: 1;
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
  min-height: 0;
}

.stats-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  border-radius: 6px;
  background: rgba(127, 127, 127, 0.1);
}

.stats-key {
  font-size: 10px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.3px;
  opacity: 0.6;
}

.stats-value {
  font-size: 18px;
  font-weight: 700;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}

.stats-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 10px;
  opacity: 0.6;
}

.stats-unit {
  font-weight: 700;
}

.stats-samples {
  font-variant-numeric: tabular-nums;
}

.stats-message {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  opacity: 0.6;
  text-align: center;
}

.stats-error {
  color: #ef4444;
  opacity: 0.9;
}
</style>

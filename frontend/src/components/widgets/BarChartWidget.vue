<script lang="ts">
export { default as BarChartConfig } from './BarChartConfig.vue'
</script>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch } from 'vue'
import { Chart, type ChartConfiguration } from 'chart.js'
import { getChartThemeColors } from '@/plugins/chart'
import { fetchTelemetryHistory, type HistoryPoint } from '@/composables/useHistoricalTelemetry'
import { useTelemetryCoordinator } from '@/composables/useTelemetryCoordinator'

const props = withDefaults(
  defineProps<{
    title?: string
    dataPoint?: string
    unit?: string
    barColor?: string
    interval?: string // '5m', '10m', '15m', '30m', '1h', '4h', '8h', '24h'
    calcMode?: 'delta' | 'sum' | 'avg' | 'max'
    maxBars?: number
    targetValue?: number
    showTargetLine?: boolean
    backgroundColor?: string
    borderColor?: string
    telemetryValues?: Record<string, unknown>
  }>(),
  {
    title: 'Output / Throughput',
    dataPoint: '',
    unit: 'pcs',
    barColor: '#10b981',
    interval: '1h',
    calcMode: 'delta',
    maxBars: 24,
    targetValue: undefined,
    showTargetLine: false,
    backgroundColor: '',
    borderColor: '',
    telemetryValues: () => ({}),
  }
)

const canvasRef = ref<HTMLCanvasElement | null>(null)
const containerRef = ref<HTMLDivElement | null>(null)
const canvasWrapperRef = ref<HTMLDivElement | null>(null)
let chartInstance: Chart | null = null
let resizeObserver: ResizeObserver | null = null

const { timeRange, onRefresh } = useTelemetryCoordinator()

const seriesPoints = ref<HistoryPoint[]>([])
const seriesMetadata = ref<{ name?: string; unit?: string }>({})
const isLoading = ref(false)
const fetchError = ref<string | null>(null)
let fetchSeq = 0
let activeAbortController: AbortController | null = null

const safeMaxBars = computed(() => {
  const n = Math.round(Number(props.maxBars))
  if (!Number.isFinite(n) || n <= 0) return 24
  return Math.max(4, Math.min(100, n))
})

const activeUnit = computed(() => props.unit || seriesMetadata.value.unit || '')

/**
 * Fetch bucketed data directly from TimescaleDB using this widget's own
 * `interval` and `calcMode` aggregation instead of re-aggregating the
 * coordinator's pre-bucketed `agg=avg` points.
 */
async function loadBars(fromAutoRefresh = false) {
  const dp = props.dataPoint
  if (!dp) {
    activeAbortController?.abort()
    activeAbortController = null
    seriesPoints.value = []
    seriesMetadata.value = {}
    fetchError.value = null
    isLoading.value = false
    return
  }

  // Skip overlapping background polls while a request is still in flight
  if (fromAutoRefresh && isLoading.value) return

  activeAbortController?.abort()
  const controller = new AbortController()
  activeAbortController = controller

  const seq = ++fetchSeq
  isLoading.value = true
  fetchError.value = null

  try {
    const series = await fetchTelemetryHistory(dp, {
      from: timeRange.value || '1h',
      bucket: props.interval || '1h',
      agg: props.calcMode || 'delta',
      limit: safeMaxBars.value,
      signal: controller.signal,
      timeoutMs: 15_000,
    })
    if (seq !== fetchSeq) return
    const pts = series?.points || []
    seriesPoints.value = pts.length > safeMaxBars.value ? pts.slice(-safeMaxBars.value) : pts
    seriesMetadata.value = {
      name: series?.dataPointName,
      unit: series?.unit,
    }
  } catch (err) {
    const isAbort =
      controller.signal.aborted ||
      (err instanceof DOMException && err.name === 'AbortError')
    if (isAbort || seq !== fetchSeq) return
    fetchError.value = err instanceof Error ? err.message : 'Failed to load bar chart data'
  } finally {
    if (seq === fetchSeq) {
      activeAbortController = null
      isLoading.value = false
    }
  }
}

watch(
  [() => props.dataPoint, () => props.interval, () => props.calcMode, safeMaxBars, timeRange],
  () => {
    void loadBars(false)
  },
  { immediate: true }
)

const unsubscribeRefresh = onRefresh(() => {
  void loadBars(true)
})

interface BucketData {
  label: string
  timestamp: number
  value: number
  count: number
}

const bucketedData = computed<BucketData[]>(() => {
  const raw = seriesPoints.value
  if (!raw || raw.length === 0) return []

  const mode = props.calcMode || 'delta'
  const intervalStr = props.interval || '1h'
  const isDaily = intervalStr === '24h' || intervalStr === '1d'

  const sorted = [...raw].sort(
    (a, b) => new Date(a.time).getTime() - new Date(b.time).getTime()
  )

  const firstTime = new Date(sorted[0]!.time).getTime()
  const lastTime = new Date(sorted[sorted.length - 1]!.time).getTime()
  const spansMultipleDays =
    sorted.length > 1 &&
    (lastTime - firstTime > 18 * 3600 * 1000 ||
      new Date(firstTime).toDateString() !== new Date(lastTime).toDateString())

  return sorted.map((pt) => {
    const timestamp = new Date(pt.time).getTime()
    const d = new Date(timestamp)
    let label = ''
    if (isDaily) {
      label = d.toLocaleDateString([], { day: '2-digit', month: '2-digit' })
    } else if (spansMultipleDays) {
      const datePart = d.toLocaleDateString([], { day: '2-digit', month: '2-digit' })
      const timePart = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
      label = `${datePart} ${timePart}`
    } else {
      label = d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })
    }

    // Clamp negative jumps caused by industrial counter wraps/resets
    const rawVal = mode === 'delta' ? Math.max(0, pt.value) : pt.value

    return {
      label,
      timestamp,
      value: Math.round(rawVal * 100) / 100,
      count: pt.count ?? 1,
    }
  })
})

const latestValue = computed(() => {
  if (bucketedData.value.length === 0) return null
  return bucketedData.value[bucketedData.value.length - 1]?.value ?? null
})

const summaryLabel = computed(() => {
  if (props.calcMode === 'avg') return 'Avg'
  if (props.calcMode === 'max') return 'Peak'
  return 'Total'
})

const summaryValue = computed(() => {
  if (bucketedData.value.length === 0) return 0
  if (props.calcMode === 'avg') {
    return (
      bucketedData.value.reduce((acc, b) => acc + b.value, 0) /
      bucketedData.value.length
    )
  }
  if (props.calcMode === 'max') {
    return Math.max(...bucketedData.value.map((b) => b.value))
  }
  return bucketedData.value.reduce((acc, b) => acc + b.value, 0)
})

function buildChartConfig(): ChartConfiguration {
  const theme = getChartThemeColors(containerRef.value)
  const data = bucketedData.value
  const labels = data.map((b) => b.label)
  const values = data.map((b) => b.value)

  const datasets: ChartConfiguration['data']['datasets'] = [
    {
      type: 'bar',
      label: props.title || 'Throughput',
      data: values,
      backgroundColor: props.barColor || '#10b981',
      hoverBackgroundColor: '#38bdf8',
      borderRadius: 4,
      borderSkipped: false,
    },
  ]

  // Optional target line dataset
  if (props.showTargetLine && props.targetValue !== undefined && labels.length > 0) {
    datasets.push({
      type: 'line',
      label: `Target (${props.targetValue})`,
      data: labels.map(() => props.targetValue as number),
      borderColor: '#f59e0b',
      borderWidth: 2,
      borderDash: [5, 5],
      pointRadius: 0,
      fill: false,
    })
  }

  return {
    type: 'bar',
    data: {
      labels,
      datasets,
    },
    options: {
      // Disabled because Viewer/Designer wrap widgets in CSS `transform: scale()`.
      // Chart.js's built-in responsive resize measures via getBoundingClientRect(),
      // which includes ancestor scale and clips the X-axis when scale > 1.
      responsive: false,
      maintainAspectRatio: false,
      animation: {
        duration: 350,
      },
      plugins: {
        legend: {
          display: props.showTargetLine,
          labels: {
            color: theme.textColor,
            boxWidth: 12,
            font: { size: 10, family: 'inherit' },
          },
        },
        tooltip: {
          backgroundColor: theme.tooltipBg,
          titleColor: theme.tooltipText,
          bodyColor: theme.tooltipText,
          borderColor: theme.tooltipBorder,
          borderWidth: 1,
          padding: 8,
          callbacks: {
            title(items) {
              const idx = items[0]?.dataIndex
              if (idx == null) return ''
              const bucket = bucketedData.value[idx]
              if (!bucket) return items[0]?.label || ''
              const d = new Date(bucket.timestamp)
              const datePart = d.toLocaleDateString([], {
                day: '2-digit',
                month: '2-digit',
                year: 'numeric',
              })
              const timePart = d.toLocaleTimeString([], {
                hour: '2-digit',
                minute: '2-digit',
              })
              return `${datePart}, ${timePart}`
            },
            label(ctx) {
              return `${ctx.dataset.label}: ${ctx.parsed.y} ${activeUnit.value}`
            },
          },
        },
      },
      scales: {
        x: {
          grid: {
            display: false,
          },
          ticks: {
            color: theme.textColor,
            font: { size: 10 },
            maxRotation: 0,
            autoSkip: true,
            maxTicksLimit: 10,
          },
          border: {
            color: theme.borderColor,
          },
        },
        y: {
          beginAtZero: true,
          grid: {
            color: theme.gridColor,
          },
          ticks: {
            color: theme.textColor,
            font: { size: 10 },
          },
          border: {
            color: theme.borderColor,
          },
        },
      },
    },
  }
}

function syncChartSize() {
  if (!chartInstance || !canvasWrapperRef.value) return
  const width = Math.floor(canvasWrapperRef.value.clientWidth)
  const height = Math.floor(canvasWrapperRef.value.clientHeight)
  if (width > 0 && height > 0) {
    chartInstance.resize(width, height)
  }
}

function renderChart() {
  if (!canvasRef.value) return

  if (chartInstance) {
    chartInstance.destroy()
    chartInstance = null
  }

  if (canvasWrapperRef.value) {
    const width = Math.floor(canvasWrapperRef.value.clientWidth)
    const height = Math.floor(canvasWrapperRef.value.clientHeight)
    if (width > 0 && height > 0) {
      canvasRef.value.width = width
      canvasRef.value.height = height
    }
  }

  const config = buildChartConfig()
  chartInstance = new Chart(canvasRef.value, config)
  syncChartSize()
}

function updateChartData() {
  if (!chartInstance) {
    renderChart()
    return
  }

  const theme = getChartThemeColors(containerRef.value)
  const data = bucketedData.value
  const labels = data.map((b) => b.label)
  const values = data.map((b) => b.value)

  chartInstance.data.labels = labels
  if (chartInstance.data.datasets[0]) {
    chartInstance.data.datasets[0].data = values
    chartInstance.data.datasets[0].backgroundColor = props.barColor || '#10b981'
    chartInstance.data.datasets[0].label = props.title || 'Throughput'
  }

  // Update or toggle target line
  if (props.showTargetLine && props.targetValue !== undefined && labels.length > 0) {
    const targetData = labels.map(() => props.targetValue as number)
    if (chartInstance.data.datasets[1]) {
      chartInstance.data.datasets[1].data = targetData
      chartInstance.data.datasets[1].label = `Target (${props.targetValue})`
    } else {
      chartInstance.data.datasets.push({
        type: 'line',
        label: `Target (${props.targetValue})`,
        data: targetData,
        borderColor: '#f59e0b',
        borderWidth: 2,
        borderDash: [5, 5],
        pointRadius: 0,
        fill: false,
      })
    }
  } else if (chartInstance.data.datasets.length > 1) {
    chartInstance.data.datasets.splice(1, 1)
  }

  // Update theme colors in scales
  if (chartInstance.options.scales?.y?.grid) {
    chartInstance.options.scales.y.grid.color = theme.gridColor
  }

  chartInstance.update('none')
}

watch(
  [
    () => bucketedData.value,
    () => props.barColor,
    () => props.targetValue,
    () => props.showTargetLine,
    () => props.title,
  ],
  () => {
    updateChartData()
  },
  { deep: true }
)

onMounted(() => {
  renderChart()

  if (canvasWrapperRef.value) {
    resizeObserver = new ResizeObserver(() => {
      syncChartSize()
    })
    resizeObserver.observe(canvasWrapperRef.value)
  }
  window.addEventListener('resize', syncChartSize)
})

onBeforeUnmount(() => {
  unsubscribeRefresh()
  activeAbortController?.abort()
  activeAbortController = null
  window.removeEventListener('resize', syncChartSize)
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (chartInstance) {
    chartInstance.destroy()
    chartInstance = null
  }
})
</script>

<template>
  <div
    ref="containerRef"
    class="bar-chart-card widget-card"
    :class="{
      'widget-solid': backgroundColor === 'solid',
      'widget-glass': !backgroundColor || backgroundColor === 'glass' || backgroundColor === 'transparent',
    }"
    :style="{
      background: (backgroundColor && !['glass', 'solid', 'transparent'].includes(backgroundColor))
        ? backgroundColor
        : undefined,
      borderColor: borderColor || undefined,
    }"
  >
    <!-- Header -->
    <div class="chart-header">
      <div class="header-meta">
        <span class="chart-title">{{ title }}</span>
        <span class="chart-tag">
          {{ seriesMetadata.name || '' }} ({{ interval }} {{ calcMode }})
        </span>
      </div>

      <div class="header-readout">
        <div class="readout-block">
          <span class="readout-label">Latest</span>
          <span v-if="latestValue !== null" class="readout-val">
            {{ latestValue.toFixed(0) }} <span class="readout-unit">{{ activeUnit }}</span>
          </span>
          <span v-else class="readout-empty">--</span>
        </div>

        <div class="readout-block">
          <span class="readout-label">{{ summaryLabel }}</span>
          <span class="readout-val">
            {{ summaryValue.toFixed(0) }} <span class="readout-unit">{{ activeUnit }}</span>
          </span>
        </div>

        <span v-if="isLoading" class="sync-indicator">Syncing...</span>
      </div>
    </div>

    <!-- Canvas Chart Container -->
    <div ref="canvasWrapperRef" class="chart-canvas-wrapper">
      <canvas ref="canvasRef"></canvas>

      <div v-if="fetchError" class="empty-overlay is-error">
        <span>{{ fetchError }}</span>
      </div>
      <div v-else-if="bucketedData.length === 0 && !isLoading" class="empty-overlay">
        <span v-if="!dataPoint">Select a Data Point in Properties</span>
        <span v-else>No throughput / bucket data recorded for {{ interval }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.bar-chart-card {
  width: 100%;
  height: 100%;
  border-radius: 8px;
  border-width: 1px;
  border-style: solid;
  display: flex;
  flex-direction: column;
  padding: 10px 14px;
  box-sizing: border-box;
  color: var(--canvas-theme-text, #f4f4f5);
  overflow: hidden;
  user-select: none;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 4px;
  flex-shrink: 0;
}

.header-meta {
  display: flex;
  align-items: baseline;
  gap: 8px;
  min-width: 0;
}

.chart-title {
  font-size: 13px;
  font-weight: 700;
  color: var(--canvas-theme-text, #f4f4f5);
  text-transform: uppercase;
  letter-spacing: 0.5px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.chart-tag {
  font-size: 11px;
  color: var(--canvas-theme-text-muted, #a1a1aa);
  white-space: nowrap;
}

.header-readout {
  display: flex;
  align-items: baseline;
  gap: 12px;
  flex-shrink: 0;
}

.readout-block {
  display: flex;
  align-items: baseline;
  gap: 4px;
}

.readout-label {
  font-size: 10px;
  color: var(--canvas-theme-text-muted, #a1a1aa);
  text-transform: uppercase;
}

.readout-val {
  font-size: 15px;
  font-weight: 700;
  color: var(--canvas-theme-text, #f4f4f5);
}

.readout-unit {
  font-size: 11px;
  font-weight: 500;
  color: var(--canvas-theme-text-muted, #a1a1aa);
}

.readout-empty {
  font-size: 13px;
  color: var(--canvas-theme-text-muted, #a1a1aa);
}

.sync-indicator {
  font-size: 10px;
  color: var(--app-accent);
  animation: pulse 1.5s infinite;
}

.chart-canvas-wrapper {
  position: relative;
  flex: 1;
  width: 100%;
  min-height: 0;
}

.chart-canvas-wrapper canvas {
  position: absolute;
  top: 0;
  left: 0;
  display: block;
}

.empty-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: var(--app-text-muted);
  pointer-events: none;
  text-align: center;
  padding: 0 12px;
}

.empty-overlay.is-error {
  color: #f87171;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}
</style>

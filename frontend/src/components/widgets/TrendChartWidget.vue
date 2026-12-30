<script lang="ts">
export { default as TrendChartConfig } from './TrendChartConfig.vue'
</script>

<script setup lang="ts">
import { ref, computed, toRef, onMounted, onBeforeUnmount, watch } from 'vue'
import { Chart, type ChartConfiguration, type ScriptableContext, type ChartDataset } from 'chart.js'
import type { AnnotationOptions } from 'chartjs-plugin-annotation'
import { getChartThemeColors } from '@/plugins/chart'
import { useHistoricalTelemetry, type HistoryPoint } from '@/composables/useHistoricalTelemetry'

const props = withDefaults(
  defineProps<{
    title?: string
    dataPoint?: string
    unit?: string
    showArea?: boolean
    lineColor?: string
    interpolation?: 'linear' | 'cubic'
    showGrid?: boolean
    min?: number
    max?: number
    upperWarning?: number
    lowerWarning?: number
    upperCritical?: number
    lowerCritical?: number
    backgroundColor?: string
    borderColor?: string
    telemetryValues?: Record<string, unknown>
  }>(),
  {
    title: 'Trend Chart',
    dataPoint: '',
    unit: '',
    showArea: true,
    lineColor: '#0284c7',
    interpolation: 'linear',
    showGrid: true,
    upperWarning: undefined,
    lowerWarning: undefined,
    upperCritical: undefined,
    lowerCritical: undefined,
    backgroundColor: '',
    borderColor: '',
    telemetryValues: () => ({}),
  }
)

const canvasRef = ref<HTMLCanvasElement | null>(null)
const containerRef = ref<HTMLDivElement | null>(null)
const canvasWrapperRef = ref<HTMLDivElement | null>(null)
let chartInstance: Chart<'line'> | null = null
let resizeObserver: ResizeObserver | null = null

const dataPointRef = toRef(props, 'dataPoint')
const { points: historicalPoints, metadata, isLoading } = useHistoricalTelemetry(dataPointRef)

const activeUnit = computed(() => props.unit || metadata.value.unit || '')

/**
 * Combine historical series points with real-time websocket tail if available
 */
const chartPoints = computed<HistoryPoint[]>(() => {
  const pts = [...(historicalPoints.value || [])]

  if (props.dataPoint && props.telemetryValues && props.dataPoint in props.telemetryValues) {
    const raw = props.telemetryValues[props.dataPoint]
    const num = Number(raw)
    if (!isNaN(num)) {
      pts.push({
        time: new Date().toISOString(),
        value: num,
        count: 1,
      })
    }
  }

  return pts
})

const currentValue = computed<number | null>(() => {
  if (props.dataPoint && props.telemetryValues && props.dataPoint in props.telemetryValues) {
    const raw = props.telemetryValues[props.dataPoint]
    const num = Number(raw)
    if (!isNaN(num)) return num
  }
  if (chartPoints.value.length > 0) {
    return chartPoints.value[chartPoints.value.length - 1]?.value ?? null
  }
  return null
})

function isFiniteNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

const breachState = computed<'critical' | 'warning' | 'normal'>(() => {
  const v = currentValue.value
  if (v === null) return 'normal'
  if (
    (isFiniteNumber(props.upperCritical) && v >= props.upperCritical) ||
    (isFiniteNumber(props.lowerCritical) && v <= props.lowerCritical)
  ) {
    return 'critical'
  }
  if (
    (isFiniteNumber(props.upperWarning) && v >= props.upperWarning) ||
    (isFiniteNumber(props.lowerWarning) && v <= props.lowerWarning)
  ) {
    return 'warning'
  }
  return 'normal'
})

function buildLimitAnnotations(): Record<string, AnnotationOptions<'line'>> {
  const annotations: Record<string, AnnotationOptions<'line'>> = {}

  const addLine = (
    key: string,
    value: number | undefined,
    level: 'warning' | 'critical'
  ) => {
    if (!isFiniteNumber(value)) return
    const isCritical = level === 'critical'
    annotations[key] = {
      type: 'line',
      yMin: value,
      yMax: value,
      yScaleID: 'y',
      adjustScaleRange: true,
      borderColor: isCritical ? '#ef4444' : '#f59e0b',
      borderWidth: isCritical ? 1.75 : 1.5,
      borderDash: isCritical ? [4, 3] : [6, 4],
      label: {
        display: true,
        content: `${isCritical ? 'CRIT' : 'WARN'} ${value}`,
        position: 'end',
        xAdjust: -4,
        backgroundColor: isCritical ? 'rgba(239, 68, 68, 0.92)' : 'rgba(245, 158, 11, 0.9)',
        color: isCritical ? '#ffffff' : '#0f172a',
        padding: { x: 5, y: 2 },
        borderRadius: 3,
        font: { size: 9, weight: 'bold' },
      },
    }
  }

  addLine('lowerWarning', props.lowerWarning, 'warning')
  addLine('upperWarning', props.upperWarning, 'warning')
  addLine('lowerCritical', props.lowerCritical, 'critical')
  addLine('upperCritical', props.upperCritical, 'critical')

  return annotations
}


const spansAcrossDays = computed(() => {
  const pts = chartPoints.value
  const first = pts[0]
  const last = pts[pts.length - 1]
  if (!first || !last || pts.length < 2) return false
  const t0 = new Date(first.time).getTime()
  const t1 = new Date(last.time).getTime()
  const minTime = Math.min(t0, t1)
  const maxTime = Math.max(t0, t1)
  return (
    maxTime - minTime > 18 * 3600 * 1000 ||
    new Date(minTime).toDateString() !== new Date(maxTime).toDateString()
  )
})

function buildChartConfig(): ChartConfiguration<'line'> {
  const theme = getChartThemeColors(containerRef.value)
  const pts = chartPoints.value
  const isCubic = props.interpolation === 'cubic'

  const data = pts.map((p) => ({
    x: new Date(p.time).getTime(),
    y: p.value,
  }))

  return {
    type: 'line',
    data: {
      datasets: [
        {
          label: props.title || 'Trend',
          data,
          borderColor: props.lineColor || '#0284c7',
          borderWidth: 2,
          pointRadius: 0,
          pointHoverRadius: 5,
          pointHoverBackgroundColor: props.lineColor || '#0284c7',
          pointHoverBorderColor: '#fff',
          pointHoverBorderWidth: 2,
          fill: props.showArea !== false ? 'origin' : false,
          backgroundColor: (context: ScriptableContext<'line'>) => {
            const chart = context.chart
            const { ctx, chartArea } = chart
            if (!chartArea) return 'rgba(2, 132, 199, 0.1)'
            const gradient = ctx.createLinearGradient(0, chartArea.top, 0, chartArea.bottom)
            gradient.addColorStop(0, hexToRgba(props.lineColor || '#0284c7', 0.35))
            gradient.addColorStop(1, hexToRgba(props.lineColor || '#0284c7', 0.0))
            return gradient
          },
          tension: isCubic ? 0.4 : 0,
          cubicInterpolationMode: isCubic ? 'monotone' : 'default',
        },
      ],
    },
    options: {
      // Disabled because Viewer/Designer wrap widgets in CSS `transform: scale()`.
      // Chart.js's built-in responsive resize measures via getBoundingClientRect(),
      // which includes ancestor scale and clips the X-axis when scale > 1.
      responsive: false,
      maintainAspectRatio: false,
      animation: {
        duration: 300,
      },
      interaction: {
        intersect: false,
        mode: 'index',
      },
      plugins: {
        legend: {
          display: false,
        },
        annotation: {
          annotations: buildLimitAnnotations(),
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
              const xVal = items[0]?.parsed?.x
              if (xVal == null) return ''
              const d = new Date(xVal)
              const datePart = d.toLocaleDateString([], {
                day: '2-digit',
                month: '2-digit',
                year: 'numeric',
              })
              const timePart = d.toLocaleTimeString([], {
                hour: '2-digit',
                minute: '2-digit',
                second: '2-digit',
              })
              return `${datePart}, ${timePart}`
            },
            label(ctx) {
              const val = ctx.parsed?.y != null ? ctx.parsed.y.toFixed(2) : '--'
              return `${ctx.dataset.label}: ${val} ${activeUnit.value}`
            },
          },
        },
      },
      scales: {
        x: {
          type: 'time',
          time: {
            displayFormats: {
              minute: spansAcrossDays.value ? 'dd.MM HH:mm' : 'HH:mm',
              hour: spansAcrossDays.value ? 'dd.MM HH:mm' : 'HH:mm',
              day: 'dd.MM',
            },
          },
          grid: {
            display: false,
          },
          ticks: {
            color: theme.textColor,
            font: { size: 10 },
            maxRotation: 0,
            autoSkip: true,
            maxTicksLimit: 8,
          },
          border: {
            color: theme.borderColor,
          },
        },
        y: {
          min: props.min,
          max: props.max,
          grace: '5%',
          grid: {
            display: props.showGrid !== false,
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

function hexToRgba(hex: string, alpha: number): string {
  if (hex.startsWith('rgb')) return hex
  let c = hex.replace('#', '')
  if (c.length === 3) {
    c = c.split('').map((char) => char + char).join('')
  }
  const num = parseInt(c, 16)
  const r = (num >> 16) & 255
  const g = (num >> 8) & 255
  const b = num & 255
  return `rgba(${r}, ${g}, ${b}, ${alpha})`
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
  const pts = chartPoints.value

  const data = pts.map((p) => ({
    x: new Date(p.time).getTime(),
    y: p.value,
  }))

  const ds = chartInstance.data.datasets[0] as ChartDataset<'line'> | undefined
  if (ds) {
    const isCubic = props.interpolation === 'cubic'
    ds.data = data
    ds.borderColor = props.lineColor || '#0284c7'
    ds.label = props.title || 'Trend'
    ds.fill = props.showArea !== false ? 'origin' : false
    ds.tension = isCubic ? 0.4 : 0
    ds.cubicInterpolationMode = isCubic ? 'monotone' : 'default'
  }

  if (chartInstance.options.plugins?.annotation) {
    chartInstance.options.plugins.annotation.annotations = buildLimitAnnotations()
  }

  // Update Y scale min/max
  if (chartInstance.options.scales?.y) {
    chartInstance.options.scales.y.min = props.min
    chartInstance.options.scales.y.max = props.max
    if (chartInstance.options.scales.y.grid) {
      chartInstance.options.scales.y.grid.display = props.showGrid !== false
      chartInstance.options.scales.y.grid.color = theme.gridColor
    }
  }

  // Update X scale time displayFormats dynamically
  const xScale = chartInstance.options.scales?.x as
    | { time?: { displayFormats?: Record<string, string> } }
    | undefined
  if (xScale?.time) {
    xScale.time.displayFormats = {
      minute: spansAcrossDays.value ? 'dd.MM HH:mm' : 'HH:mm',
      hour: spansAcrossDays.value ? 'dd.MM HH:mm' : 'HH:mm',
      day: 'dd.MM',
    }
  }

  chartInstance.update('none')
}

watch(
  [
    () => chartPoints.value,
    () => props.lineColor,
    () => props.interpolation,
    () => props.showArea,
    () => props.showGrid,
    () => props.min,
    () => props.max,
    () => props.upperWarning,
    () => props.lowerWarning,
    () => props.upperCritical,
    () => props.lowerCritical,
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
    class="trend-chart-card widget-card"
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
    <div
      class="chart-header"
      :class="{
        'is-warning': breachState === 'warning',
        'is-critical': breachState === 'critical',
      }"
    >
      <div class="header-meta">
        <span class="chart-title">{{ title }}</span>
        <span v-if="metadata.name" class="chart-tag">{{ metadata.name }}</span>
      </div>

      <div class="header-readout">
        <span v-if="currentValue !== null" class="readout-val">
          {{ currentValue.toFixed(1) }}
          <span class="readout-unit">{{ activeUnit }}</span>
        </span>
        <span v-else class="readout-empty">--</span>

        <span v-if="isLoading" class="sync-indicator">Syncing...</span>
      </div>
    </div>

    <!-- Canvas Chart Container -->
    <div ref="canvasWrapperRef" class="chart-canvas-wrapper">
      <canvas ref="canvasRef"></canvas>

      <!-- Empty state when no data -->
      <div v-if="chartPoints.length === 0" class="empty-overlay">
        <span v-if="!dataPoint">Select a Data Point in Properties</span>
        <span v-else>No historical telemetry available</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.trend-chart-card {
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
  margin: -10px -14px 6px -14px;
  padding: 8px 14px 6px;
  border-bottom: 1px solid transparent;
  flex-shrink: 0;
  transition: background-color 0.2s ease, border-color 0.2s ease;
}

.chart-header.is-warning {
  background: rgba(245, 158, 11, 0.2);
  border-bottom-color: rgba(245, 158, 11, 0.5);
}

.chart-header.is-warning .chart-title,
.chart-header.is-warning .readout-val {
  color: #fbbf24;
}

:global([data-canvas-theme="cleanroom-light"]) .chart-header.is-warning .chart-title,
:global([data-canvas-theme="cleanroom-light"]) .chart-header.is-warning .readout-val {
  color: #b45309;
}

.chart-header.is-critical {
  background: rgba(239, 68, 68, 0.22);
  border-bottom-color: rgba(239, 68, 68, 0.55);
}

.chart-header.is-critical .chart-title,
.chart-header.is-critical .readout-val {
  color: #f87171;
}

:global([data-canvas-theme="cleanroom-light"]) .chart-header.is-critical .chart-title,
:global([data-canvas-theme="cleanroom-light"]) .chart-header.is-critical .readout-val {
  color: #dc2626;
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
  gap: 6px;
  flex-shrink: 0;
}

.readout-val {
  font-size: 18px;
  font-weight: 700;
  color: var(--canvas-theme-text, #f4f4f5);
}

.readout-unit {
  font-size: 11px;
  font-weight: 500;
  color: var(--canvas-theme-text-muted, #a1a1aa);
  margin-left: 2px;
}

.readout-empty {
  font-size: 14px;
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
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}
</style>

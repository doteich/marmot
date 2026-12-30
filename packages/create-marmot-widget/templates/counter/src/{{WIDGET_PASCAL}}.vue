<script setup lang="ts">
import { computed, ref, watch, type Component } from 'vue'

/**
 * Trend Counter
 *
 * Shows the latest live value plus a directional Onyx trend icon derived from
 * the last `windowSize` distinct samples. The trend compares the newest sample
 * against the oldest sample still inside the window:
 *
 *   delta >  flatThreshold  → iconArrowSmallUpRight   (up)
 *   delta < -flatThreshold  → iconArrowSmallDownRight (down)
 *   otherwise               → iconArrowSmallRight     (flat)
 *
 * OnyxIcon and the three icon SVGs are resolved from `window.__MARMOT_SDK__`
 * so zero design-system code is bundled into `dist/bundle.js`.
 */
const sdk = typeof window !== 'undefined' ? window.__MARMOT_SDK__ : undefined
const OnyxIcon = sdk?.onyx?.OnyxIcon as Component | undefined
const upIcon = sdk?.icons?.iconArrowSmallUpRight as string | undefined
const downIcon = sdk?.icons?.iconArrowSmallDownRight as string | undefined
const flatIcon = sdk?.icons?.iconArrowSmallRight as string | undefined

const props = withDefaults(
  defineProps<{
    /** Small caption shown above the value */
    label?: string
    /** Unit suffix rendered after the value (e.g. "pcs/min", "°C") */
    unit?: string
    /** Number of decimal places for the readout */
    precision?: number
    /** Static fallback value used when no dataPoint is bound */
    value?: number
    /** Telemetry key whose live value feeds this widget */
    dataPoint?: string
    /** Number of recent distinct samples used to compute the trend */
    windowSize?: number
    /** Deltas smaller than this are treated as "flat" */
    flatThreshold?: number
    /** Show the numeric delta next to the trend icon */
    showDelta?: boolean
    /** Trend color when the value is rising */
    upColor?: string
    /** Trend color when the value is falling */
    downColor?: string
    /** Trend color when the value is stable */
    flatColor?: string
    /** Custom background fill; empty string falls back to frosted glass */
    backgroundColor?: string
    /** Live telemetry map injected by the Marmot host: { [dataPointId]: value } */
    telemetryValues?: Record<string, unknown>
  }>(),
  {
    label: 'Counter',
    unit: '',
    precision: 1,
    value: 0,
    dataPoint: '',
    windowSize: 5,
    flatThreshold: 0.001,
    showDelta: true,
    upColor: '#10b981',
    downColor: '#ef4444',
    flatColor: '#f59e0b',
    backgroundColor: '',
    telemetryValues: () => ({}),
  },
)

const isBound = computed(() => Boolean(props.dataPoint))

/** Parse live numeric value using the host SDK helper when available. */
const parsedLive = computed<number>(() => {
  if (!isBound.value) return Number.NaN
  const helpers = window.__MARMOT_SDK__?.telemetry
  if (helpers) {
    return helpers.getNumber(props.telemetryValues, props.dataPoint, Number.NaN)
  }
  const raw = props.telemetryValues?.[props.dataPoint]
  if (raw === undefined || raw === null) return Number.NaN
  const parsed = typeof raw === 'number' ? raw : parseFloat(String(raw))
  return Number.isFinite(parsed) ? parsed : Number.NaN
})

const hasSignal = computed<boolean>(() => {
  if (!isBound.value) return true
  const raw = props.telemetryValues?.[props.dataPoint]
  return raw !== undefined && raw !== null && Number.isFinite(parsedLive.value)
})

/** Resolve the newest numeric sample from live telemetry, or null if no signal. */
const currentValue = computed<number | null>(() => {
  if (isBound.value) {
    return hasSignal.value ? parsedLive.value : null
  }
  const fallback = typeof props.value === 'number' ? props.value : parseFloat(String(props.value))
  return Number.isFinite(fallback) ? fallback : 0
})

const effectiveWindow = computed(() => {
  const n = Number(props.windowSize)
  return Number.isFinite(n) && n >= 2 ? Math.floor(n) : 5
})

const decimalPlaces = computed(() => {
  const n = Number(props.precision)
  return Number.isFinite(n) && n > 0 ? Math.floor(n) : 0
})

/** Sliding window of the most recent distinct samples (newest last). */
const history = ref<number[]>([])

/** Seed the window with copies of `value` so the widget starts "flat". */
function seedWindow(value: number) {
  history.value = Array.from({ length: effectiveWindow.value }, () => value)
}

watch(
  currentValue,
  (next) => {
    if (next === null) return
    if (history.value.length === 0) {
      seedWindow(next)
      return
    }
    if (history.value[history.value.length - 1] === next) return
    history.value = [...history.value, next].slice(-effectiveWindow.value)
  },
  { immediate: true },
)

// Re-baseline the trend when the bound data point changes, so samples from the
// previous data point never leak into the new window. Declared after the
// currentValue watcher so it wins during the same flush.
watch(
  () => props.dataPoint,
  () => {
    history.value = []
    if (currentValue.value !== null) {
      seedWindow(currentValue.value)
    }
  },
)

const delta = computed<number>(() => {
  const h = history.value
  if (h.length < 2) return 0
  const newest = h[h.length - 1] ?? 0
  const oldest = h[0] ?? 0
  return newest - oldest
})

type Trend = 'up' | 'down' | 'flat'

const trend = computed<Trend>(() => {
  const threshold = Number(props.flatThreshold) || 0
  if (Math.abs(delta.value) < threshold) return 'flat'
  return delta.value > 0 ? 'up' : 'down'
})

const trendLabel = computed(() => {
  if (trend.value === 'up') return 'Rising'
  if (trend.value === 'down') return 'Falling'
  return 'Stable'
})

const trendIcon = computed<string | undefined>(() => {
  if (trend.value === 'up') return upIcon
  if (trend.value === 'down') return downIcon
  return flatIcon
})

const trendColor = computed(() => {
  if (trend.value === 'up') return props.upColor
  if (trend.value === 'down') return props.downColor
  return props.flatColor
})

const formattedValue = computed(() => {
  if (currentValue.value === null) return '--'
  return currentValue.value.toFixed(decimalPlaces.value)
})

const formattedDelta = computed(() => {
  const magnitude = Math.abs(delta.value).toFixed(decimalPlaces.value)
  if (delta.value > 0) return `+${magnitude}`
  if (delta.value < 0) return `-${magnitude}`
  return magnitude
})
</script>

<template>
  <div
    class="widget-card counter-widget"
    :class="props.backgroundColor === '' ? 'widget-glass' : ''"
    :style="{ background: props.backgroundColor }"
  >
    <span v-if="label" class="counter-label">{{ label }}</span>

    <div class="counter-body">
      <span class="counter-value" :class="{ 'is-empty': !hasSignal }">{{ formattedValue }}</span>
      <span v-if="unit && hasSignal" class="counter-unit">{{ unit }}</span>
    </div>

    <div v-if="hasSignal" class="counter-trend" :style="{ color: trendColor }" :title="trendLabel">
      <component
        v-if="OnyxIcon && trendIcon"
        :is="OnyxIcon"
        :icon="trendIcon"
        class="trend-icon"
        :aria-label="trendLabel"
      />
      <span v-if="showDelta" class="trend-delta">{{ formattedDelta }}</span>
    </div>
    <span v-else class="no-signal-label">NO SIGNAL</span>
  </div>
</template>

<style scoped>
.counter-widget {
  container-type: size;
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: clamp(2px, 3cqmin, 8px);
  padding: clamp(6px, 6cqmin, 16px);
  box-sizing: border-box;
  overflow: hidden;
  user-select: none;
  text-align: center;
}

.counter-label {
  font-size: clamp(10px, 8cqmin, 18px);
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  opacity: 0.72;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
}

.counter-body {
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: clamp(3px, 2.5cqmin, 8px);
}

.counter-value {
  font-size: clamp(20px, 24cqmin, 64px);
  font-weight: 700;
  line-height: 1;
  font-variant-numeric: tabular-nums;
}

.counter-value.is-empty {
  opacity: 0.5;
}

.counter-unit {
  font-size: clamp(11px, 9cqmin, 24px);
  font-weight: 600;
  opacity: 0.65;
}

.counter-trend {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: clamp(3px, 2.5cqmin, 8px);
  font-size: clamp(11px, 9cqmin, 24px);
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}

.trend-icon {
  --icon-size: clamp(16px, 14cqmin, 40px);
  flex-shrink: 0;
}

.trend-delta {
  opacity: 0.92;
  line-height: 1;
}

.no-signal-label {
  font-size: clamp(9px, 6.5cqmin, 14px);
  font-weight: 700;
  letter-spacing: 0.05em;
  color: #f87171;
  opacity: 0.9;
}
</style>

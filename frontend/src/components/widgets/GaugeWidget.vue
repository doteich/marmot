<script lang="ts">
export { default as GaugeConfig } from './GaugeConfig.vue'
</script>

<script setup lang="ts">
import { computed } from 'vue'
import { getTelemetryNumber } from '@/composables/useTelemetryHelpers'

const props = withDefaults(
  defineProps<{
    title?: string
    min?: number
    max?: number
    unit?: string
    value?: number
    dataPoint?: string
    decimals?: number
    thresholdType?: 'high-alarm' | 'low-alarm'
    warnThreshold?: number
    alarmThreshold?: number
    normalColor?: string
    warnColor?: string
    alarmColor?: string
    backgroundColor?: string
    borderColor?: string
    telemetryValues?: Record<string, unknown>
  }>(),
  {
    title: 'Pressure / Temp',
    min: 0,
    max: 100,
    unit: '°C',
    value: 65,
    dataPoint: '',
    decimals: 1,
    thresholdType: 'high-alarm',
    warnThreshold: undefined,
    alarmThreshold: undefined,
    normalColor: '#22c55e',
    warnColor: '#f59e0b',
    alarmColor: '#ef4444',
    backgroundColor: '',
    borderColor: '',
    telemetryValues: () => ({}),
  }
)

const RADIUS = 40
const CIRCUMFERENCE = 2 * Math.PI * RADIUS
// 270-degree sweep (0.75 of full circle)
const ARC_LENGTH = CIRCUMFERENCE * 0.75
const DASH_ARRAY = `${ARC_LENGTH.toFixed(3)} ${CIRCUMFERENCE.toFixed(3)}`

const isBound = computed(() => Boolean(props.dataPoint))

const currentValue = computed<number | null>(() => {
  if (isBound.value) {
    const parsed = getTelemetryNumber(props.telemetryValues, props.dataPoint, Number.NaN)
    return Number.isFinite(parsed) ? parsed : null
  }
  return Number.isFinite(props.value) ? props.value : 0
})

const hasSignal = computed(() => currentValue.value !== null)

const safeDecimals = computed(() => {
  const d = Math.round(Number(props.decimals))
  if (!Number.isFinite(d)) return 1
  return Math.max(0, Math.min(3, d))
})

const formattedValue = computed(() => {
  if (currentValue.value === null) return '--'
  return currentValue.value.toFixed(safeDecimals.value)
})

const valueFontSize = computed(() => {
  const len = formattedValue.value.length
  if (len >= 7) return 15
  if (len >= 5) return 18
  return 21
})

const percentage = computed(() => {
  if (currentValue.value === null) return 0
  const range = props.max - props.min
  if (!Number.isFinite(range) || range === 0) return 0
  return Math.max(0, Math.min(100, ((currentValue.value - props.min) / range) * 100))
})

const activeDashOffset = computed(() => {
  return ARC_LENGTH * (1 - percentage.value / 100)
})

const activeColor = computed(() => {
  if (currentValue.value === null) return 'var(--canvas-theme-text-muted, #64748b)'
  const range = props.max - props.min
  const isLow = props.thresholdType === 'low-alarm'

  const effectiveWarn =
    props.warnThreshold !== undefined && Number.isFinite(props.warnThreshold)
      ? props.warnThreshold
      : isLow
        ? props.min + range * 0.4
        : props.min + range * 0.6

  const effectiveAlarm =
    props.alarmThreshold !== undefined && Number.isFinite(props.alarmThreshold)
      ? props.alarmThreshold
      : isLow
        ? props.min + range * 0.2
        : props.min + range * 0.8

  if (isLow) {
    if (currentValue.value <= effectiveAlarm) return props.alarmColor
    if (currentValue.value <= effectiveWarn) return props.warnColor
    return props.normalColor
  }

  if (currentValue.value >= effectiveAlarm) return props.alarmColor
  if (currentValue.value >= effectiveWarn) return props.warnColor
  return props.normalColor
})
</script>

<template>
  <div
    class="gauge-card widget-card"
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
    <div v-if="title" class="gauge-title">{{ title }}</div>

    <div class="gauge-content">
      <svg viewBox="0 0 100 94" preserveAspectRatio="xMidYMid meet" class="gauge-svg">
        <!-- Background 270° Arc -->
        <circle
          cx="50"
          cy="50"
          :r="RADIUS"
          fill="none"
          stroke="var(--canvas-theme-border-strong, #3f3f46)"
          stroke-width="8"
          :stroke-dasharray="DASH_ARRAY"
          stroke-dashoffset="0"
          transform="rotate(135 50 50)"
          stroke-linecap="round"
        />
        <!-- Active Value Arc -->
        <circle
          v-if="hasSignal && percentage > 0"
          cx="50"
          cy="50"
          :r="RADIUS"
          fill="none"
          :stroke="activeColor"
          stroke-width="8"
          :stroke-dasharray="DASH_ARRAY"
          :stroke-dashoffset="activeDashOffset"
          transform="rotate(135 50 50)"
          stroke-linecap="round"
          class="gauge-progress"
        />
        <!-- Centered Readout inside SVG coordinate space for crisp scaling -->
        <text
          x="50"
          y="51"
          text-anchor="middle"
          dominant-baseline="central"
          class="gauge-svg-val"
          :font-size="valueFontSize"
          :fill="hasSignal ? 'var(--canvas-theme-text, #f4f4f5)' : 'var(--canvas-theme-text-muted, #94a3b8)'"
        >
          {{ formattedValue }}
        </text>
        <text
          v-if="unit"
          x="50"
          y="67"
          text-anchor="middle"
          dominant-baseline="central"
          class="gauge-svg-unit"
        >
          {{ unit }}
        </text>
      </svg>
    </div>

    <div class="gauge-limits">
      <span>{{ min }}</span>
      <span v-if="!hasSignal" class="no-signal-tag">NO SIGNAL</span>
      <span>{{ max }}</span>
    </div>
  </div>
</template>

<style scoped>
.gauge-card {
  container-type: size;
  width: 100%;
  height: 100%;
  border-radius: 8px;
  border-width: 1px;
  border-style: solid;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: space-between;
  padding: clamp(6px, 5cqmin, 16px);
  box-sizing: border-box;
  overflow: hidden;
  color: var(--canvas-theme-text, #f4f4f5);
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.gauge-title {
  font-size: clamp(9px, 7cqmin, 18px);
  font-weight: 600;
  color: var(--canvas-theme-text-muted, #a1a1aa);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  text-align: center;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 100%;
  flex-shrink: 0;
}

.gauge-content {
  flex: 1;
  width: 100%;
  min-height: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.gauge-svg {
  width: 100%;
  height: 100%;
  max-width: 100%;
  max-height: 100%;
}

.gauge-progress {
  transition: stroke-dashoffset 0.4s ease, stroke 0.3s ease;
}

.gauge-svg-val {
  font-weight: 700;
  font-family: inherit;
}

.gauge-svg-unit {
  font-size: 9px;
  fill: var(--canvas-theme-text-muted, #a1a1aa);
  font-family: inherit;
}

.gauge-limits {
  width: 82%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: clamp(9px, 5.5cqmin, 14px);
  color: var(--canvas-theme-text-muted, #a1a1aa);
  flex-shrink: 0;
}

.no-signal-tag {
  font-size: clamp(8px, 4.5cqmin, 11px);
  font-weight: 700;
  letter-spacing: 0.04em;
  color: #f87171;
  white-space: nowrap;
}
</style>

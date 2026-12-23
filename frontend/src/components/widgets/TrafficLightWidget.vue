<script lang="ts">
export { default as TrafficLightConfig } from './TrafficLightConfig.vue'
</script>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    title?: string
    dataPoint?: string
    orientation?: 'vertical' | 'horizontal'
    showLabels?: boolean
    redLabel?: string
    yellowLabel?: string
    greenLabel?: string
    ruleMode?: 'discrete' | 'threshold'
    runValues?: string
    warnValues?: string
    alarmValues?: string
    defaultState?: 'off' | 'green' | 'yellow' | 'red'
    thresholdType?: 'high-alarm' | 'low-alarm'
    redThreshold?: number
    yellowThreshold?: number
    activeState?: 'red' | 'yellow' | 'green' | 'off'
    backgroundColor?: string
    borderColor?: string
    telemetryValues?: Record<string, unknown>
  }>(),
  {
    title: 'Machine Status',
    dataPoint: '',
    orientation: 'vertical',
    showLabels: true,
    redLabel: 'ALARM',
    yellowLabel: 'WARN',
    greenLabel: 'RUN',
    ruleMode: 'discrete',
    runValues: '1, true, run, running, auto, ok, good',
    warnValues: '2, warn, warning, idle, manual',
    alarmValues: '0, false, 3, fault, stopped, alarm, error',
    defaultState: 'off',
    thresholdType: 'high-alarm',
    redThreshold: 80,
    yellowThreshold: 50,
    activeState: 'green',
    backgroundColor: '',
    borderColor: '',
    telemetryValues: () => ({}),
  }
)

const isBound = computed(() => Boolean(props.dataPoint))

const hasLiveValue = computed(() => {
  if (!isBound.value || !props.telemetryValues) return false
  if (!(props.dataPoint in props.telemetryValues)) return false
  const raw = props.telemetryValues[props.dataPoint]
  return raw !== undefined && raw !== null
})

/**
 * Match a raw telemetry value against a comma-separated token list.
 * Checks both normalized lowercase string equality and numeric equivalence
 * so `1.0` matches `'1'`.
 */
function matchesList(raw: unknown, listStr: string): boolean {
  if (!listStr) return false
  const valStr = String(raw).toLowerCase().trim()
  const valNum = Number(valStr)
  const valIsNum = valStr !== '' && Number.isFinite(valNum)

  const tokens = listStr
    .split(',')
    .map((t) => t.trim().toLowerCase())
    .filter((t) => t.length > 0)

  for (const token of tokens) {
    if (token === valStr) return true
    if (valIsNum) {
      const tokenNum = Number(token)
      if (Number.isFinite(tokenNum) && tokenNum === valNum) return true
    }
  }
  return false
}

const resolvedState = computed<'red' | 'yellow' | 'green' | 'off'>(() => {
  // Manual preview mode only applies when NO dataPoint is bound.
  if (!isBound.value) {
    return props.activeState || 'green'
  }

  // Never show a false green when a bound tag has not reported yet.
  if (!hasLiveValue.value) {
    return props.defaultState || 'off'
  }

  const raw = props.telemetryValues[props.dataPoint]

  // Threshold / Range Rule Mode
  if (props.ruleMode === 'threshold') {
    const num = Number(raw)
    if (!Number.isFinite(num)) return props.defaultState || 'off'

    if (props.thresholdType === 'low-alarm') {
      if (num <= (props.redThreshold ?? 20)) return 'red'
      if (num <= (props.yellowThreshold ?? 50)) return 'yellow'
      return 'green'
    }
    if (num >= (props.redThreshold ?? 80)) return 'red'
    if (num >= (props.yellowThreshold ?? 50)) return 'yellow'
    return 'green'
  }

  // Discrete Value Matching Mode
  if (matchesList(raw, props.alarmValues)) return 'red'
  if (matchesList(raw, props.warnValues)) return 'yellow'
  if (matchesList(raw, props.runValues)) return 'green'

  return props.defaultState || 'off'
})

const lights = computed(() => [
  {
    id: 'red',
    name: props.redLabel || 'ALARM',
    onColor: '#ef4444',
    offColor: '#3b1216',
    glow: 'rgba(239, 68, 68, 0.75)',
  },
  {
    id: 'yellow',
    name: props.yellowLabel || 'WARN',
    onColor: '#f59e0b',
    offColor: '#3b250b',
    glow: 'rgba(245, 158, 11, 0.75)',
  },
  {
    id: 'green',
    name: props.greenLabel || 'RUN',
    onColor: '#10b981',
    offColor: '#0b3826',
    glow: 'rgba(16, 185, 129, 0.75)',
  },
])
</script>

<template>
  <div
    class="traffic-light-card widget-card"
    :class="[
      orientation,
      {
        'widget-solid': backgroundColor === 'solid',
        'widget-glass': !backgroundColor || backgroundColor === 'glass' || backgroundColor === 'transparent',
      },
    ]"
    :style="{
      background: (backgroundColor && !['glass', 'solid', 'transparent'].includes(backgroundColor))
        ? backgroundColor
        : undefined,
      borderColor: borderColor || undefined,
    }"
  >
    <div v-if="title" class="light-title">{{ title }}</div>

    <div class="signal-housing" :class="[orientation, { 'has-labels': showLabels }]">
      <div
        v-for="light in lights"
        :key="light.id"
        class="bulb-slot"
        :class="[orientation]"
      >
        <div
          class="bulb"
          :class="{
            active: resolvedState === light.id,
            [light.id]: true,
          }"
          :style="{
            backgroundColor: resolvedState === light.id ? light.onColor : light.offColor,
            boxShadow:
              resolvedState === light.id
                ? `0 0 18px ${light.glow}, inset 0 0 8px rgba(255, 255, 255, 0.6)`
                : 'inset 0 2px 4px rgba(0, 0, 0, 0.6)',
          }"
        >
          <div class="bulb-reflection"></div>
        </div>

        <span
          v-if="showLabels"
          class="bulb-label"
          :class="{ 'is-active': resolvedState === light.id }"
        >
          {{ light.name }}
        </span>
      </div>
    </div>

    <div v-if="isBound && !hasLiveValue" class="no-signal-pill">NO SIGNAL</div>
  </div>
</template>

<style scoped>
.traffic-light-card {
  container-type: size;
  width: 100%;
  height: 100%;
  border-radius: 8px;
  border-width: 1px;
  border-style: solid;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  padding: 6px;
  box-sizing: border-box;
  color: var(--canvas-theme-text, #f4f4f5);
  user-select: none;
  overflow: hidden;
  transition: background-color 0.15s ease, border-color 0.15s ease;
}

.light-title {
  font-size: clamp(13px, 10cqmin, 28px);
  font-weight: 700;
  line-height: 1.2;
  padding: 2px 4px;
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

.signal-housing {
  container-type: size;
  flex: 1;
  width: 100%;
  background: #090d16;
  border: 2px solid var(--app-border);
  box-shadow: inset 0 2px 6px rgba(0, 0, 0, 0.7), 0 2px 6px rgba(0, 0, 0, 0.3);
  border-radius: 10px;
  padding: clamp(4px, 3cqmin, 10px);
  display: flex;
  align-items: center;
  justify-content: space-evenly;
  gap: clamp(4px, 3cqmin, 10px);
  box-sizing: border-box;
  max-width: 100%;
  max-height: 100%;
  min-height: 0;
  min-width: 0;
}

.signal-housing.vertical {
  flex-direction: column;
}

.signal-housing.horizontal {
  flex-direction: row;
}

.bulb-slot {
  display: flex;
  align-items: center;
  justify-content: center;
  max-width: 100%;
  min-width: 0;
}

.bulb-slot.vertical {
  gap: clamp(6px, 5cqw, 16px);
}

.bulb-slot.horizontal {
  flex-direction: column;
  gap: clamp(3px, 4cqh, 10px);
}

.bulb {
  min-width: 14px;
  min-height: 14px;
  border-radius: 50%;
  position: relative;
  border: 2px solid #334155;
  transition: all 0.25s ease;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.signal-housing.vertical .bulb {
  width: min(28cqh, 82cqw);
  height: min(28cqh, 82cqw);
}

.signal-housing.vertical.has-labels .bulb {
  width: min(28cqh, 46cqw);
  height: min(28cqh, 46cqw);
}

.signal-housing.horizontal .bulb {
  width: min(28cqw, 82cqh);
  height: min(28cqw, 82cqh);
}

.signal-housing.horizontal.has-labels .bulb {
  width: min(28cqw, 58cqh);
  height: min(28cqw, 58cqh);
}

.bulb.active {
  border-color: #f8fafc;
}

.bulb-reflection {
  width: 36%;
  height: 36%;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 255, 255, 0.6) 0%, rgba(255, 255, 255, 0) 70%);
  position: absolute;
  top: 10%;
  left: 18%;
  pointer-events: none;
}

.bulb-label {
  font-weight: 700;
  color: #64748b;
  letter-spacing: 0.05em;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.bulb-slot.vertical .bulb-label {
  font-size: clamp(10px, min(9cqh, 13cqw), 28px);
  min-width: 5.5ch;
  text-align: left;
}

.bulb-slot.horizontal .bulb-label {
  font-size: clamp(9px, min(16cqh, 7cqw), 24px);
  text-align: center;
  max-width: 100%;
}

.bulb-label.is-active {
  color: var(--app-text);
}

.no-signal-pill {
  font-size: clamp(10px, 6cqmin, 15px);
  font-weight: 700;
  letter-spacing: 0.05em;
  color: #f87171;
  background: rgba(239, 68, 68, 0.14);
  border: 1px solid rgba(239, 68, 68, 0.35);
  border-radius: 9999px;
  padding: 2px 8px;
  white-space: nowrap;
  flex-shrink: 0;
}
</style>

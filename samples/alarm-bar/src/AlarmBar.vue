<script setup lang="ts">
import { computed } from 'vue'
import type { Component } from 'vue'

const sdk = window.__MARMOT_SDK__

/** OnyxIcon component + warning SVG, both resolved from the host bridge. */
const OnyxIcon = sdk?.onyx?.OnyxIcon as Component | undefined
const warningIcon = sdk?.icons?.iconTriangleWarning as string | undefined
const notConnectedIcon = sdk?.icons?.iconLinkUnlink as string | undefined
const okIcon = sdk?.icons?.iconCircleCheck as string | undefined

const props = withDefaults(
  defineProps<{
    label?: string
    value?: number
    noAlarmValue?: number
    dataPoint?: string
    alarmColor?: string
    noAlarmColor?: string
    alarmText?: string,
    noAlarmText?: string,
    notConnectedText?: string,
    defaultbackgroundColor?: string
    telemetryValues?: Record<string, unknown>
  }>(),
  {
    label: 'Machine',
    value: 0,
    noAlarmValue: 0,
    alarmColor: '#ef4444',
    noAlarmColor: '#36966c',
    alarmText: 'Alarm Triggered',
    noAlarmText: 'Running',
    notConnectedText: 'Not Connected',
    dataPoint: '',
    defaultbackgroundColor: '',
    telemetryValues: () => ({}),
  },
)

/** Is there a live value for the bound data point? */
const hasValue = computed<boolean>(() => {
  // Manual / test mode (no data point bound) → the manual `value` prop applies.
  if (!props.dataPoint) return true
  return props.telemetryValues?.[props.dataPoint] !== undefined
})

const currentValue = computed<number>(() => {
  const fallback = props.value ?? 0
  const helpers = window.__MARMOT_SDK__?.telemetry
  return helpers ? helpers.getNumber(props.telemetryValues, props.dataPoint, fallback) : fallback
})

type AlarmDisplay = 'notConnected' | 'alarm' | 'noAlarm'

const display = computed<AlarmDisplay>(() => {
  if (!hasValue.value) return 'notConnected'
  return currentValue.value !== props.noAlarmValue ? 'alarm' : 'noAlarm'
})

const shownText = computed(() => {
  if (display.value === 'notConnected') return props.notConnectedText
  return display.value === 'alarm' ? props.alarmText : props.noAlarmText
})

const shownIcon = computed(() => {
  if (display.value === 'notConnected') return notConnectedIcon ?? ''
  return (display.value === 'alarm' ? warningIcon : okIcon) ?? ''
})

const shownBackground = computed(() => {
  if (display.value === 'notConnected') return props.defaultbackgroundColor
  return display.value === 'alarm' ? props.alarmColor : props.noAlarmColor
})
</script>

<template>
  <div class="widget-card alarm-bar-widget" :class="shownBackground === '' ? 'widget-glass' : ''"
    :style="{ background: shownBackground }">


    <div class="alarm-bar-icon-container">
      <component v-if="OnyxIcon" :is="OnyxIcon" :icon="shownIcon" />
    </div>
    <div class="alarm-bar-body">
      <span v-if="label" class="counter-label">{{ label }}</span>
      <div class="alarm-bar-value-container">
        <span>{{ shownText }}</span>
      </div>
    </div>

  </div>
</template>

<style scoped>
.alarm-bar-widget {
  border-radius: 4px;
  width: 100%;
  height: 100%;
  display: flex;
  gap: 4px;
  padding: 4px;
  box-sizing: border-box;
  overflow: hidden;
  user-select: none;
  text-align: center;

}


.alarm-bar-body {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: flex-start;
  gap: 4px;
  width: 100%;
  height: 100%;
}

.alarm-bar-icon-container {
  width: 20%;
  min-height: 100%;
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(0, 0, 0, 0.40);
}

.alarm-bar-value-container {
  font-size: 1.5rem;
  display: flex;
  justify-content: center;
  height: 100%;
  width: 100%;
}
</style>

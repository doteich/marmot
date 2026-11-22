<script setup lang="ts">
import { ref } from 'vue'
import Widget from './StatsCard.vue'
import WidgetConfig from './StatsCardConfig.vue'

/**
 * Local development workbench.
 *
 * Renders the widget on a themed artboard next to its property inspector, and
 * simulates the dashboard's **time-range selector** — the same control the
 * Marmot designer header exposes. Changing it here drives the widget exactly
 * like the real `Time` pill in the designer.
 *
 * This file is dev-only; the production bundle entry is `src/index.ts`.
 */

type CanvasTheme = 'industrial-dark' | 'cleanroom-light'
const activeTheme = ref<CanvasTheme>('industrial-dark')

const timeRanges = ['15m', '1h', '8h', '24h', '7d']
const dashboardRange = ref('1h')

function setDashboardRange(range: string) {
  dashboardRange.value = range
  // Drive the mock bridge so widgets following the dashboard range re-fetch.
  window.__MARMOT_DEV__?.setTimeRange(range)
}

const defaultProps: Record<string, unknown> = {
  label: '',
  dataPoint: '',
  unit: '',
  precision: 1,
  timeRange: '',
  backgroundColor: '',
}

const component = ref({
  id: 'stats-card-1',
  props: { ...defaultProps },
})

function handleUpdate(updatedProps: Record<string, unknown>) {
  Object.assign(component.value.props, updatedProps)
}

/** Mimics the `dataPoints` / `groupedDataPoints` the host passes to inspectors. */
const mockDataPoints = [
  {
    dataPointId: 'ns=2;s=Extruder1.Temperature',
    dataPointName: 'Extruder Temperature',
    machineId: 'Extruder_1',
    dataType: 'float64',
    unit: '°C',
  },
  {
    dataPointId: 'ns=2;s=Conveyor1.Speed',
    dataPointName: 'Conveyor Speed',
    machineId: 'Conveyor_1',
    dataType: 'float64',
    unit: 'm/s',
  },
  {
    dataPointId: 'ns=2;s=Tank1.Level',
    dataPointName: 'Tank 1 Liquid Level',
    machineId: 'Storage_01',
    dataType: 'int32',
    unit: 'L',
  },
]
</script>

<template>
  <main class="workbench">
    <!-- Canvas stage -->
    <section class="canvas-stage" :data-canvas-theme="activeTheme">
      <div class="switcher-bar">
        <div class="theme-switcher">
          <span class="switcher-label">Canvas theme:</span>
          <button
            class="pill-btn"
            :class="{ active: activeTheme === 'industrial-dark' }"
            @click="activeTheme = 'industrial-dark'"
          >
            🌙 Industrial Dark
          </button>
          <button
            class="pill-btn"
            :class="{ active: activeTheme === 'cleanroom-light' }"
            @click="activeTheme = 'cleanroom-light'"
          >
            ☀️ Cleanroom Light
          </button>
        </div>

        <div class="theme-switcher">
          <span class="switcher-label">Dashboard time range:</span>
          <button
            v-for="range in timeRanges"
            :key="range"
            class="pill-btn"
            :class="{ active: dashboardRange === range }"
            @click="setDashboardRange(range)"
          >
            {{ range }}
          </button>
        </div>
      </div>

      <div class="artboard-box">
        <Widget v-bind="component.props" />
      </div>

      <p class="hint">
        Tip: clear the “Time Range” override in the inspector to see the widget follow this
        dashboard selector.
      </p>
    </section>

    <!-- Property inspector -->
    <aside class="inspector-sidebar">
      <div class="inspector-header">
        <span class="inspector-title">Properties</span>
        <span class="inspector-subtitle">Stats Card</span>
      </div>
      <div class="inspector-body">
        <WidgetConfig
          :component="component"
          :data-points="mockDataPoints"
          @update="handleUpdate"
        />
      </div>
    </aside>
  </main>
</template>

<style scoped>
.workbench {
  display: flex;
  width: 100vw;
  height: 100vh;
  overflow: hidden;
  box-sizing: border-box;
  font-family: inherit;
}

.canvas-stage {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  position: relative;
  gap: 20px;
  background-color: var(--canvas-bg);
  background-image: radial-gradient(var(--canvas-dots) 1px, transparent 1px);
  background-size: 24px 24px;
  transition: background-color 0.2s ease;
  padding: 40px;
}

.switcher-bar {
  position: absolute;
  top: 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
}

.theme-switcher {
  display: flex;
  align-items: center;
  gap: 8px;
  background: rgba(0, 0, 0, 0.4);
  backdrop-filter: blur(8px);
  padding: 4px 8px;
  border-radius: 20px;
  border: 1px solid rgba(255, 255, 255, 0.15);
}

.switcher-label {
  font-size: 11px;
  font-weight: 600;
  color: #94a3b8;
  padding-left: 6px;
}

.pill-btn {
  background: transparent;
  border: none;
  color: #94a3b8;
  padding: 4px 10px;
  border-radius: 14px;
  font-size: 11px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.15s ease;
}

.pill-btn:hover {
  color: #ffffff;
}

.pill-btn.active {
  background: #0284c7;
  color: #ffffff;
}

.artboard-box {
  width: 260px;
  height: 170px;
}

.hint {
  position: absolute;
  bottom: 18px;
  margin: 0;
  font-size: 11px;
  color: #94a3b8;
  text-align: center;
  max-width: 70%;
}

.inspector-sidebar {
  width: 320px;
  background: #18181b;
  border-left: 1px solid #27272a;
  display: flex;
  flex-direction: column;
  box-sizing: border-box;
}

.inspector-header {
  padding: 16px;
  border-bottom: 1px solid #27272a;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.inspector-title {
  font-size: 14px;
  font-weight: 700;
  color: #f4f4f5;
}

.inspector-subtitle {
  font-size: 12px;
  color: #0284c7;
  font-weight: 600;
}

.inspector-body {
  padding: 16px;
  overflow-y: auto;
  flex: 1;
}
</style>

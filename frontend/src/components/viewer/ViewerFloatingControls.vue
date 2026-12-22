<script setup lang="ts">
import { OnyxIcon } from 'sit-onyx'
import {
  iconDashboard,
  iconFullscreen,
  iconFullscreenExit,
  iconSync,
} from '@sit-onyx/icons'
import type { DashboardSummary } from '@/types/dashboard'

export type ScaleMode = 'fit' | 'actual' | 'fill'

defineProps<{
  visible: boolean
  dashboards: DashboardSummary[]
  currentDashboardId: string
  scaleMode: ScaleMode
  timeRange: string
  isHistoryLoading: boolean
  isFullscreen: boolean
}>()

const emit = defineEmits<{
  'select-dashboard': [id: string]
  'update:scaleMode': [mode: ScaleMode]
  'update:timeRange': [range: string]
  refresh: []
  'toggle-fullscreen': []
  'exit-kiosk': []
  'pin-change': [pinned: boolean]
}>()

const scaleOptions: { value: ScaleMode; label: string }[] = [
  { value: 'fit', label: 'Fit' },
  { value: 'actual', label: '100%' },
  { value: 'fill', label: 'Fill' },
]
</script>

<template>
  <div
    class="floating-controls"
    :class="{ 'is-visible': visible }"
    @mouseenter="emit('pin-change', true)"
    @mouseleave="emit('pin-change', false)"
    @focusin="emit('pin-change', true)"
    @focusout="emit('pin-change', false)"
  >
    <div v-if="dashboards.length > 0" class="control-group">
      <OnyxIcon :icon="iconDashboard" class="group-icon" />
      <select
        :value="currentDashboardId"
        class="control-select"
        title="Switch dashboard"
        @change="emit('select-dashboard', ($event.target as HTMLSelectElement).value)"
      >
        <option v-if="!dashboards.some((d) => d.id === currentDashboardId)" :value="currentDashboardId">
          Current
        </option>
        <option v-for="d in dashboards" :key="d.id" :value="d.id">
          {{ d.name }}
        </option>
      </select>
    </div>

    <span v-if="dashboards.length > 0" class="divider" />

    <div class="segmented" role="group" aria-label="Scale mode">
      <button
        v-for="opt in scaleOptions"
        :key="opt.value"
        type="button"
        class="seg-btn"
        :class="{ active: scaleMode === opt.value }"
        @click="emit('update:scaleMode', opt.value)"
      >
        {{ opt.label }}
      </button>
    </div>

    <span class="divider" />

    <div class="control-group">
      <select
        :value="timeRange"
        class="control-select"
        title="Historical telemetry window (session only)"
        @change="emit('update:timeRange', ($event.target as HTMLSelectElement).value)"
      >
        <option value="15m">15m</option>
        <option value="1h">1h</option>
        <option value="8h">8h</option>
        <option value="24h">24h</option>
        <option value="7d">7d</option>
      </select>
      <button
        type="button"
        class="icon-btn"
        :class="{ 'is-loading': isHistoryLoading }"
        :disabled="isHistoryLoading"
        title="Refresh historical data"
        @click="emit('refresh')"
      >
        <OnyxIcon :icon="iconSync" />
      </button>
    </div>

    <span class="divider" />

    <button
      type="button"
      class="icon-btn"
      :title="isFullscreen ? 'Exit fullscreen (F)' : 'Enter fullscreen (F)'"
      @click="emit('toggle-fullscreen')"
    >
      <OnyxIcon :icon="isFullscreen ? iconFullscreenExit : iconFullscreen" />
    </button>

    <button
      type="button"
      class="exit-btn"
      title="Show navigation bar"
      @click="emit('exit-kiosk')"
    >
      Exit Kiosk
    </button>
  </div>
</template>

<style scoped>
.floating-controls {
  position: fixed;
  bottom: 20px;
  left: 50%;
  transform: translate(-50%, 10px);
  z-index: 55;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 12px;
  border-radius: 9999px;
  background: rgba(15, 23, 42, 0.86);
  backdrop-filter: blur(12px);
  border: 1px solid rgba(255, 255, 255, 0.16);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.55);
  color: #f4f4f5;
  opacity: 0;
  pointer-events: none;
  transition:
    opacity 0.25s ease,
    transform 0.25s ease;
  max-width: calc(100vw - 24px);
}

.floating-controls.is-visible {
  opacity: 1;
  transform: translate(-50%, 0);
  pointer-events: auto;
}

.control-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.group-icon {
  font-size: 14px;
  color: #94a3b8;
  flex-shrink: 0;
}

.control-select {
  background: transparent;
  border: none;
  color: #f4f4f5;
  font-size: 12px;
  font-weight: 600;
  outline: none;
  cursor: pointer;
  font-family: inherit;
  max-width: 180px;
}

.control-select option {
  background: #18181b;
  color: #f4f4f5;
}

.divider {
  width: 1px;
  height: 18px;
  background: rgba(255, 255, 255, 0.14);
  flex-shrink: 0;
}

.segmented {
  display: inline-flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.06);
  border-radius: 9999px;
  padding: 2px;
  gap: 2px;
}

.seg-btn {
  border: none;
  background: transparent;
  color: #cbd5e1;
  font-size: 11px;
  font-weight: 600;
  padding: 4px 8px;
  border-radius: 9999px;
  cursor: pointer;
  font-family: inherit;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;
}

.seg-btn:hover {
  color: #fff;
}

.seg-btn.active {
  background: #0284c7;
  color: #fff;
}

.icon-btn {
  border: none;
  background: transparent;
  color: #e2e8f0;
  width: 26px;
  height: 26px;
  border-radius: 9999px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 15px;
  cursor: pointer;
}

.icon-btn:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.12);
}

.icon-btn:disabled {
  opacity: 0.55;
  cursor: default;
}

.icon-btn.is-loading {
  animation: floating-spin 1s linear infinite;
}

.exit-btn {
  border: 1px solid rgba(255, 255, 255, 0.22);
  background: rgba(255, 255, 255, 0.08);
  color: #f4f4f5;
  font-size: 11px;
  font-weight: 600;
  padding: 4px 10px;
  border-radius: 9999px;
  cursor: pointer;
  white-space: nowrap;
  font-family: inherit;
}

.exit-btn:hover {
  background: rgba(255, 255, 255, 0.16);
}

@keyframes floating-spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
</style>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, onErrorCaptured } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { OnyxIcon } from 'sit-onyx'
import { iconFullscreen, iconFullscreenExit, iconSync } from '@sit-onyx/icons'
import { getWidgetComponent } from '@/components/widgets/registry'
import ViewerConnectionBadge from '@/components/viewer/ViewerConnectionBadge.vue'
import ViewerFloatingControls, {
  type ScaleMode,
} from '@/components/viewer/ViewerFloatingControls.vue'
import { useTelemetry } from '@/composables/useTelemetry'
import { useConnectionHealth } from '@/composables/useConnectionHealth'
import { useTelemetryCoordinator } from '@/composables/useTelemetryCoordinator'
import { useDashboards, toDashboardConfig } from '@/composables/useDashboards'
import type { DashboardConfig, DashboardComponent } from '@/types/dashboard'

onErrorCaptured((err, _instance, info) => {
  console.error('[Marmot Viewer] Captured widget render error:', err, info)
  return false
})

const route = useRoute()
const router = useRouter()
const dashboard = ref<DashboardConfig | null>(null)
const loadError = ref<string | null>(null)
const viewportRef = ref<HTMLElement | null>(null)
const viewportSize = ref({ width: 0, height: 0 })
const isFullscreen = ref(false)
const controlsVisible = ref(false)
const isControlsPinned = ref(false)

const { telemetryState, connect, disconnect } = useTelemetry()
const { health: connectionHealth } = useConnectionHealth()
const { dashboards, fetchDashboards, getDashboard } = useDashboards()
const {
  timeRange,
  setTimeRange,
  refreshNow,
  isLoading: isHistoryLoading,
  configureAutoRefresh,
} = useTelemetryCoordinator()

const scaleOptions: { value: ScaleMode; label: string }[] = [
  { value: 'fit', label: 'Fit' },
  { value: 'actual', label: '100%' },
  { value: 'fill', label: 'Fill' },
]

function parseScaleMode(raw: unknown): ScaleMode {
  if (raw === 'actual' || raw === 'fill' || raw === 'fit') return raw
  return 'fit'
}

const scaleMode = ref<ScaleMode>(parseScaleMode(route.query.scale))

const isKiosk = computed(() => {
  if (!('kiosk' in route.query)) return false
  const val = route.query.kiosk
  return val !== 'false' && val !== '0'
})

const currentRouteId = computed(() => String(route.params.id || ''))

const designerLink = computed(() => {
  const id = dashboard.value?.id
  if (id && id !== 'demo' && id !== 'current') {
    return { path: '/designer', query: { dashboard: id } }
  }
  return '/designer'
})

const artboardScale = computed(() => {
  if (!dashboard.value) return 1
  if (scaleMode.value === 'actual') return 1
  const { width: vw, height: vh } = viewportSize.value
  if (vw <= 0 || vh <= 0 || dashboard.value.width <= 0 || dashboard.value.height <= 0) {
    return 1
  }
  const scaleX = vw / dashboard.value.width
  const scaleY = vh / dashboard.value.height
  return scaleMode.value === 'fill' ? Math.max(scaleX, scaleY) : Math.min(scaleX, scaleY)
})

const siteWsCache = new Map<string, string>()
let loadSeq = 0
let idleTimer: ReturnType<typeof setTimeout> | null = null

function clearIdleTimer() {
  if (idleTimer) {
    clearTimeout(idleTimer)
    idleTimer = null
  }
}

function scheduleHideControls() {
  clearIdleTimer()
  if (!isKiosk.value || isControlsPinned.value) return
  idleTimer = setTimeout(() => {
    controlsVisible.value = false
  }, 3000)
}

function handleUserActivity() {
  if (!isKiosk.value) return
  controlsVisible.value = true
  scheduleHideControls()
}

function handlePinChange(pinned: boolean) {
  isControlsPinned.value = pinned
  if (pinned) {
    clearIdleTimer()
    controlsVisible.value = true
  } else {
    scheduleHideControls()
  }
}

function setScaleMode(mode: ScaleMode) {
  scaleMode.value = mode
  const nextQuery = { ...route.query }
  if (mode === 'fit') {
    delete nextQuery.scale
  } else {
    nextQuery.scale = mode
  }
  void router.replace({ query: nextQuery })
}

function enterKiosk() {
  void router.replace({ query: { ...route.query, kiosk: 'true' } })
}

function exitKiosk() {
  const nextQuery = { ...route.query }
  delete nextQuery.kiosk
  clearIdleTimer()
  controlsVisible.value = false
  isControlsPinned.value = false
  void router.replace({ query: nextQuery })
}

function switchDashboard(id: string) {
  if (!id || id === currentRouteId.value) return
  void router.push({ path: `/viewer/${id}`, query: route.query })
}

async function toggleFullscreen() {
  try {
    if (document.fullscreenElement) {
      await document.exitFullscreen()
    } else {
      await document.documentElement.requestFullscreen()
    }
  } catch (err) {
    console.warn('[Marmot Viewer] Fullscreen toggle failed:', err)
  }
}

function handleFullscreenChange() {
  isFullscreen.value = Boolean(document.fullscreenElement)
}

function handleKeyDown(e: KeyboardEvent) {
  const target = e.target as HTMLElement | null
  if (target && (target.tagName === 'INPUT' || target.tagName === 'SELECT' || target.tagName === 'TEXTAREA')) {
    return
  }
  if (e.key.toLowerCase() === 'f' && !e.ctrlKey && !e.metaKey && !e.altKey) {
    e.preventDefault()
    void toggleFullscreen()
  }
}

watch(viewportRef, (el, _prev, onCleanup) => {
  if (!el) return
  const updateSize = () => {
    viewportSize.value = { width: el.clientWidth, height: el.clientHeight }
  }
  updateSize()
  const observer = new ResizeObserver(updateSize)
  observer.observe(el)
  onCleanup(() => {
    observer.disconnect()
  })
})

watch(
  () => route.query.scale,
  (q) => {
    scaleMode.value = parseScaleMode(q)
  },
)

watch(isKiosk, (kiosk) => {
  if (!kiosk) {
    clearIdleTimer()
    controlsVisible.value = false
    isControlsPinned.value = false
  } else {
    controlsVisible.value = true
    scheduleHideControls()
  }
})

function getComponentStyle(c: DashboardComponent) {
  return {
    left: `${c.x}px`,
    top: `${c.y}px`,
    width: `${c.width}px`,
    height: `${c.height}px`,
    transform: `rotate(${c.rotation}deg)`,
    zIndex: c.zIndex,
    position: 'absolute' as const,
  }
}

async function resolveSiteWsUrl(siteId?: string): Promise<string | undefined> {
  if (!siteId) return undefined
  if (siteWsCache.has(siteId)) return siteWsCache.get(siteId)
  try {
    const siteRes = await fetch(`/api/sites/${encodeURIComponent(siteId)}`)
    if (siteRes.ok) {
      const siteData = await siteRes.json()
      if (siteData?.wsUrl) {
        siteWsCache.set(siteId, siteData.wsUrl)
        return siteData.wsUrl
      }
    }
  } catch (e) {
    console.warn('Could not fetch site details for viewer', e)
  }
  return undefined
}

async function loadDashboardById(routeId: string) {
  const seq = ++loadSeq
  loadError.value = null
  let nextDashboard: DashboardConfig | null = null

  // Dashboards are stored in PostgreSQL — never in localStorage, so there is no
  // second source of truth to drift. A real id is fetched from the API; the
  // placeholder ids ('demo' / 'current' / none) use the built-in sample.
  if (routeId && routeId !== 'demo' && routeId !== 'current') {
    try {
      const full = await getDashboard(routeId)
      if (seq !== loadSeq) return
      nextDashboard = toDashboardConfig(full)
    } catch (e: unknown) {
      if (seq !== loadSeq) return
      console.warn(`[Marmot Viewer] Could not load dashboard '${routeId}'`, e)
      dashboard.value = null
      loadError.value = e instanceof Error ? e.message : String(e)
      configureAutoRefresh(0)
      return
    }
  }

  // Fallback to the built-in sample dashboard
  if (!nextDashboard) {
    const sampleSvg = await fetch('/sample.svg').then((r) => r.text()).catch(() => '')
    if (seq !== loadSeq) return
    nextDashboard = {
      id: routeId || 'demo',
      name: 'Production Line 1 - Live Monitor',
      siteId: 'factory-edge-01',
      theme: 'industrial-dark',
      width: 1920,
      height: 1080,
      backgroundColor: '#18181b',
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      components: [
        {
          id: 'machine-1',
          type: 'svg-machine',
          name: 'Main Line',
          x: 200,
          y: 150,
          width: 800,
          height: 500,
          rotation: 0,
          zIndex: 1,
          props: {
            svgContent: sampleSvg,
            bindings: [
              {
                elementId: 'wYcdrV7rxjeMivQmTptT-7',
                action: 'fill',
                dataPoint: 'ns=2;s=Packer1.Status',
                defaultColor: '#e2e8f0',
                colorRules: [
                  { value: 1, color: '#22c55e', label: 'Running' },
                  { value: 2, color: '#ef4444', label: 'Error' },
                ],
              },
              {
                elementId: 'wYcdrV7rxjeMivQmTptT-2',
                action: 'fill',
                dataPoint: 'ns=2;s=Conveyor1.Status',
                defaultColor: '#e2e8f0',
                colorRules: [
                  { value: 1, color: '#22c55e', label: 'Running' },
                ],
              },
            ],
          },
        },
        {
          id: 'gauge-1',
          type: 'gauge',
          name: 'Extruder Temp',
          x: 1050,
          y: 180,
          width: 260,
          height: 260,
          rotation: 0,
          zIndex: 2,
          props: {
            title: 'Extruder Temp',
            min: 0,
            max: 120,
            unit: '°C',
            value: 87.9,
            dataPoint: 'ns=2;s=Extruder1.Temperature',
          },
        },
      ],
    }
  }

  dashboard.value = nextDashboard

  // Historical widgets (stats-card, trend-chart, bar-chart) register themselves
  // with the shared coordinator when they mount. Give them the window the
  // dashboard was saved with and keep them refreshed — the viewer has no
  // "Test Mode" toggle, so historical polling is always on.
  setTimeRange(nextDashboard.timeRange || '1h')
  configureAutoRefresh(10)

  const targetWsUrl = await resolveSiteWsUrl(nextDashboard.siteId)
  if (seq !== loadSeq) return
  connect(targetWsUrl)
}

watch(
  currentRouteId,
  (id) => {
    void loadDashboardById(id)
  },
  { immediate: true },
)

onMounted(() => {
  void fetchDashboards().catch(() => {
    // Non-fatal: switcher simply falls back to displaying current title
  })
  isFullscreen.value = Boolean(document.fullscreenElement)
  document.addEventListener('fullscreenchange', handleFullscreenChange)
  window.addEventListener('keydown', handleKeyDown)
  if (isKiosk.value) {
    controlsVisible.value = true
    scheduleHideControls()
  }
})

onUnmounted(() => {
  // The coordinator and telemetry socket are module-level singletons — clean
  // them up when leaving the viewer.
  configureAutoRefresh(0)
  disconnect()
  clearIdleTimer()
  document.removeEventListener('fullscreenchange', handleFullscreenChange)
  window.removeEventListener('keydown', handleKeyDown)
})
</script>

<template>
  <div
    class="viewer-layout"
    @mousemove="handleUserActivity"
    @touchstart="handleUserActivity"
  >
    <div v-if="!isKiosk" class="viewer-top-bar">
      <div class="brand">
        <ViewerConnectionBadge variant="bar" :health="connectionHealth" />
        <select
          v-if="dashboards.length > 0"
          :value="currentRouteId"
          class="dashboard-switcher"
          title="Switch dashboard"
          @change="switchDashboard(($event.target as HTMLSelectElement).value)"
        >
          <option v-if="!dashboards.some((d) => d.id === currentRouteId)" :value="currentRouteId">
            {{ dashboard?.name || 'Marmot Viewer' }}
          </option>
          <option v-for="d in dashboards" :key="d.id" :value="d.id">
            {{ d.name }}
          </option>
        </select>
        <span v-else class="title">{{ dashboard?.name || 'Marmot Viewer' }}</span>
      </div>
      <div class="top-bar-actions">
        <div class="scale-segmented" role="group" aria-label="Scale mode">
          <button
            v-for="opt in scaleOptions"
            :key="opt.value"
            type="button"
            class="scale-btn"
            :class="{ active: scaleMode === opt.value }"
            @click="setScaleMode(opt.value)"
          >
            {{ opt.label }}
          </button>
        </div>

        <div class="toolbar-pill">
          <span class="pill-label">Time</span>
          <select
            :value="timeRange"
            class="pill-select"
            title="Historical telemetry window (session only — does not change the saved dashboard)"
            @change="setTimeRange(($event.target as HTMLSelectElement).value)"
          >
            <option value="15m">15m</option>
            <option value="1h">1h</option>
            <option value="8h">8h</option>
            <option value="24h">24h</option>
            <option value="7d">7d</option>
          </select>
          <button
            class="pill-action"
            :class="{ 'is-loading': isHistoryLoading }"
            title="Refresh historical data"
            :disabled="isHistoryLoading"
            @click="refreshNow"
          >
            <OnyxIcon :icon="iconSync" />
          </button>
        </div>

        <button
          type="button"
          class="bar-btn"
          :title="isFullscreen ? 'Exit fullscreen (F)' : 'Enter fullscreen (F)'"
          @click="toggleFullscreen"
        >
          <OnyxIcon :icon="isFullscreen ? iconFullscreenExit : iconFullscreen" />
        </button>
        <button
          type="button"
          class="bar-btn text-btn"
          title="Hide navigation bar (kiosk mode)"
          @click="enterKiosk"
        >
          Kiosk
        </button>
        <router-link to="/dashboards" class="edit-link">All Dashboards</router-link>
        <router-link :to="designerLink" class="edit-link">Open in Designer ↗</router-link>
      </div>
    </div>

    <ViewerConnectionBadge v-if="isKiosk" variant="kiosk" :health="connectionHealth" />

    <div v-if="loadError" class="viewer-error">
      <h2 class="error-title">Dashboard not found</h2>
      <p class="error-message">{{ loadError }}</p>
      <router-link to="/dashboards" class="edit-link">All Dashboards</router-link>
    </div>

    <div
      v-else-if="dashboard"
      ref="viewportRef"
      class="viewer-viewport"
      :class="{ 'is-scrollable': scaleMode === 'actual' }"
    >
      <div
        class="viewer-artboard"
        :data-canvas-theme="dashboard.theme || 'industrial-dark'"
        :style="{
          width: `${dashboard.width}px`,
          height: `${dashboard.height}px`,
          backgroundColor: dashboard.backgroundColor,
          transform: `scale(${artboardScale})`,
        }"
      >
        <div
          v-for="comp in dashboard.components"
          :key="comp.id"
          class="viewer-item"
          :style="getComponentStyle(comp)"
        >
          <component
            :is="getWidgetComponent(comp.type)"
            v-bind="comp.props"
            :telemetry-values="telemetryState"
          />
        </div>
      </div>
    </div>

    <ViewerFloatingControls
      v-if="isKiosk"
      :visible="controlsVisible"
      :dashboards="dashboards"
      :current-dashboard-id="currentRouteId"
      :scale-mode="scaleMode"
      :time-range="timeRange"
      :is-history-loading="isHistoryLoading"
      :is-fullscreen="isFullscreen"
      @select-dashboard="switchDashboard"
      @update:scale-mode="setScaleMode"
      @update:time-range="setTimeRange"
      @refresh="refreshNow"
      @toggle-fullscreen="toggleFullscreen"
      @exit-kiosk="exitKiosk"
      @pin-change="handlePinChange"
    />
  </div>
</template>

<style scoped>
.viewer-layout {
  width: 100vw;
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: #000;
  color: #fff;
  overflow: hidden;
}

.viewer-top-bar {
  height: 48px;
  background: rgba(17, 24, 39, 0.9);
  backdrop-filter: blur(8px);
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  z-index: 50;
}

.brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.dashboard-switcher {
  background: transparent;
  border: 1px solid transparent;
  color: #f4f4f5;
  font-size: 14px;
  font-weight: 600;
  padding: 4px 6px;
  border-radius: 6px;
  cursor: pointer;
  outline: none;
  font-family: inherit;
  max-width: 280px;
}

.dashboard-switcher:hover,
.dashboard-switcher:focus {
  background: rgba(255, 255, 255, 0.06);
  border-color: rgba(255, 255, 255, 0.14);
}

.dashboard-switcher option {
  background: #18181b;
  color: #f4f4f5;
}

.title {
  font-weight: 600;
  font-size: 14px;
}

.edit-link {
  color: #38bdf8;
  text-decoration: none;
  font-size: 12px;
  white-space: nowrap;
}

.edit-link:hover {
  text-decoration: underline;
}

.top-bar-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.scale-segmented {
  display: inline-flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 6px;
  padding: 2px;
  gap: 2px;
}

.scale-btn {
  border: none;
  background: transparent;
  color: #cbd5e1;
  font-size: 11px;
  font-weight: 600;
  padding: 3px 8px;
  border-radius: 4px;
  cursor: pointer;
  font-family: inherit;
}

.scale-btn:hover {
  color: #fff;
}

.scale-btn.active {
  background: #0284c7;
  color: #fff;
}

.bar-btn {
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.14);
  color: #f4f4f5;
  height: 28px;
  min-width: 28px;
  padding: 0 7px;
  border-radius: 6px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  cursor: pointer;
  font-family: inherit;
}

.bar-btn:hover {
  background: rgba(255, 255, 255, 0.12);
}

.bar-btn.text-btn {
  font-size: 12px;
  font-weight: 600;
  padding: 0 10px;
}

.toolbar-pill {
  display: flex;
  align-items: center;
  gap: 6px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 6px;
  padding: 3px 8px;
}

.pill-label {
  font-size: 11px;
  font-weight: 500;
  color: #94a3b8;
}

.pill-select {
  background: transparent;
  border: none;
  color: #f4f4f5;
  font-size: 12px;
  font-weight: 600;
  outline: none;
  cursor: pointer;
  font-family: inherit;
}

.pill-select option {
  background: #18181b;
  color: #f4f4f5;
}

.pill-action {
  background: transparent;
  border: none;
  color: #f4f4f5;
  font-size: 14px;
  line-height: 1;
  width: 22px;
  height: 22px;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.pill-action:hover:not(:disabled) {
  background: rgba(255, 255, 255, 0.1);
}

.pill-action:disabled {
  opacity: 0.6;
  cursor: default;
}

.pill-action.is-loading {
  animation: viewer-spin 1s linear infinite;
}

@keyframes viewer-spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

.viewer-viewport {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  position: relative;
}

.viewer-viewport.is-scrollable {
  overflow: auto;
  align-items: flex-start;
  justify-content: flex-start;
}

.viewer-viewport.is-scrollable .viewer-artboard {
  margin: auto;
}

.viewer-error {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 24px;
  text-align: center;
}

.error-title {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
  color: #f4f4f5;
}

.error-message {
  margin: 0;
  font-size: 13px;
  color: #94a3b8;
  max-width: 60ch;
}

.viewer-artboard {
  position: relative;
  flex-shrink: 0;
  box-shadow: 0 0 40px rgba(0, 0, 0, 0.8);
  transform-origin: center center;
}
</style>

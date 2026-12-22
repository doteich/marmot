<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import DesignerHeader from '@/components/designer/DesignerHeader.vue'
import ComponentPalette from '@/components/designer/ComponentPalette.vue'
import DesignerCanvas from '@/components/canvas/DesignerCanvas.vue'
import PropertyInspector from '@/components/designer/PropertyInspector.vue'
import SvgBrowserModal from '@/components/modals/SvgBrowserModal.vue'
import SvgUploadModal from '@/components/modals/SvgUploadModal.vue'
import { useDesigner } from '@/composables/useDesigner'
import { useTelemetry } from '@/composables/useTelemetry'
import { useDashboards, toDashboardConfig } from '@/composables/useDashboards'

const route = useRoute()
const {
  addComponent,
  fetchDataPoints,
  fetchSites,
  activeSite,
  isPreviewMode,
  isDirty,
  loadIntoDesigner,
} = useDesigner()
const { connect, disconnect } = useTelemetry()
const { getDashboard } = useDashboards()

/**
 * Dashboards live in PostgreSQL, so an unsaved canvas would be lost on reload.
 * Warn before leaving while there are unsaved edits.
 */
function handleBeforeUnload(e: BeforeUnloadEvent) {
  if (!isDirty.value) return
  e.preventDefault()
  e.returnValue = ''
}

watch(
  isPreviewMode,
  (testing) => {
    if (testing) {
      connect(activeSite.value?.wsUrl)
    } else {
      disconnect()
    }
  },
  { immediate: true }
)

onMounted(async () => {
  await fetchSites()
  fetchDataPoints()

  // /designer?dashboard=<id> loads a saved dashboard — used by the overview page.
  const dashboardId = typeof route.query.dashboard === 'string' ? route.query.dashboard : ''
  if (dashboardId) {
    try {
      const full = await getDashboard(dashboardId)
      loadIntoDesigner(toDashboardConfig(full))
      fetchDataPoints(full.siteId || undefined)
    } catch (e) {
      console.warn(`[Marmot Designer] Could not load dashboard '${dashboardId}'`, e)
    }
  }

  window.addEventListener('beforeunload', handleBeforeUnload)
})

onUnmounted(() => {
  disconnect()
  window.removeEventListener('beforeunload', handleBeforeUnload)
})

const showBrowserModal = ref(false)
const showUploadModal = ref(false)

interface MachineLayoutPayload {
  name: string
  svgContent?: string
}

function handleSelectLayout(layout: MachineLayoutPayload) {
  addComponent('svg-machine', {
    name: layout.name,
    svgContent: layout.svgContent,
    bindings: [],
  })
}

function handleUploaded(layout: MachineLayoutPayload) {
  if (layout && layout.svgContent) {
    addComponent('svg-machine', {
      name: layout.name,
      svgContent: layout.svgContent,
      bindings: [],
    })
  }
}
</script>

<template>
  <div class="designer-layout">
    <DesignerHeader />
    <div class="designer-body">
      <ComponentPalette
        @open-browser="showBrowserModal = true"
        @open-upload="showUploadModal = true"
      />
      <DesignerCanvas />
      <PropertyInspector />
    </div>

    <!-- Modals -->
    <SvgBrowserModal
      v-if="showBrowserModal"
      @close="showBrowserModal = false"
      @select-layout="handleSelectLayout"
      @open-upload="showBrowserModal = false; showUploadModal = true"
    />

    <SvgUploadModal
      v-if="showUploadModal"
      @close="showUploadModal = false"
      @uploaded="handleUploaded"
    />
  </div>
</template>

<style scoped>
.designer-layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  width: 100vw;
  overflow: hidden;
  background: var(--app-bg);
  box-sizing: border-box;
}

.designer-body {
  display: flex;
  flex: 1;
  height: calc(100vh - 56px);
  overflow: hidden;
  box-sizing: border-box;
}
</style>

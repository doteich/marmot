<script setup lang="ts">
import { ref } from 'vue'
import { OnyxButton, OnyxIcon } from 'sit-onyx'
import { iconDownload, iconX } from '@sit-onyx/icons'
import type { SiteInfo } from '@/types/dashboard'

/**
 * Save / Save-As dialog. Controlled component: the parent owns the API call,
 * passing `isSaving` and `errorMessage` back in while it runs.
 */
const props = withDefaults(
  defineProps<{
    mode?: 'create' | 'update'
    initialName?: string
    initialDescription?: string
    initialSiteId?: string
    sites?: SiteInfo[]
    width?: number
    height?: number
    isSaving?: boolean
    errorMessage?: string
  }>(),
  {
    mode: 'create',
    initialName: '',
    initialDescription: '',
    initialSiteId: '',
    sites: () => [],
    width: 0,
    height: 0,
    isSaving: false,
    errorMessage: '',
  },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'save', payload: { name: string; description: string; siteId: string }): void
}>()

const name = ref(props.initialName)
const description = ref(props.initialDescription)
const siteId = ref(props.initialSiteId ?? '')

function handleSave() {
  const trimmed = name.value.trim()
  if (!trimmed) return
  emit('save', {
    name: trimmed,
    description: description.value.trim(),
    siteId: siteId.value,
  })
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-card">
      <div class="modal-header">
        <div class="header-title-group">
          <OnyxIcon :icon="iconDownload" class="header-icon" />
          <h3>{{ mode === 'create' ? 'Save Dashboard' : 'Dashboard Settings' }}</h3>
        </div>
        <button class="close-btn" @click="emit('close')">
          <OnyxIcon :icon="iconX" />
        </button>
      </div>

      <div class="modal-body">
        <div v-if="errorMessage" class="error-banner">{{ errorMessage }}</div>

        <div class="form-row">
          <label>Name *</label>
          <input
            v-model="name"
            placeholder="e.g. Line 1 — Extrusion Monitor"
            autofocus
            @keyup.enter="handleSave"
          />
        </div>

        <div class="form-row">
          <label>Description (optional)</label>
          <textarea
            v-model="description"
            rows="2"
            placeholder="What is this dashboard for?"
          ></textarea>
        </div>

        <div class="form-row">
          <label>Plant / Site</label>
          <select v-model="siteId">
            <option value="">— No site (no live telemetry) —</option>
            <option v-for="site in sites" :key="site.id" :value="site.id">
              {{ site.name }} ({{ site.id }})
            </option>
          </select>
          <span class="field-hint">
            The viewer connects its live WebSocket to the selected plant.
          </span>
        </div>

        <div class="meta-row">
          <span class="meta-label">Canvas size</span>
          <span class="meta-value">{{ width }} × {{ height }} px</span>
        </div>
      </div>

      <div class="modal-footer">
        <button class="secondary-btn" :disabled="isSaving" @click="emit('close')">Cancel</button>
        <OnyxButton
          :label="isSaving ? 'Saving…' : mode === 'create' ? 'Save Dashboard' : 'Save Changes'"
          variation="primary"
          :disabled="isSaving || !name.trim()"
          @click="handleSave"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(4px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  user-select: none;
}

.modal-card {
  width: 520px;
  max-width: 90vw;
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: 12px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.4);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  box-sizing: border-box;
}

.modal-header {
  padding: 16px 20px;
  border-bottom: 1px solid var(--app-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.header-title-group {
  display: flex;
  align-items: center;
  gap: 10px;
}

.header-icon {
  font-size: 20px;
}

.header-title-group h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: var(--app-text);
}

.close-btn {
  background: transparent;
  border: none;
  color: var(--app-text-muted);
  font-size: 16px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
}

.close-btn:hover {
  background: var(--app-surface-hover);
  color: var(--app-text);
}

.modal-body {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 14px;
  max-height: 70vh;
  overflow-y: auto;
}

.error-banner {
  background: rgba(239, 68, 68, 0.15);
  border: 1px solid #ef4444;
  color: #f87171;
  padding: 10px 14px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
}

.form-row {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.form-row label {
  font-size: 12px;
  font-weight: 600;
  color: var(--app-text-muted);
}

.form-row input,
.form-row textarea,
.form-row select {
  background: var(--app-input-bg);
  border: 1px solid var(--app-input-border);
  border-radius: 6px;
  color: var(--app-text);
  font-size: 13px;
  padding: 8px 10px;
  outline: none;
  box-sizing: border-box;
  width: 100%;
  font-family: inherit;
  transition: border-color 0.15s ease;
}

.form-row input:focus,
.form-row textarea:focus,
.form-row select:focus {
  border-color: var(--app-accent);
}

.form-row select option {
  background: var(--app-surface);
  color: var(--app-text);
}

.field-hint {
  font-size: 11px;
  color: var(--app-text-muted);
}

.meta-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 10px;
  border-radius: 6px;
  background: var(--app-surface-subtle);
  border: 1px solid var(--app-border);
  font-size: 12px;
}

.meta-label {
  color: var(--app-text-muted);
  font-weight: 600;
}

.meta-value {
  color: var(--app-text);
  font-variant-numeric: tabular-nums;
}

.modal-footer {
  padding: 16px 20px;
  border-top: 1px solid var(--app-border);
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  background: var(--app-surface-subtle);
}

.secondary-btn {
  background: transparent;
  border: 1px solid var(--app-border-strong);
  color: var(--app-text);
  padding: 6px 14px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
}

.secondary-btn:hover:not(:disabled) {
  background: var(--app-surface-hover);
}

.secondary-btn:disabled {
  opacity: 0.5;
  cursor: default;
}
</style>

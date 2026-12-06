<script setup lang="ts">
import { computed, ref } from 'vue'
import { OnyxIcon } from 'sit-onyx'
import { iconFolder, iconSearch, iconCopy, iconTrash, iconEye, iconX } from '@sit-onyx/icons'
import { formatDistanceToNow } from 'date-fns'
import type { DashboardSummary, SiteInfo } from '@/types/dashboard'

/**
 * Browse / manage saved dashboards. Purely presentational: every action is
 * emitted so the parent owns the API calls and the loading state.
 */
const props = withDefaults(
  defineProps<{
    dashboards?: DashboardSummary[]
    sites?: SiteInfo[]
    isLoading?: boolean
    errorMessage?: string
  }>(),
  {
    dashboards: () => [],
    sites: () => [],
    isLoading: false,
    errorMessage: '',
  },
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'open', id: string): void
  (e: 'view', id: string): void
  (e: 'duplicate', id: string): void
  (e: 'delete', id: string): void
}>()

const search = ref('')
const siteFilter = ref('')
const pendingDeleteId = ref<string | null>(null)

const filtered = computed(() => {
  const term = search.value.trim().toLowerCase()
  return props.dashboards.filter((d) => {
    if (siteFilter.value && d.siteId !== siteFilter.value) return false
    if (!term) return true
    return (
      d.name.toLowerCase().includes(term) ||
      (d.description ?? '').toLowerCase().includes(term)
    )
  })
})

function siteName(id: string): string {
  if (!id) return 'No site'
  return props.sites.find((s) => s.id === id)?.name ?? id
}

function initials(name: string): string {
  return name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase() ?? '')
    .join('')
}

function updatedAgo(iso: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''
  return formatDistanceToNow(date, { addSuffix: true })
}

function confirmDelete(id: string) {
  emit('delete', id)
  pendingDeleteId.value = null
}
</script>

<template>
  <div class="modal-backdrop" @click.self="emit('close')">
    <div class="modal-card">
      <div class="modal-header">
        <div class="header-title-group">
          <OnyxIcon :icon="iconFolder" class="header-icon" />
          <h3>Dashboard Library</h3>
        </div>
        <button class="close-btn" @click="emit('close')">
          <OnyxIcon :icon="iconX" />
        </button>
      </div>

      <div class="filter-bar">
        <div class="search-field">
          <OnyxIcon :icon="iconSearch" class="search-icon" />
          <input v-model="search" placeholder="Search by name or description…" />
        </div>
        <select v-model="siteFilter" class="site-filter">
          <option value="">All sites</option>
          <option v-for="site in sites" :key="site.id" :value="site.id">
            {{ site.name }}
          </option>
        </select>
      </div>

      <div v-if="errorMessage" class="error-banner">{{ errorMessage }}</div>

      <div class="modal-body">
        <div v-if="isLoading && dashboards.length === 0" class="state-message">Loading…</div>

        <div v-else-if="dashboards.length === 0" class="state-message">
          <OnyxIcon :icon="iconFolder" class="empty-icon" />
          <p class="empty-title">No dashboards yet</p>
          <span class="empty-hint">
            Build a layout in the designer and press <kbd>Ctrl</kbd>+<kbd>S</kbd> to save it.
          </span>
        </div>

        <div v-else-if="filtered.length === 0" class="state-message">
          <OnyxIcon :icon="iconSearch" class="empty-icon" />
          <p class="empty-title">No matches</p>
          <span class="empty-hint">Try a different search term or clear the site filter.</span>
        </div>

        <div v-else class="card-grid">
          <article
            v-for="d in filtered"
            :key="d.id"
            class="dashboard-card"
            @dblclick="emit('open', d.id)"
          >
            <div
              class="thumb"
              :style="{ background: d.backgroundColor || 'var(--app-surface-subtle)' }"
            >
              <span class="thumb-initials">{{ initials(d.name) }}</span>
              <span class="thumb-resolution">{{ d.width }}×{{ d.height }}</span>
            </div>

            <div class="card-body">
              <div class="card-title-row">
                <span class="card-title" :title="d.name">{{ d.name }}</span>
                <span class="version-tag" :title="`Version ${d.version}`">v{{ d.version }}</span>
              </div>
              <span class="card-meta">{{ siteName(d.siteId) }}</span>
              <span v-if="d.description" class="card-desc">{{ d.description }}</span>
              <span class="card-updated">Updated {{ updatedAgo(d.updatedAt) }}</span>
            </div>

            <div class="card-actions">
              <button class="action primary" @click="emit('open', d.id)">Open</button>

              <button class="action icon-only" title="Open in Viewer" @click="emit('view', d.id)">
                <OnyxIcon :icon="iconEye" />
              </button>
              <button
                class="action icon-only"
                title="Duplicate"
                @click="emit('duplicate', d.id)"
              >
                <OnyxIcon :icon="iconCopy" />
              </button>

              <template v-if="pendingDeleteId === d.id">
                <button class="action danger" @click="confirmDelete(d.id)">Confirm</button>
                <button class="action" @click="pendingDeleteId = null">Cancel</button>
              </template>
              <button
                v-else
                class="action icon-only danger-ghost"
                title="Delete"
                @click="pendingDeleteId = d.id"
              >
                <OnyxIcon :icon="iconTrash" />
              </button>
            </div>
          </article>
        </div>
      </div>

      <div class="modal-footer">
        <span class="footer-hint">
          Double-click a card to open it in the designer.
        </span>
        <button class="secondary-btn" @click="emit('close')">Close</button>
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
  width: 880px;
  max-width: 94vw;
  height: 620px;
  max-height: 88vh;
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
  flex-shrink: 0;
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

.filter-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--app-border);
  background: var(--app-surface-subtle);
  flex-shrink: 0;
}

.search-field {
  position: relative;
  flex: 1;
  display: flex;
  align-items: center;
}

.search-icon {
  position: absolute;
  left: 10px;
  font-size: 14px;
  color: var(--app-text-muted);
  pointer-events: none;
}

.search-field input {
  width: 100%;
  background: var(--app-input-bg);
  border: 1px solid var(--app-input-border);
  border-radius: 6px;
  color: var(--app-text);
  font-size: 13px;
  padding: 8px 10px 8px 30px;
  outline: none;
  box-sizing: border-box;
  font-family: inherit;
}

.search-field input:focus {
  border-color: var(--app-accent);
}

.site-filter {
  background: var(--app-input-bg);
  border: 1px solid var(--app-input-border);
  border-radius: 6px;
  color: var(--app-text);
  font-size: 13px;
  padding: 8px 10px;
  outline: none;
  font-family: inherit;
  min-width: 160px;
}

.site-filter option {
  background: var(--app-surface);
  color: var(--app-text);
}

.error-banner {
  margin: 12px 20px 0;
  background: rgba(239, 68, 68, 0.15);
  border: 1px solid #ef4444;
  color: #f87171;
  padding: 10px 14px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  flex-shrink: 0;
}

.modal-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 16px 20px;
}

.state-message {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: var(--app-text-muted);
  text-align: center;
}

.empty-icon {
  font-size: 34px;
  opacity: 0.5;
}

.empty-title {
  margin: 0;
  font-size: 14px;
  font-weight: 700;
  color: var(--app-text);
}

.empty-hint {
  font-size: 12px;
}

.empty-hint kbd {
  background: var(--app-surface-hover);
  border: 1px solid var(--app-border-strong);
  border-radius: 4px;
  padding: 1px 5px;
  font-size: 11px;
  font-family: inherit;
}

.card-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
  gap: 12px;
}

.dashboard-card {
  display: flex;
  flex-direction: column;
  background: var(--app-surface-subtle);
  border: 1px solid var(--app-border);
  border-radius: 10px;
  overflow: hidden;
  transition: border-color 0.15s ease, transform 0.15s ease;
  cursor: default;
}

.dashboard-card:hover {
  border-color: var(--app-border-strong);
  transform: translateY(-1px);
}

.thumb {
  height: 84px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  border-bottom: 1px solid var(--app-border);
}

.thumb-initials {
  font-size: 26px;
  font-weight: 800;
  letter-spacing: 1px;
  color: #ffffff;
  opacity: 0.85;
  text-shadow: 0 1px 3px rgba(0, 0, 0, 0.45);
}

.thumb-resolution {
  position: absolute;
  right: 8px;
  bottom: 6px;
  font-size: 10px;
  font-weight: 700;
  padding: 1px 6px;
  border-radius: 10px;
  background: rgba(0, 0, 0, 0.45);
  color: #ffffff;
  font-variant-numeric: tabular-nums;
}

.card-body {
  padding: 10px 12px;
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
  flex: 1;
}

.card-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.card-title {
  font-size: 13px;
  font-weight: 700;
  color: var(--app-text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.version-tag {
  flex-shrink: 0;
  font-size: 10px;
  font-weight: 700;
  color: var(--app-accent);
  background: rgba(2, 132, 199, 0.12);
  border-radius: 4px;
  padding: 1px 5px;
}

.card-meta {
  font-size: 11px;
  color: var(--app-text-muted);
}

.card-desc {
  font-size: 11px;
  color: var(--app-text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.card-updated {
  font-size: 10px;
  color: var(--app-text-muted);
  opacity: 0.8;
  margin-top: 2px;
}

.card-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 12px 10px;
  border-top: 1px solid var(--app-border);
}

.action {
  background: transparent;
  border: 1px solid var(--app-border-strong);
  color: var(--app-text);
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  padding: 4px 10px;
  cursor: pointer;
  font-family: inherit;
  transition: background 0.12s ease, border-color 0.12s ease;
}

.action:hover {
  background: var(--app-surface-hover);
}

.action.primary {
  background: var(--app-accent);
  border-color: var(--app-accent);
  color: #ffffff;
}

.action.primary:hover {
  background: var(--app-accent-hover);
  border-color: var(--app-accent-hover);
}

.action.icon-only {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 4px 7px;
  font-size: 13px;
  color: var(--app-text-muted);
}

.action.danger-ghost:hover {
  color: #ef4444;
  border-color: #ef4444;
}

.action.danger {
  background: rgba(239, 68, 68, 0.15);
  border-color: #ef4444;
  color: #f87171;
}

.action.danger:hover {
  background: rgba(239, 68, 68, 0.25);
}

.modal-footer {
  padding: 14px 20px;
  border-top: 1px solid var(--app-border);
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  background: var(--app-surface-subtle);
  flex-shrink: 0;
}

.footer-hint {
  font-size: 11px;
  color: var(--app-text-muted);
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
  font-family: inherit;
}

.secondary-btn:hover {
  background: var(--app-surface-hover);
}
</style>

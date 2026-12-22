<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { OnyxButton, OnyxIcon } from 'sit-onyx'
import {
  iconFolder,
  iconSearch,
  iconTrash,
  iconPlus,
  iconEdit,
  iconEye,
  iconFullscreen,
} from '@sit-onyx/icons'
import { format, formatDistanceToNow } from 'date-fns'
import { useDashboards } from '@/composables/useDashboards'

/**
 * Dashboard overview — the single place to find, open and manage saved
 * dashboards. Replaces the former designer-only modal so operators can reach
 * the list without knowing a dashboard id.
 */
const router = useRouter()
const { dashboards, isLoading, error, fetchDashboards, deleteDashboard } = useDashboards()

const search = ref('')
const pendingDeleteId = ref<string | null>(null)

const filtered = computed(() => {
  const term = search.value.trim().toLowerCase()
  if (!term) return dashboards.value
  return dashboards.value.filter(
    (d) =>
      d.name.toLowerCase().includes(term) ||
      (d.description ?? '').toLowerCase().includes(term),
  )
})

function formatAbsolute(iso: string): string {
  if (!iso) return '—'
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? '—' : format(date, 'yyyy-MM-dd HH:mm')
}

function formatRelative(iso: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  return Number.isNaN(date.getTime()) ? '' : formatDistanceToNow(date, { addSuffix: true })
}

function editDashboard(id: string) {
  router.push({ path: '/designer', query: { dashboard: id } })
}

function viewDashboard(id: string) {
  router.push(`/viewer/${id}`)
}

function kioskDashboard(id: string) {
  router.push({ path: `/viewer/${id}`, query: { kiosk: 'true' } })
}

async function confirmDelete(id: string) {
  pendingDeleteId.value = null
  try {
    await deleteDashboard(id)
  } catch {
    // the error banner above the table shows the server message
  }
}

onMounted(() => {
  void fetchDashboards().catch(() => {
    // surfaced through `error`
  })
})
</script>

<template>
  <div class="dashboards-layout">
    <header class="page-header">
      <div class="header-left">
        <OnyxIcon :icon="iconFolder" class="header-icon" />
        <div class="header-text">
          <h1>Dashboards</h1>
          <span class="header-subtitle">Open a dashboard in the designer or the viewer</span>
        </div>
      </div>
      <OnyxButton label="New Dashboard" variation="primary" @click="router.push('/designer')">
        <template #icon>
          <OnyxIcon :icon="iconPlus" />
        </template>
      </OnyxButton>
    </header>

    <div class="toolbar">
      <div class="search-field">
        <OnyxIcon :icon="iconSearch" class="search-icon" />
        <input v-model="search" placeholder="Search by name or description…" />
      </div>
      <button class="ghost-btn" :disabled="isLoading" @click="fetchDashboards()">
        {{ isLoading ? 'Refreshing…' : 'Refresh' }}
      </button>
    </div>

    <div v-if="error" class="error-banner">{{ error }}</div>

    <div class="table-card">
      <table class="dashboard-table">
        <thead>
          <tr>
            <th class="col-name">Name</th>
            <th class="col-date">Created</th>
            <th class="col-date">Updated</th>
            <th class="col-user">User</th>
            <th class="col-actions">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="isLoading && dashboards.length === 0">
            <td colspan="5" class="state-cell">Loading…</td>
          </tr>
          <tr v-else-if="dashboards.length === 0">
            <td colspan="5" class="state-cell">
              No dashboards yet. Build a layout in the designer and press Ctrl+S to save it.
            </td>
          </tr>
          <tr v-else-if="filtered.length === 0">
            <td colspan="5" class="state-cell">No dashboards match “{{ search }}”.</td>
          </tr>
          <tr v-for="d in filtered" :key="d.id" class="data-row">
            <td class="col-name">
              <div class="name-cell">
                <span class="name-text" :title="d.name">{{ d.name }}</span>
                <span class="version-tag" :title="`Version ${d.version}`">v{{ d.version }}</span>
              </div>
              <span v-if="d.description" class="name-desc">{{ d.description }}</span>
            </td>
            <td class="col-date" :title="formatAbsolute(d.createdAt)">
              {{ formatRelative(d.createdAt) }}
            </td>
            <td class="col-date" :title="formatAbsolute(d.updatedAt)">
              {{ formatRelative(d.updatedAt) }}
            </td>
            <td class="col-user">{{ d.createdBy || 'system' }}</td>
            <td class="col-actions">
              <template v-if="pendingDeleteId === d.id">
                <button class="row-btn danger" @click="confirmDelete(d.id)">Confirm</button>
                <button class="row-btn" @click="pendingDeleteId = null">Cancel</button>
              </template>
              <template v-else>
                <button class="row-btn" title="Edit in designer" @click="editDashboard(d.id)">
                  <OnyxIcon :icon="iconEdit" />
                  <span>Edit</span>
                </button>
                <button class="row-btn" title="Open in viewer" @click="viewDashboard(d.id)">
                  <OnyxIcon :icon="iconEye" />
                  <span>View</span>
                </button>
                <button class="row-btn" title="Open in kiosk mode" @click="kioskDashboard(d.id)">
                  <OnyxIcon :icon="iconFullscreen" />
                  <span>Kiosk</span>
                </button>
                <button
                  class="row-btn danger-ghost"
                  title="Delete dashboard"
                  @click="pendingDeleteId = d.id"
                >
                  <OnyxIcon :icon="iconTrash" />
                </button>
              </template>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
.dashboards-layout {
  min-height: 100vh;
  width: 100vw;
  box-sizing: border-box;
  padding: 24px 32px 40px;
  background: var(--app-bg);
  color: var(--app-text);
  display: flex;
  flex-direction: column;
  gap: 16px;
  overflow-y: auto;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-icon {
  font-size: 26px;
  color: var(--app-accent);
}

.header-text h1 {
  margin: 0;
  font-size: 20px;
  font-weight: 700;
}

.header-subtitle {
  font-size: 12px;
  color: var(--app-text-muted);
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
}

.search-field {
  position: relative;
  flex: 1;
  max-width: 420px;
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

.ghost-btn {
  background: transparent;
  border: 1px solid var(--app-border-strong);
  color: var(--app-text);
  padding: 7px 14px;
  border-radius: 6px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  font-family: inherit;
}

.ghost-btn:hover:not(:disabled) {
  background: var(--app-surface-hover);
}

.ghost-btn:disabled {
  opacity: 0.6;
  cursor: default;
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

.table-card {
  background: var(--app-surface);
  border: 1px solid var(--app-border);
  border-radius: 10px;
  overflow: hidden;
}

.dashboard-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13px;
}

.dashboard-table th {
  text-align: left;
  font-size: 11px;
  font-weight: 700;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  color: var(--app-text-muted);
  padding: 10px 14px;
  border-bottom: 1px solid var(--app-border);
  background: var(--app-surface-subtle);
  white-space: nowrap;
}

.dashboard-table td {
  padding: 10px 14px;
  border-bottom: 1px solid var(--app-border);
  vertical-align: middle;
}

.data-row:hover {
  background: var(--app-surface-hover);
}

.data-row:last-child td {
  border-bottom: none;
}

.col-date,
.col-user {
  white-space: nowrap;
  color: var(--app-text-muted);
  font-size: 12px;
}

.col-actions {
  width: 1%;
  white-space: nowrap;
}

.name-cell {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.name-text {
  font-weight: 600;
  color: var(--app-text);
}

.name-desc {
  display: block;
  font-size: 11px;
  color: var(--app-text-muted);
  margin-top: 2px;
}

.version-tag {
  font-size: 10px;
  font-weight: 700;
  color: var(--app-accent);
  background: rgba(2, 132, 199, 0.12);
  border-radius: 4px;
  padding: 1px 5px;
}

.state-cell {
  padding: 28px 14px;
  text-align: center;
  color: var(--app-text-muted);
  font-size: 13px;
}

.row-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  background: transparent;
  border: 1px solid var(--app-border-strong);
  color: var(--app-text);
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  padding: 4px 10px;
  margin-right: 6px;
  cursor: pointer;
  font-family: inherit;
  transition: background 0.12s ease, border-color 0.12s ease, color 0.12s ease;
}

.row-btn:hover {
  background: var(--app-surface-hover);
}

.row-btn.danger {
  background: rgba(239, 68, 68, 0.15);
  border-color: #ef4444;
  color: #f87171;
}

.row-btn.danger:hover {
  background: rgba(239, 68, 68, 0.25);
}

.row-btn.danger-ghost:hover {
  color: #ef4444;
  border-color: #ef4444;
}
</style>

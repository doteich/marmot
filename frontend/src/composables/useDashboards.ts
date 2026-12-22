import { ref } from 'vue'
import type {
  CanvasTheme,
  DashboardComponent,
  DashboardConfig,
  DashboardFull,
  DashboardSummary,
} from '@/types/dashboard'

/**
 * Request body for `POST /api/dashboards` and `PUT /api/dashboards/{id}`.
 *
 * On update, omitted fields are left untouched by the backend (COALESCE), so a
 * partial payload is safe. On create, missing fields fall back to server
 * defaults. `siteId: ''` means "no site bound".
 */
export interface DashboardWritePayload {
  name?: string
  description?: string
  siteId?: string
  theme?: string
  width?: number
  height?: number
  backgroundColor?: string
  timeRange?: string
  /** The component array — stored as the `config` JSONB column. */
  config?: DashboardComponent[]
}

// Module-level singleton state, mirroring useSites / useExtensionManager so the
// library modal and the designer header share one list and one loading flag.
const dashboards = ref<DashboardSummary[]>([])
const isLoading = ref(false)
const error = ref<string | null>(null)

/** Turn a non-OK response into the plain-text error the backend returns. */
async function readError(res: Response): Promise<string> {
  const text = (await res.text()).trim()
  if (text) return text
  return `Request failed with status ${res.status} ${res.statusText}`.trim()
}

export function useDashboards() {
  async function request<T>(input: string, init?: RequestInit): Promise<T> {
    isLoading.value = true
    error.value = null
    try {
      const res = await fetch(input, init)
      if (!res.ok) {
        throw new Error(await readError(res))
      }
      // DELETE returns a small JSON body; guard against an empty one anyway.
      const text = await res.text()
      return (text ? JSON.parse(text) : undefined) as T
    } catch (e: unknown) {
      const message = e instanceof Error ? e.message : String(e)
      error.value = message
      throw e
    } finally {
      isLoading.value = false
    }
  }

  function jsonInit(method: string, body?: unknown): RequestInit {
    return {
      method,
      headers: { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    }
  }

  /** Refresh the metadata list used by the dashboard library. */
  async function fetchDashboards(): Promise<DashboardSummary[]> {
    const list = await request<DashboardSummary[]>('/api/dashboards')
    dashboards.value = list ?? []
    return dashboards.value
  }

  /** Fetch a complete document, including the component array. */
  function getDashboard(id: string): Promise<DashboardFull> {
    return request<DashboardFull>(`/api/dashboards/${encodeURIComponent(id)}`)
  }

  async function createDashboard(payload: DashboardWritePayload): Promise<DashboardFull> {
    const created = await request<DashboardFull>('/api/dashboards', jsonInit('POST', payload))
    await fetchDashboards()
    return created
  }

  async function updateDashboard(
    id: string,
    payload: DashboardWritePayload,
  ): Promise<DashboardFull> {
    const updated = await request<DashboardFull>(
      `/api/dashboards/${encodeURIComponent(id)}`,
      jsonInit('PUT', payload),
    )
    await fetchDashboards()
    return updated
  }

  async function deleteDashboard(id: string): Promise<void> {
    await request<unknown>(`/api/dashboards/${encodeURIComponent(id)}`, { method: 'DELETE' })
    dashboards.value = dashboards.value.filter((d) => d.id !== id)
  }

  async function duplicateDashboard(id: string): Promise<DashboardFull> {
    const clone = await request<DashboardFull>(
      `/api/dashboards/${encodeURIComponent(id)}/duplicate`,
      { method: 'POST' },
    )
    await fetchDashboards()
    return clone
  }

  return {
    dashboards,
    isLoading,
    error,
    fetchDashboards,
    getDashboard,
    createDashboard,
    updateDashboard,
    deleteDashboard,
    duplicateDashboard,
  }
}

/** Convert a server document into the designer's in-memory dashboard shape. */
export function toDashboardConfig(full: DashboardFull): DashboardConfig {
  return {
    id: full.id,
    name: full.name,
    siteId: full.siteId || undefined,
    description: full.description || undefined,
    theme: (full.theme as CanvasTheme) || 'industrial-dark',
    width: full.width,
    height: full.height,
    backgroundColor: full.backgroundColor,
    timeRange: full.timeRange || '1h',
    components: full.config ?? [],
    createdAt: full.createdAt,
    updatedAt: full.updatedAt,
  }
}

/**
 * Convert the designer's in-memory dashboard into a create/update body.
 *
 * `siteId` is always sent, including as an empty string: the backend treats ''
 * as "clear the binding", which keeps a read → edit → save round-trip lossless
 * for dashboards that have no site.
 */
export function toWritePayload(config: DashboardConfig): DashboardWritePayload {
  return {
    name: config.name,
    description: config.description ?? '',
    siteId: config.siteId ?? '',
    theme: config.theme,
    width: config.width,
    height: config.height,
    backgroundColor: config.backgroundColor,
    timeRange: config.timeRange || '1h',
    config: config.components,
  }
}

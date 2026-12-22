export type ComponentType =
  | 'svg-machine'
  | 'gauge'
  | 'chart'
  | 'trend-chart'
  | 'bar-chart'
  | 'traffic-light'
  | 'text-label'
  | 'silo'
  | 'custom-plugin'
  | (string & {})

export interface ColorRule {
  value: string | number | boolean
  color: string
  label?: string
}

export interface SvgBinding {
  elementId: string // Primary draw.io cell ID or marmot-svg-id
  elementIds?: string[] // Optional array of multiple grouped element IDs
  groupName?: string // Optional friendly name for compound shape group
  action: 'fill' | 'stroke'
  dataPoint: string // format: machine_id.data_point or data_point
  colorRules: ColorRule[]
  defaultColor: string
}

export interface DashboardComponent {
  id: string
  type: ComponentType
  name: string
  x: number
  y: number
  width: number
  height: number
  rotation: number
  zIndex: number
  props: {
    // Svg Machine props
    svgContent?: string
    svgUrl?: string
    bindings?: SvgBinding[]

    // Common / Gauge / Indicator props
    min?: number
    max?: number
    unit?: string
    dataPoint?: string
    title?: string
    value?: number

    // Chart props
    timeWindowMinutes?: number
    showArea?: boolean
    lineColor?: string
    showGrid?: boolean

    // Bar chart props
    barColor?: string
    targetValue?: number
    showTargetLine?: boolean

    // Traffic light props
    orientation?: 'vertical' | 'horizontal'
    showLabels?: boolean
    ruleMode?: 'threshold' | 'discrete'
    redThreshold?: number
    yellowThreshold?: number
    activeState?: 'red' | 'yellow' | 'green' | 'off'

    // Text label props
    text?: string
    fontSize?: number
    fontWeight?: string
    textColor?: string
    backgroundColor?: string
    borderColor?: string
    borderRadius?: number
    textAlign?: 'left' | 'center' | 'right'
    padding?: number

    // Silo props
    capacity?: number

    // Custom plugin props
    pluginId?: string
    [key: string]: unknown
  }
}

export type CanvasTheme = 'industrial-dark' | 'cleanroom-light'

export interface DashboardConfig {
  id: string
  name: string
  siteId?: string
  description?: string
  theme?: CanvasTheme
  width: number
  height: number
  backgroundColor: string
  /** Historical window, e.g. '15m' | '1h' | '8h' | '24h' | '7d'. */
  timeRange?: string
  components: DashboardComponent[]
  createdAt: string
  updatedAt: string
}

export interface SiteInfo {
  id: string
  name: string
  description?: string
  wsUrl: string
  status?: string
  lastSeenAt?: string
  createdAt?: string
}

export interface DataPoint {
  dataPointId: string
  dataPointName: string
  machineId: string
  dataType: string
  unit?: string
}

/**
 * Lightweight dashboard projection returned by `GET /api/dashboards`.
 * Everything except the (potentially large) component array — used by the
 * dashboard library list, where the config blob is never needed.
 */
export interface DashboardSummary {
  id: string
  name: string
  description: string
  siteId: string
  theme: string
  width: number
  height: number
  backgroundColor: string
  /** Historical window the dashboard was saved with. */
  timeRange: string
  version: number
  createdBy: string
  updatedBy: string
  createdAt: string
  updatedAt: string
}

/**
 * Complete dashboard document returned by `GET /api/dashboards/{id}` (and by
 * create / update / duplicate). `config` is the component array.
 */
export interface DashboardFull extends DashboardSummary {
  config: DashboardComponent[]
}

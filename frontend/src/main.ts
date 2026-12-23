import { createApp } from 'vue'
import { createOnyx, OnyxBadge, OnyxButton, OnyxIcon } from 'sit-onyx'
import App from './App.vue'
import router from './router'

import 'sit-onyx/style.css'
import 'sit-onyx/global.css'
import './plugins/chart'
import './assets/main.css'

import * as Vue from 'vue'
import * as OnyxIcons from '@sit-onyx/icons'
import * as ChartJS from 'chart.js'
import { telemetryHelpers } from './composables/useTelemetryHelpers'
import { fetchTelemetryHistory } from './composables/useHistoricalTelemetry'
import {
  onRefresh,
  onTimeRangeChange,
  useTelemetryCoordinator,
} from './composables/useTelemetryCoordinator'

declare global {
  interface Window {
    process?: { env: Record<string, string> }
    __MARMOT_SDK__?: {
      vue: typeof Vue
      icons: typeof OnyxIcons
      chartjs: typeof ChartJS
      /**
       * Shared Onyx components.
       *
       * External widgets must NOT value-import from `sit-onyx` (that bundles the
       * whole design system, ~200 kB) and must NOT list it in vite externals
       * either — a bare `from "sit-onyx"` specifier has no browser import map
       * entry and would fail to resolve at runtime. Read the component here and
       * render it dynamically instead:
       *
       *   `<component :is="sdk.onyx.OnyxIcon" :icon="sdk.icons.iconTriangleWarning" />`
       */
      onyx: {
        OnyxIcon: typeof OnyxIcon
        OnyxBadge: typeof OnyxBadge
        OnyxButton: typeof OnyxButton
      }
      telemetry: typeof telemetryHelpers
      /**
       * Historical telemetry (TimescaleDB-backed).
       *
       * `fetch` hits `/api/telemetry/history` directly — use it when you need a
       * specific aggregation or a private time window. `getTimeRange` /
       * `subscribeTimeRange` expose the dashboard's shared "Time" selector so a
       * widget can follow the same window the operator picked.
       */
      history: {
        fetch: typeof fetchTelemetryHistory
        getTimeRange: () => string
        subscribeTimeRange: (callback: (range: string) => void) => () => void
        subscribeRefresh: (callback: () => void) => () => void
      }
    }
  }
}

if (typeof window !== 'undefined' && !window.process) {
  window.process = { env: { NODE_ENV: 'production' } }
}

// Shared dashboard time-range selector (driven by the designer header's "Time"
// pill). Exposed to widgets so they can follow the operator's chosen window.
const { timeRange } = useTelemetryCoordinator()

const historyApi = {
  fetch: fetchTelemetryHistory,
  getTimeRange: (): string => timeRange.value,
  subscribeTimeRange: onTimeRangeChange,
  subscribeRefresh: onRefresh,
}

window.__MARMOT_SDK__ = {
  vue: Vue,
  icons: OnyxIcons,
  chartjs: ChartJS,
  onyx: {
    OnyxIcon,
    OnyxBadge,
    OnyxButton,
  },
  telemetry: telemetryHelpers,
  history: historyApi,
}

const app = createApp(App)
const onyx = createOnyx({ router })

app.use(onyx)
app.use(router)

app.mount('#app')

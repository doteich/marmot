import { ref, reactive } from 'vue'

export interface TelemetryMessage {
  dataPointId: string
  dataPointName?: string
  machineId?: string
  value: unknown
  dataType?: string
  timestamp?: string
  quality?: string
}

// Module-level shared reactive telemetry state
const telemetryState = reactive<Record<string, unknown>>({})
const isWsConnected = ref(false)
const wsError = ref<string | null>(null)
const connectedAt = ref<Date | null>(null)
const lastUpdate = ref<Date | null>(null)
const messageCount = ref(0)

let socket: WebSocket | null = null
let reconnectTimer: ReturnType<typeof setTimeout> | null = null
let shouldReconnect = true

function normalizeWsUrl(url: string): string {
  if (typeof window === 'undefined') return url
  try {
    return new URL(url, window.location.href).href
  } catch {
    return url
  }
}

const defaultWsUrl =
  typeof window !== 'undefined'
    ? `${window.location.protocol === 'https:' ? 'wss:' : 'ws:'}//${window.location.host}/ws`
    : 'ws://localhost:3001/ws'

export function useTelemetry(wsUrl = defaultWsUrl) {
  let activeUrl = wsUrl

  function connect(overrideUrl?: string) {
    const nextUrl = overrideUrl || wsUrl
    if (socket && (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CONNECTING)) {
      if (normalizeWsUrl(socket.url) === normalizeWsUrl(nextUrl)) return
      disconnect()
    }

    activeUrl = nextUrl
    shouldReconnect = true
    try {
      const ws = new WebSocket(activeUrl)
      socket = ws

      ws.onopen = () => {
        if (socket !== ws) return
        isWsConnected.value = true
        connectedAt.value = new Date()
        wsError.value = null
        if (reconnectTimer) {
          clearTimeout(reconnectTimer)
          reconnectTimer = null
        }
      }

      ws.onmessage = (event) => {
        if (socket !== ws) return
        try {
          const msg = JSON.parse(event.data) as TelemetryMessage
          if (msg && msg.dataPointId !== undefined) {
            telemetryState[msg.dataPointId] = msg.value
            lastUpdate.value = new Date()
            messageCount.value++
          }
        } catch (e) {
          console.warn('[Telemetry] Failed to parse message:', event.data, e)
        }
      }

      ws.onerror = (e) => {
        if (socket !== ws) return
        wsError.value = 'WebSocket connection error'
        console.warn('[Telemetry] WebSocket error:', e)
      }

      ws.onclose = () => {
        if (socket !== ws) return
        isWsConnected.value = false
        connectedAt.value = null
        socket = null
        if (shouldReconnect) {
          reconnectTimer = setTimeout(() => {
            connect(activeUrl)
          }, 3000)
        }
      }
    } catch (err) {
      wsError.value = String(err)
      isWsConnected.value = false
      connectedAt.value = null
      if (shouldReconnect) {
        reconnectTimer = setTimeout(() => {
          connect(activeUrl)
        }, 5000)
      }
    }
  }

  function disconnect() {
    shouldReconnect = false
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (socket) {
      const closingSocket = socket
      socket = null
      closingSocket.close()
    }
    isWsConnected.value = false
    connectedAt.value = null
    lastUpdate.value = null
    messageCount.value = 0
    for (const key of Object.keys(telemetryState)) {
      delete telemetryState[key]
    }
  }

  return {
    telemetryState,
    isWsConnected,
    wsError,
    connectedAt,
    lastUpdate,
    messageCount,
    connect,
    disconnect,
  }
}

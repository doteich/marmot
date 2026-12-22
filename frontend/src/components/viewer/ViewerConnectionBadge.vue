<script setup lang="ts">
import { computed } from 'vue'
import { OnyxIcon } from 'sit-onyx'
import { iconCircleAttention, iconCircleCheck, iconCircleX } from '@sit-onyx/icons'
import type { ConnectionHealth } from '@/composables/useConnectionHealth'

const props = withDefaults(
  defineProps<{
    health: ConnectionHealth
    variant?: 'bar' | 'kiosk'
  }>(),
  {
    variant: 'bar',
  },
)

const statusIcon = computed(() => {
  if (props.health.isHealthy) return iconCircleCheck
  return props.health.state === 'stale' ? iconCircleAttention : iconCircleX
})

const kioskText = computed(() => {
  if (props.health.state === 'stale') return 'STALE >15m'
  if (props.health.state === 'disconnected') return 'OFFLINE'
  return ''
})
</script>

<template>
  <div
    class="conn-badge"
    :class="[
      `variant-${variant}`,
      health.isHealthy ? 'is-healthy' : 'is-unhealthy',
    ]"
    :title="health.tooltip"
    :aria-label="health.tooltip"
    role="status"
  >
    <OnyxIcon :icon="statusIcon" class="conn-icon" />
    <span v-if="variant === 'bar'" class="conn-label">{{ health.label }}</span>
    <span v-else-if="!health.isHealthy" class="conn-label">{{ kioskText }}</span>
  </div>
</template>

<style scoped>
.conn-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.04em;
  user-select: none;
  transition:
    opacity 0.2s ease,
    border-color 0.2s ease,
    background-color 0.2s ease;
}

.conn-icon {
  font-size: 15px;
  flex-shrink: 0;
}

.variant-bar {
  padding: 3px 8px;
  border-radius: 9999px;
  border: 1px solid transparent;
}

.variant-bar.is-healthy {
  color: #4ade80;
  background: rgba(34, 197, 94, 0.14);
  border-color: rgba(34, 197, 94, 0.35);
}

.variant-bar.is-unhealthy {
  color: #f87171;
  background: rgba(239, 68, 68, 0.16);
  border-color: rgba(239, 68, 68, 0.45);
}

.variant-kiosk {
  position: fixed;
  top: 12px;
  right: 12px;
  z-index: 60;
  backdrop-filter: blur(10px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.45);
}

.variant-kiosk.is-healthy {
  width: 34px;
  height: 34px;
  padding: 0;
  justify-content: center;
  border-radius: 9999px;
  color: #22c55e;
  background: rgba(15, 23, 42, 0.72);
  border: 1px solid rgba(34, 197, 94, 0.45);
  opacity: 0.72;
}

.variant-kiosk.is-healthy:hover {
  opacity: 1;
}

.variant-kiosk.is-healthy .conn-icon {
  font-size: 18px;
}

.variant-kiosk.is-unhealthy {
  padding: 6px 11px;
  border-radius: 9999px;
  color: #fecaca;
  background: rgba(127, 29, 29, 0.88);
  border: 1px solid rgba(248, 113, 113, 0.75);
  opacity: 1;
  animation: viewer-conn-pulse 2s ease-in-out infinite;
}

.variant-kiosk.is-unhealthy .conn-icon {
  color: #ef4444;
  font-size: 16px;
}

@keyframes viewer-conn-pulse {
  0%,
  100% {
    box-shadow:
      0 4px 16px rgba(0, 0, 0, 0.45),
      0 0 0 0 rgba(239, 68, 68, 0.5);
  }
  50% {
    box-shadow:
      0 4px 16px rgba(0, 0, 0, 0.45),
      0 0 0 6px rgba(239, 68, 68, 0);
  }
}
</style>

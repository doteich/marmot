<script setup lang="ts">
import { onMounted } from 'vue'
import { useDesigner } from '@/composables/useDesigner'
import type { DashboardComponent } from '@/types/dashboard'

const props = defineProps<{
  component: DashboardComponent
}>()

const { availableDataPoints, groupedDataPoints, updateComponent, fetchDataPoints } = useDesigner()

onMounted(() => {
  fetchDataPoints()
})

function updateProp(key: string, value: unknown) {
  updateComponent(props.component.id, {
    props: {
      ...props.component.props,
      [key]: value,
    },
  })
}

function handleDataPointChange(dpId: string) {
  const nextProps: Record<string, unknown> = {
    ...props.component.props,
    dataPoint: dpId,
  }
  if (dpId) {
    const dp = availableDataPoints.value.find((d) => d.dataPointId === dpId)
    const currentUnit = String(props.component.props.unit ?? '').trim()
    if (dp?.unit && (!currentUnit || currentUnit === '°C')) {
      nextProps.unit = dp.unit
    }
  }
  updateComponent(props.component.id, { props: nextProps })
}

function parseOptionalNumber(raw: string): number | undefined {
  const trimmed = raw.trim()
  if (trimmed === '') return undefined
  const num = Number(trimmed)
  return Number.isFinite(num) ? num : undefined
}
</script>

<template>
  <div class="marmot-config-stack">
    <div class="section-card">
      <div class="section-title">Gauge Settings</div>

      <div class="form-row">
        <label>Title</label>
        <input
          :value="component.props.title"
          placeholder="Metric Title"
          class="inspector-input"
          @input="updateProp('title', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="form-row">
        <label>Data Point (TimescaleDB / OPC UA)</label>
        <select
          :value="component.props.dataPoint || ''"
          class="inspector-select"
          @change="handleDataPointChange(($event.target as HTMLSelectElement).value)"
        >
          <option value="">-- Manual / Test Mode --</option>
          <optgroup
            v-for="group in groupedDataPoints"
            :key="group.machineId"
            :label="group.machineId ? `Machine: ${group.machineId}` : 'General / Other'"
          >
            <option
              v-for="dp in group.items"
              :key="dp.dataPointId"
              :value="dp.dataPointId"
            >
              {{ dp.dataPointName }} ({{ dp.dataType }}){{ dp.unit ? ' [' + dp.unit + ']' : '' }}
            </option>
          </optgroup>
          <option
            v-if="component.props.dataPoint && !availableDataPoints.some((d) => d.dataPointId === component.props.dataPoint)"
            :value="component.props.dataPoint"
          >
            {{ component.props.dataPoint }}
          </option>
        </select>
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label>Min</label>
          <input
            :value="component.props.min ?? 0"
            type="number"
            class="inspector-input"
            @input="updateProp('min', Number(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="field-item">
          <label>Max</label>
          <input
            :value="component.props.max ?? 100"
            type="number"
            class="inspector-input"
            @input="updateProp('max', Number(($event.target as HTMLInputElement).value))"
          />
        </div>
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label>Unit</label>
          <input
            :value="component.props.unit || ''"
            placeholder="°C, bar, rpm, %"
            class="inspector-input"
            @input="updateProp('unit', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div class="field-item">
          <label>Decimals</label>
          <input
            :value="component.props.decimals ?? 1"
            type="number"
            min="0"
            max="3"
            class="inspector-input"
            @input="updateProp('decimals', Math.max(0, Math.min(3, Number(($event.target as HTMLInputElement).value))))"
          />
        </div>
      </div>

      <div v-if="!component.props.dataPoint" class="form-row">
        <label>Test Value ({{ component.props.value ?? 0 }})</label>
        <input
          :value="component.props.value ?? 0"
          type="range"
          :min="component.props.min ?? 0"
          :max="component.props.max ?? 100"
          class="inspector-range"
          @input="updateProp('value', Number(($event.target as HTMLInputElement).value))"
        />
      </div>
    </div>

    <!-- Thresholds -->
    <div class="section-card">
      <div class="section-title">Color Thresholds</div>

      <div class="form-row">
        <label>Alarm Direction</label>
        <select
          :value="component.props.thresholdType ?? 'high-alarm'"
          class="inspector-select"
          @change="updateProp('thresholdType', ($event.target as HTMLSelectElement).value)"
        >
          <option value="high-alarm">High-Alarm (higher is worse)</option>
          <option value="low-alarm">Low-Alarm (lower is worse)</option>
        </select>
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label>Warning Threshold</label>
          <input
            :value="component.props.warnThreshold ?? ''"
            type="number"
            placeholder="Absolute Value (e.g. 100)"
            class="inspector-input"
            @input="updateProp('warnThreshold', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="field-item">
          <label>Alarm Threshold</label>
          <input
            :value="component.props.alarmThreshold ?? ''"
            type="number"
            placeholder="Absolute Value (e.g. 200)"
            class="inspector-input"
            @input="updateProp('alarmThreshold', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
      </div>
    </div>

    <!-- Card Background Styling -->
    <div class="section-card">
      <div class="section-title">Card Background</div>

      <div class="form-row">
        <label>Style</label>
        <select
          :value="(!component.props.backgroundColor || ['glass', 'transparent', 'glass-dark', 'glass-light'].includes(component.props.backgroundColor as string)) ? 'glass' : (['solid', 'surface'].includes(component.props.backgroundColor as string) ? 'solid' : 'custom')"
          class="inspector-select"
          @change="(e) => {
            const val = (e.target as HTMLSelectElement).value
            if (val === 'glass') updateProp('backgroundColor', 'glass')
            else if (val === 'solid') updateProp('backgroundColor', 'solid')
            else updateProp('backgroundColor', '#1e293b')
          }"
        >
          <option value="glass">Glass (Theme)</option>
          <option value="solid">Solid (Theme)</option>
          <option value="custom">Custom Color</option>
        </select>
      </div>

      <div
        v-if="component.props.backgroundColor && !['glass', 'solid', 'surface', 'transparent', 'glass-dark', 'glass-light'].includes(component.props.backgroundColor as string)"
        class="form-row"
      >
        <label>Custom Color</label>
        <div class="color-row">
          <input
            :value="component.props.backgroundColor"
            type="color"
            class="color-picker"
            @input="updateProp('backgroundColor', ($event.target as HTMLInputElement).value)"
          />
          <input
            :value="component.props.backgroundColor"
            type="text"
            class="inspector-input"
            placeholder="#1e293b or rgba(...)"
            @input="updateProp('backgroundColor', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.inspector-range {
  width: 100%;
  max-width: 100%;
  box-sizing: border-box;
  cursor: pointer;
}
</style>

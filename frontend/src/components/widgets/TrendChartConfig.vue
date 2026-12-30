<script setup lang="ts">
import { computed, onMounted } from 'vue'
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

function parseOptionalNumber(raw: string): number | undefined {
  const trimmed = raw.trim()
  if (trimmed === '') return undefined
  const num = Number(trimmed)
  return Number.isFinite(num) ? num : undefined
}

function asFinite(val: unknown): number | undefined {
  return typeof val === 'number' && Number.isFinite(val) ? val : undefined
}

const limitValidationWarning = computed<string | null>(() => {
  const lw = asFinite(props.component.props.lowerWarning)
  const uw = asFinite(props.component.props.upperWarning)
  const lc = asFinite(props.component.props.lowerCritical)
  const uc = asFinite(props.component.props.upperCritical)

  if (lw !== undefined && uw !== undefined && lw > uw) {
    return 'Lower warning should be below upper warning.'
  }
  if (lc !== undefined && uc !== undefined && lc > uc) {
    return 'Lower critical should be below upper critical.'
  }
  if (uw !== undefined && uc !== undefined && uw > uc) {
    return 'Upper warning should be below upper critical.'
  }
  if (lc !== undefined && lw !== undefined && lc > lw) {
    return 'Lower critical should be below lower warning.'
  }
  return null
})

const colorPresets = [
  { label: 'Cyan', color: '#0284c7' },
  { label: 'Emerald', color: '#10b981' },
  { label: 'Amber', color: '#f59e0b' },
  { label: 'Purple', color: '#8b5cf6' },
  { label: 'Rose', color: '#f43f5e' },
]
</script>

<template>
  <div class="marmot-config-stack">
    <div class="section-card">
      <div class="section-title">Telemetry Binding</div>

      <div class="form-row">
        <label>Title</label>
        <input
          :value="component.props.title ?? 'Trend Chart'"
          placeholder="Chart Title"
          class="inspector-input"
          @input="updateProp('title', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="form-row">
        <label>Data Point (TimescaleDB Historical)</label>
        <select
          :value="component.props.dataPoint || ''"
          class="inspector-select"
          @change="updateProp('dataPoint', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">-- Select Datapoint --</option>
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

      <div class="form-row">
        <label>Unit Override</label>
        <input
          :value="component.props.unit || ''"
          placeholder="e.g. °C, bar, rpm (leave empty to use tag unit)"
          class="inspector-input"
          @input="updateProp('unit', ($event.target as HTMLInputElement).value)"
        />
      </div>
    </div>

    <!-- Appearance -->
    <div class="section-card">
      <div class="section-title">Appearance & Scale</div>

      <div class="form-row">
        <label>Line Color</label>
        <div class="color-presets">
          <button
            v-for="p in colorPresets"
            :key="p.color"
            class="color-btn"
            :class="{ active: (component.props.lineColor || '#0284c7') === p.color }"
            :style="{ backgroundColor: p.color }"
            :title="p.label"
            @click="updateProp('lineColor', p.color)"
          />
          <input
            :value="component.props.lineColor || '#0284c7'"
            type="text"
            class="inspector-input hex-input"
            @input="updateProp('lineColor', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label>Area Gradient</label>
          <select
            :value="component.props.showArea !== false ? 'true' : 'false'"
            class="inspector-select"
            @change="updateProp('showArea', ($event.target as HTMLSelectElement).value === 'true')"
          >
            <option value="true">Enabled</option>
            <option value="false">Disabled</option>
          </select>
        </div>

        <div class="field-item">
          <label>Grid Lines</label>
          <select
            :value="component.props.showGrid !== false ? 'true' : 'false'"
            class="inspector-select"
            @change="updateProp('showGrid', ($event.target as HTMLSelectElement).value === 'true')"
          >
            <option value="true">Visible</option>
            <option value="false">Hidden</option>
          </select>
        </div>
      </div>

      <div class="form-row">
        <label>Curve Interpolation</label>
        <select
          :value="component.props.interpolation || 'linear'"
          class="inspector-select"
          @change="updateProp('interpolation', ($event.target as HTMLSelectElement).value)"
        >
          <option value="linear">Linear</option>
          <option value="cubic">Cubic Smooth (0.4)</option>
        </select>
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label>Min Scale (Optional)</label>
          <input
            :value="component.props.min ?? ''"
            type="number"
            placeholder="Auto"
            class="inspector-input"
            @input="updateProp('min', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="field-item">
          <label>Max Scale (Optional)</label>
          <input
            :value="component.props.max ?? ''"
            type="number"
            placeholder="Auto"
            class="inspector-input"
            @input="updateProp('max', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
      </div>
    </div>

    <!-- Threshold Limits -->
    <div class="section-card">
      <div class="section-title">Threshold Limits</div>

      <div class="grid-2x2">
        <div class="field-item">
          <label class="limit-label"><span class="limit-dot is-warning" />Lower Warning</label>
          <input
            :value="component.props.lowerWarning ?? ''"
            type="number"
            placeholder="None"
            class="inspector-input"
            @input="updateProp('lowerWarning', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="field-item">
          <label class="limit-label"><span class="limit-dot is-warning" />Upper Warning</label>
          <input
            :value="component.props.upperWarning ?? ''"
            type="number"
            placeholder="None"
            class="inspector-input"
            @input="updateProp('upperWarning', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label class="limit-label"><span class="limit-dot is-critical" />Lower Critical</label>
          <input
            :value="component.props.lowerCritical ?? ''"
            type="number"
            placeholder="None"
            class="inspector-input"
            @input="updateProp('lowerCritical', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
        <div class="field-item">
          <label class="limit-label"><span class="limit-dot is-critical" />Upper Critical</label>
          <input
            :value="component.props.upperCritical ?? ''"
            type="number"
            placeholder="None"
            class="inspector-input"
            @input="updateProp('upperCritical', parseOptionalNumber(($event.target as HTMLInputElement).value))"
          />
        </div>
      </div>

      <p class="limit-hint">Leave blank to disable a limit. Header highlights on breach.</p>
      <p v-if="limitValidationWarning" class="limit-warning">{{ limitValidationWarning }}</p>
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
        class="form-row"
        v-if="component.props.backgroundColor && !['glass', 'solid', 'surface', 'transparent', 'glass-dark', 'glass-light'].includes(component.props.backgroundColor as string)"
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
.limit-label {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.limit-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.limit-dot.is-warning {
  background-color: #f59e0b;
}

.limit-dot.is-critical {
  background-color: #ef4444;
}

.limit-hint {
  margin: 0;
  font-size: 11px;
  color: var(--app-text-muted);
}

.limit-warning {
  margin: 0;
  font-size: 11px;
  color: #f59e0b;
}
</style>

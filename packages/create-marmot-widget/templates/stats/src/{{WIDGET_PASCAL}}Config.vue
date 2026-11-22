<script setup lang="ts">
/**
 * Stats Card property inspector.
 * Uses ONLY host global CSS classes (zero custom CSS).
 */
interface DataPointMeta {
  dataPointId: string
  dataPointName?: string
  machineId?: string
  dataType?: string
  unit?: string
}

interface GroupedDataPoint {
  machineId?: string
  items: DataPointMeta[]
}

interface WidgetComponent {
  id: string
  props: Record<string, unknown>
}

const props = defineProps<{
  component: WidgetComponent
  dataPoints?: DataPointMeta[]
  groupedDataPoints?: GroupedDataPoint[]
}>()

const emit = defineEmits<{
  (e: 'update', updatedProps: Record<string, unknown>): void
}>()

function updateProp(key: string, value: unknown) {
  emit('update', { [key]: value })
}

function prop<T>(key: string, fallback: T): T {
  const value = props.component.props[key]
  return (value === undefined || value === null ? fallback : value) as T
}

/**
 * `<input type="color">` only accepts a `#rrggbb` colour; an empty string makes
 * the browser log a format warning. Normalise before binding.
 */
function colorValue(key: string, fallback = '#18181b'): string {
  const value = String(prop(key, ''))
  return /^#[0-9a-fA-F]{6}$/.test(value) ? value : fallback
}

function isKnownDataPoint(id: string): boolean {
  if (props.groupedDataPoints?.some((g) => g.items?.some((d) => d.dataPointId === id))) return true
  if (props.dataPoints?.some((d) => d.dataPointId === id)) return true
  return false
}

const timeRanges = [
  { value: '', label: '— Follow dashboard —' },
  { value: '15m', label: '15 minutes' },
  { value: '1h', label: '1 hour' },
  { value: '8h', label: '8 hours' },
  { value: '24h', label: '24 hours' },
  { value: '7d', label: '7 days' },
]
</script>

<template>
  <div class="marmot-config-stack">
    <!-- Section 1: Appearance -->
    <div class="section-card">
      <div class="section-title">Appearance</div>

      <div class="form-row">
        <label>Label</label>
        <input
          :value="prop('label', '')"
          class="inspector-input"
          placeholder="(data point name)"
          @input="updateProp('label', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="grid-2x2">
        <div class="field-item">
          <label>Unit override</label>
          <input
            :value="prop('unit', '')"
            class="inspector-input"
            placeholder="auto"
            @input="updateProp('unit', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div class="field-item">
          <label>Decimals</label>
          <select
            :value="String(prop('precision', 1))"
            class="inspector-select"
            @change="updateProp('precision', Number(($event.target as HTMLSelectElement).value))"
          >
            <option value="0">0</option>
            <option value="1">1</option>
            <option value="2">2</option>
            <option value="3">3</option>
          </select>
        </div>
      </div>

      <div class="form-row">
        <label>Background Color</label>
        <div class="color-row">
          <input
            :value="colorValue('backgroundColor')"
            type="color"
            class="color-picker"
            @input="updateProp('backgroundColor', ($event.target as HTMLInputElement).value)"
          />
          <input
            :value="prop('backgroundColor', '')"
            type="text"
            class="inspector-input"
            placeholder="empty = frosted glass"
            @input="updateProp('backgroundColor', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>
    </div>

    <!-- Section 2: Data -->
    <div class="section-card">
      <div class="section-title">Data</div>

      <div class="form-row">
        <label>Data Point</label>
        <select
          v-if="(groupedDataPoints && groupedDataPoints.length > 0) || (dataPoints && dataPoints.length > 0)"
          :value="String(prop('dataPoint', ''))"
          class="inspector-select"
          @change="updateProp('dataPoint', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">-- Select a data point --</option>
          <template v-if="groupedDataPoints && groupedDataPoints.length > 0">
            <optgroup
              v-for="group in groupedDataPoints"
              :key="group.machineId || 'general'"
              :label="group.machineId ? `Machine: ${group.machineId}` : 'General / Other'"
            >
              <option v-for="dp in group.items" :key="dp.dataPointId" :value="dp.dataPointId">
                {{ dp.dataPointName || dp.dataPointId }}{{ dp.unit ? ' [' + dp.unit + ']' : '' }}
              </option>
            </optgroup>
          </template>
          <template v-else-if="dataPoints">
            <option v-for="dp in dataPoints" :key="dp.dataPointId" :value="dp.dataPointId">
              {{ dp.dataPointName || dp.dataPointId }}{{ dp.unit ? ' [' + dp.unit + ']' : '' }}
            </option>
          </template>
          <option
            v-if="prop('dataPoint', '') && !isKnownDataPoint(String(prop('dataPoint', '')))"
            :value="String(prop('dataPoint', ''))"
          >
            {{ prop('dataPoint', '') }}
          </option>
        </select>
        <input
          v-else
          :value="String(prop('dataPoint', ''))"
          class="inspector-input"
          placeholder="e.g. Extruder1.Temperature"
          @input="updateProp('dataPoint', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="form-row">
        <label>Time Range</label>
        <select
          :value="String(prop('timeRange', ''))"
          class="inspector-select"
          @change="updateProp('timeRange', ($event.target as HTMLSelectElement).value)"
        >
          <option v-for="range in timeRanges" :key="range.value" :value="range.value">
            {{ range.label }}
          </option>
        </select>
      </div>
    </div>
  </div>
</template>

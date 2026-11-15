<script setup lang="ts">
/**
 * Alarm Bar property inspector.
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
 * `<input type="color">` only accepts a `#rrggbb` colour. Handing it an empty
 * string (or an `rgb(...)` value) makes the browser log:
 *   'The specified value "" does not conform to the required format.'
 * Normalise to a valid hex so the picker always has a displayable value.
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


</script>

<template>
  <div class="marmot-config-stack">
    <!-- Section 1: Appearance -->
    <div class="section-card">
      <div class="section-title">Appearance</div>

      <div class="form-row">
        <label>Label</label>
        <input :value="prop('label', 'Machine')" class="inspector-input" placeholder="Alarm Label"
          @input="updateProp('label', ($event.target as HTMLInputElement).value)" />
      </div>





      <div class="form-row">
        <label>Alarm Color</label>
        <div class="color-row">
          <input :value="colorValue('alarmColor', '#ef4444')" type="color" class="color-picker"
            @input="updateProp('alarmColor', ($event.target as HTMLInputElement).value)" />
          <input :value="prop('alarmColor', '#ef4444')" type="text" class="inspector-input"
            @input="updateProp('alarmColor', ($event.target as HTMLInputElement).value)" />
        </div>
      </div>

      <div class="form-row">
        <label>No Alarm Color</label>
        <div class="color-row">
          <input :value="colorValue('noAlarmColor', '#36966c')" type="color" class="color-picker"
            @input="updateProp('noAlarmColor', ($event.target as HTMLInputElement).value)" />
          <input :value="prop('noAlarmColor', '#36966c')" type="text" class="inspector-input"
            @input="updateProp('noAlarmColor', ($event.target as HTMLInputElement).value)" />
        </div>
      </div>

      <div class="form-row">
        <label>Fallback Background Color</label>
        <div class="color-row">
          <input :value="colorValue('defaultbackgroundColor')" type="color" class="color-picker"
            @input="updateProp('defaultbackgroundColor', ($event.target as HTMLInputElement).value)" />
          <input :value="prop('defaultbackgroundColor', '')" type="text" class="inspector-input"
            placeholder="empty = theme color"
            @input="updateProp('defaultbackgroundColor', ($event.target as HTMLInputElement).value)" />
        </div>
      </div>

    </div>



    <!-- Section 3: Behavior -->
    <div class="section-card">
      <div class="section-title">Behavior</div>

      <div class="form-row">
        <label>Data Point</label>
        <select v-if="(groupedDataPoints && groupedDataPoints.length > 0) || (dataPoints && dataPoints.length > 0)"
          :value="String(prop('dataPoint', ''))" class="inspector-select"
          @change="updateProp('dataPoint', ($event.target as HTMLSelectElement).value)">
          <option value="">-- Manual / Test Mode --</option>
          <template v-if="groupedDataPoints && groupedDataPoints.length > 0">
            <optgroup v-for="group in groupedDataPoints" :key="group.machineId || 'general'"
              :label="group.machineId ? `Machine: ${group.machineId}` : 'General / Other'">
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
          <option v-if="prop('dataPoint', '') && !isKnownDataPoint(String(prop('dataPoint', '')))"
            :value="String(prop('dataPoint', ''))">
            {{ prop('dataPoint', '') }}
          </option>
        </select>
        <input v-else :value="String(prop('dataPoint', ''))" class="inspector-input" placeholder="e.g. Line1.Counter"
          @input="updateProp('dataPoint', ($event.target as HTMLInputElement).value)" />
      </div>


      <div class="form-row">
        <label>No Alarm Datapoint Value</label>
        <input :value="String(prop('noAlarmValue', 0))" type="number" class="inspector-input"
          @input="updateProp('noAlarmValue', Number(($event.target as HTMLInputElement).value) || 0)" />
      </div>

      <div class="form-row">
        <label>Default Alarm Text</label>
        <input :value="String(prop('alarmText', 'Alarm Triggered'))" type="text" class="inspector-input"
          @input="updateProp('alarmText', ($event.target as HTMLInputElement).value)" />
      </div>


      <div class="form-row">
        <label>Default No Alarm Text</label>
        <input :value="String(prop('noAlarmText', 'Running'))" type="text" class="inspector-input"
          @input="updateProp('noAlarmText', ($event.target as HTMLInputElement).value)" />
      </div>


      <div class="form-row">
        <label>Default Not Connected Text</label>
        <input :value="String(prop('notConnectedText', 'Not Connected'))" type="text" class="inspector-input"
          @input="updateProp('notConnectedText', ($event.target as HTMLInputElement).value)" />
      </div>

    </div>
  </div>
</template>

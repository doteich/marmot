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
</script>

<template>
  <div class="marmot-config-stack">
    <div class="section-card">
      <div class="section-title">Signal Configuration</div>

      <div class="form-row">
        <label>Title</label>
        <input
          :value="component.props.title ?? 'Machine Status'"
          placeholder="Status Title"
          class="inspector-input"
          @input="updateProp('title', ($event.target as HTMLInputElement).value)"
        />
      </div>

      <div class="form-row">
        <label>Data Point (Tag / Status Code)</label>
        <select
          :value="component.props.dataPoint || ''"
          class="inspector-select"
          @change="updateProp('dataPoint', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">-- None (Manual Test State) --</option>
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
              {{ dp.dataPointName }} ({{ dp.dataType }})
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
          <label>Orientation</label>
          <select
            :value="component.props.orientation ?? 'vertical'"
            class="inspector-select"
            @change="updateProp('orientation', ($event.target as HTMLSelectElement).value)"
          >
            <option value="vertical">Vertical</option>
            <option value="horizontal">Horizontal</option>
          </select>
        </div>

        <div class="field-item">
          <label>Bulb Labels</label>
          <select
            :value="component.props.showLabels !== false ? 'true' : 'false'"
            class="inspector-select"
            @change="updateProp('showLabels', ($event.target as HTMLSelectElement).value === 'true')"
          >
            <option value="false">Hidden</option>
            <option value="true">Visible</option>
          </select>
        </div>
      </div>

      <div v-if="component.props.showLabels !== false" class="label-grid">
        <div class="field-item">
          <label class="color-label red-lbl">Red</label>
          <input
            :value="component.props.redLabel ?? 'ALARM'"
            class="inspector-input"
            @input="updateProp('redLabel', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div class="field-item">
          <label class="color-label yellow-lbl">Yellow</label>
          <input
            :value="component.props.yellowLabel ?? 'WARN'"
            class="inspector-input"
            @input="updateProp('yellowLabel', ($event.target as HTMLInputElement).value)"
          />
        </div>
        <div class="field-item">
          <label class="color-label green-lbl">Green</label>
          <input
            :value="component.props.greenLabel ?? 'RUN'"
            class="inspector-input"
            @input="updateProp('greenLabel', ($event.target as HTMLInputElement).value)"
          />
        </div>
      </div>
    </div>

    <!-- Rule Evaluation -->
    <div class="section-card">
      <div class="section-title">Evaluation Logic</div>

      <div class="form-row">
        <label>Mode</label>
        <select
          :value="component.props.ruleMode ?? 'discrete'"
          class="inspector-select"
          @change="updateProp('ruleMode', ($event.target as HTMLSelectElement).value)"
        >
          <option value="discrete">Discrete Values (Value Matching)</option>
          <option value="threshold">Numeric Thresholds (Ranges)</option>
        </select>
      </div>

      <!-- 1. Discrete Mapping Inputs -->
      <div v-if="(component.props.ruleMode || 'discrete') === 'discrete'" class="form-row-group">
        <div class="form-row">
          <label class="color-label red-lbl">Alarm / Red Match Values</label>
          <input
            :value="component.props.alarmValues ?? '0, false, 3, fault, stopped, alarm, error'"
            placeholder="e.g. 0, false, fault, stopped"
            class="inspector-input"
            @input="updateProp('alarmValues', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="form-row">
          <label class="color-label yellow-lbl">Warn / Yellow Match Values</label>
          <input
            :value="component.props.warnValues ?? '2, warn, warning, idle, manual'"
            placeholder="e.g. 2, warn, idle"
            class="inspector-input"
            @input="updateProp('warnValues', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="form-row">
          <label class="color-label green-lbl">Run / Green Match Values</label>
          <input
            :value="component.props.runValues ?? '1, true, run, running, auto, ok, good'"
            placeholder="e.g. 1, true, run, auto"
            class="inspector-input"
            @input="updateProp('runValues', ($event.target as HTMLInputElement).value)"
          />
        </div>

        <div class="form-row">
          <label>Fallback / No-Signal State</label>
          <select
            :value="component.props.defaultState || 'off'"
            class="inspector-select"
            @change="updateProp('defaultState', ($event.target as HTMLSelectElement).value)"
          >
            <option value="off">Off (All Bulbs Dim)</option>
            <option value="green">Green (Normal)</option>
            <option value="yellow">Yellow (Warning)</option>
            <option value="red">Red (Alarm)</option>
          </select>
        </div>
      </div>

      <!-- 2. Threshold Mapping Inputs -->
      <div v-else class="form-row-group">
        <div class="form-row">
          <label>Alarm Direction</label>
          <select
            :value="component.props.thresholdType || 'high-alarm'"
            class="inspector-select"
            @change="updateProp('thresholdType', ($event.target as HTMLSelectElement).value)"
          >
            <option value="high-alarm">High-Alarm (&gt;= Red, &gt;= Yellow)</option>
            <option value="low-alarm">Low-Alarm (&lt;= Red, &lt;= Yellow)</option>
          </select>
        </div>

        <div class="grid-2x2">
          <div class="field-item">
            <label class="color-label yellow-lbl">Yellow Threshold</label>
            <input
              :value="component.props.yellowThreshold ?? 50"
              type="number"
              class="inspector-input"
              @input="updateProp('yellowThreshold', Number(($event.target as HTMLInputElement).value))"
            />
          </div>
          <div class="field-item">
            <label class="color-label red-lbl">Red Threshold</label>
            <input
              :value="component.props.redThreshold ?? 80"
              type="number"
              class="inspector-input"
              @input="updateProp('redThreshold', Number(($event.target as HTMLInputElement).value))"
            />
          </div>
        </div>
      </div>

      <!-- Test Preview State (only when no data point is bound) -->
      <div v-if="!component.props.dataPoint" class="form-row">
        <label>Preview Test State</label>
        <div class="state-buttons">
          <button
            class="state-btn red"
            :class="{ active: (component.props.activeState ?? 'green') === 'red' }"
            @click="updateProp('activeState', 'red')"
          >
            Red
          </button>
          <button
            class="state-btn yellow"
            :class="{ active: (component.props.activeState ?? 'green') === 'yellow' }"
            @click="updateProp('activeState', 'yellow')"
          >
            Yellow
          </button>
          <button
            class="state-btn green"
            :class="{ active: (component.props.activeState ?? 'green') === 'green' }"
            @click="updateProp('activeState', 'green')"
          >
            Green
          </button>
          <button
            class="state-btn off"
            :class="{ active: (component.props.activeState ?? 'green') === 'off' }"
            @click="updateProp('activeState', 'off')"
          >
            Off
          </button>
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
.form-row-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.label-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 6px;
}

.color-label.red-lbl {
  color: #f87171;
}

.color-label.yellow-lbl {
  color: #fbbf24;
}

.color-label.green-lbl {
  color: #34d399;
}

.state-buttons {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 4px;
}

.state-btn {
  padding: 5px 4px;
  font-size: 11px;
  font-weight: 600;
  border-radius: 5px;
  border: 1px solid var(--app-border);
  background: var(--app-input-bg);
  color: var(--app-text-muted);
  cursor: pointer;
}

.state-btn.red.active {
  background: rgba(239, 68, 68, 0.25);
  border-color: #ef4444;
  color: #fca5a5;
}

.state-btn.yellow.active {
  background: rgba(245, 158, 11, 0.25);
  border-color: #f59e0b;
  color: #fcd34d;
}

.state-btn.green.active {
  background: rgba(16, 185, 129, 0.25);
  border-color: #10b981;
  color: #6ee7b7;
}

.state-btn.off.active {
  background: rgba(100, 116, 139, 0.25);
  border-color: #64748b;
  color: #e2e8f0;
}
</style>

<template>
  <v-card class="pa-4 h-100">
    <div class="d-flex align-center justify-space-between">
      <div class="d-flex align-center ga-2 text-medium-emphasis">
        <v-icon :icon="icon" size="20" />
        <span class="text-subtitle-2">{{ title }}</span>
      </div>
      <v-chip v-if="badge" size="x-small" :color="color" variant="tonal">{{ badge }}</v-chip>
    </div>
    <apexchart type="radialBar" :height="190" :options="options" :series="[safe]" />
    <div class="text-center text-body-2 text-medium-emphasis mt-n4">{{ subtitle }}</div>
  </v-card>
</template>

<script setup>
import { computed } from 'vue'
import { chartBase } from '../store'

const props = defineProps({
  title: String,
  icon: String,
  value: { type: Number, default: 0 },
  subtitle: String,
  suffix: { type: String, default: '%' },
  inverse: Boolean, // true : une valeur haute est bonne (score)
  empty: Boolean,
  badge: String,
})

const safe = computed(() => (props.empty ? 0 : Math.max(0, Math.min(100, props.value || 0))))

const color = computed(() => {
  if (props.empty) return 'grey'
  const v = props.inverse ? 100 - safe.value : safe.value
  return v >= 85 ? 'error' : v >= 65 ? 'warning' : 'success'
})
const hex = { error: '#ef5350', warning: '#ffb547', success: '#4caf7a', grey: '#5b6275' }

const options = computed(() =>
  chartBase({
    chart: { type: 'radialBar', sparkline: { enabled: true }, animations: { enabled: true, speed: 400 } },
    colors: [hex[color.value]],
    plotOptions: {
      radialBar: {
        startAngle: -125,
        endAngle: 125,
        hollow: { size: '64%' },
        track: { background: 'rgba(255,255,255,0.07)', strokeWidth: '100%' },
        dataLabels: {
          name: { show: false },
          value: {
            offsetY: 8,
            fontSize: '30px',
            fontWeight: 700,
            color: '#e8ebf2',
            formatter: (v) => (props.empty ? '—' : Math.round(v) + props.suffix),
          },
        },
      },
    },
    stroke: { lineCap: 'round' },
  }),
)
</script>

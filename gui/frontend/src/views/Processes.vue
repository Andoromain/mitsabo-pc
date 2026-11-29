<template>
  <v-row>
    <v-col cols="12">
      <v-card>
        <CardTitle title="Processus actifs" :subtitle="subtitle" icon="mdi-chip">
          <div class="d-flex align-center ga-3">
            <v-btn-toggle v-model="sortBy" mandatory density="compact" color="primary" variant="outlined" divided>
              <v-btn value="by_cpu" prepend-icon="mdi-chip">CPU</v-btn>
              <v-btn value="by_ram" prepend-icon="mdi-memory">Mémoire</v-btn>
              <v-btn value="by_io" prepend-icon="mdi-swap-vertical">Disque/Réseau</v-btn>
            </v-btn-toggle>
            <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_top_processes" @click="refresh('get_top_processes')" />
          </div>
        </CardTitle>
        <v-data-table :headers="headers" :items="rows" :loading="store.loading.get_top_processes" :items-per-page="15" item-value="pid">
          <template #item.name="{ item }">
            <div class="d-flex align-center ga-3 py-2">
              <v-avatar size="30" color="surface-variant" rounded="lg"><v-icon icon="mdi-application-outline" size="18" /></v-avatar>
              <div>
                <div class="font-weight-medium">{{ cleanName(item.name) }}</div>
                <div class="text-caption text-medium-emphasis text-truncate path">{{ item.path || '—' }}</div>
              </div>
            </div>
          </template>
          <template #item.cpu_pct="{ item }">
            <div class="d-flex align-center ga-2">
              <v-progress-linear :model-value="item.cpu_pct" :color="barColor(item.cpu_pct, 25, 50)" height="6" rounded class="bar" />
              <span class="text-body-2 text-no-wrap">{{ fmt(item.cpu_pct) }} %</span>
            </div>
          </template>
          <template #item.ram_mb="{ item }">
            <div class="d-flex align-center ga-2">
              <v-progress-linear :model-value="(item.ram_mb / maxRam) * 100" :color="barColor(item.ram_mb, 800, 1500)" height="6" rounded class="bar" />
              <span class="text-body-2 text-no-wrap">{{ fmt(item.ram_mb) }} Mo</span>
            </div>
          </template>
          <template #item.io_kbps="{ item }"><span class="text-no-wrap">{{ fmt(item.io_kbps) }} Ko/s</span></template>
          <template #item.actions="{ item }">
            <v-btn icon="mdi-close-octagon-outline" size="small" variant="text" color="error" :disabled="isProtected(item.name)" @click="kill(item)">
              <v-icon icon="mdi-close-octagon-outline" />
              <v-tooltip activator="parent" location="left">{{ isProtected(item.name) ? 'Processus système protégé' : 'Arrêter le processus' }}</v-tooltip>
            </v-btn>
          </template>
          <template #no-data>
            <EmptyState icon="mdi-chip" title="Aucune donnée" text="Cliquez sur actualiser pour mesurer les processus." />
          </template>
        </v-data-table>
      </v-card>
    </v-col>

    <v-col cols="12" md="6">
      <v-card class="h-100">
        <CardTitle title="Répartition de la mémoire" subtitle="10 plus gros consommateurs" icon="mdi-chart-donut" color="secondary" />
        <apexchart v-if="ramTop.length" type="donut" :height="320" :options="donutOptions" :series="ramTop.map((p) => p.ram_mb)" />
        <EmptyState v-else icon="mdi-chart-donut" title="Aucune donnée" />
      </v-card>
    </v-col>
    <v-col cols="12" md="6">
      <v-card class="h-100">
        <CardTitle title="Charge processeur" subtitle="Top 8 au moment de la mesure" icon="mdi-chart-bar" />
        <apexchart v-if="cpuTop.length" type="bar" :height="260" :options="barOptions" :series="[{ name: 'CPU', data: cpuTop.map((p) => p.cpu_pct) }]" />
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, refresh, ensure, runAction, fmt, chartBase } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

onMounted(() => ensure('get_top_processes'))

const sortBy = ref('by_cpu')
const data = computed(() => store.results.get_top_processes)
const rows = computed(() => data.value?.[sortBy.value] || [])
const subtitle = computed(() => (data.value ? `${data.value.process_count} processus en cours · mesure sur 1 seconde` : 'Pas encore mesuré'))
const maxRam = computed(() => Math.max(1, ...((data.value?.by_ram || []).map((p) => p.ram_mb))))

const headers = [
  { title: 'Processus', key: 'name', sortable: false },
  { title: 'PID', key: 'pid', width: 80 },
  { title: 'CPU', key: 'cpu_pct', width: 170 },
  { title: 'Mémoire', key: 'ram_mb', width: 190 },
  { title: 'E/S', key: 'io_kbps', width: 110 },
  { title: '', key: 'actions', sortable: false, width: 56 },
]

const PROTECTED = ['system', 'smss', 'csrss', 'wininit', 'winlogon', 'services', 'lsass', 'svchost', 'fontdrvhost', 'dwm', 'registry', 'memory compression', 'secure system', 'lsaiso', 'msmpeng']
const cleanName = (n) => (n || '').replace(/#\d+$/, '')
const isProtected = (n) => PROTECTED.includes(cleanName(n).toLowerCase())
const barColor = (v, warn, crit) => (v >= crit ? 'error' : v >= warn ? 'warning' : 'primary')

function kill(p) {
  runAction(
    'kill_process',
    { pid: p.pid, name: cleanName(p.name) },
    { title: `Arrêter ${cleanName(p.name)} ?`, text: "Le processus sera fermé de force. Les données non enregistrées de ce programme seront perdues. Il peut se relancer tout seul s'il est configuré pour.", refreshAfter: ['get_top_processes'] },
  )
}

const ramTop = computed(() => (data.value?.by_ram || []).slice(0, 10))
const cpuTop = computed(() => (data.value?.by_cpu || []).slice(0, 8))
const palette = ['#4f8cff', '#22c3a6', '#ffb547', '#ef5350', '#ab7cff', '#4fc3f7', '#ff8a65', '#9ccc65', '#f06292', '#90a4ae']

const donutOptions = computed(() =>
  chartBase({
    labels: ramTop.value.map((p) => cleanName(p.name)),
    colors: palette,
    stroke: { colors: ['#1a1d27'], width: 2 },
    legend: { position: 'bottom', labels: { colors: '#c7cdd9' } },
    plotOptions: { pie: { donut: { size: '68%', labels: { show: true, value: { color: '#e8ebf2', formatter: (v) => fmt(+v) + ' Mo' }, total: { show: true, label: 'Total', color: '#9aa3b5', formatter: (w) => fmt(w.globals.seriesTotals.reduce((a, b) => a + b, 0)) + ' Mo' } } } } },
    tooltip: { theme: 'dark', y: { formatter: (v) => fmt(v) + ' Mo' } },
  }),
)
const barOptions = computed(() =>
  chartBase({
    colors: ['#4f8cff'],
    plotOptions: { bar: { horizontal: true, borderRadius: 4, barHeight: '60%' } },
    xaxis: { categories: cpuTop.value.map((p) => cleanName(p.name)), labels: { formatter: (v) => v + ' %' } },
    tooltip: { theme: 'dark', y: { formatter: (v) => fmt(v) + ' %' } },
  }),
)
</script>

<style scoped>
.bar {
  max-width: 90px;
}
.path {
  max-width: 620px;
}
</style>

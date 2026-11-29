<template>
  <v-row>
    <v-col cols="12" lg="8">
      <v-card class="h-100">
        <CardTitle title="Mémoire vive" :subtitle="mem ? `${mem.total_gb} Go installés · ${mem.slots_used} / ${mem.slots_total ?? '?'} emplacements utilisés · max ${mem.max_capacity_gb ?? '?'} Go` : ''" icon="mdi-memory">
          <div class="d-flex ga-2">
            <v-btn variant="tonal" prepend-icon="mdi-refresh" :loading="store.loading.get_memory_info" @click="refresh('get_memory_info')">Actualiser</v-btn>
            <v-btn color="primary" variant="flat" prepend-icon="mdi-test-tube" :loading="store.loading.schedule_memory_test" @click="memtest">Tester la RAM</v-btn>
          </div>
        </CardTitle>
        <v-data-table :headers="memHeaders" :items="mem?.modules || []" hide-default-footer density="comfortable">
          <template #item.capacity_gb="{ item }"><v-chip size="small" color="primary" variant="tonal">{{ item.capacity_gb }} Go</v-chip></template>
          <template #item.speed="{ item }">{{ item.configured_mhz || item.speed_mhz ? (item.configured_mhz || item.speed_mhz) + ' MHz' : '—' }}</template>
        </v-data-table>
        <v-card-text v-if="mem">
          <div class="d-flex flex-wrap ga-6">
            <div>
              <div class="text-caption text-medium-emphasis">Mémoire engagée</div>
              <div class="text-body-1 font-weight-medium">{{ fmt(mem.commit_used_gb) }} / {{ fmt(mem.commit_limit_gb) }} Go</div>
            </div>
            <div v-for="p in mem.pagefiles" :key="p.path">
              <div class="text-caption text-medium-emphasis">Fichier d'échange {{ p.path }}</div>
              <div class="text-body-1 font-weight-medium">{{ fmt(p.used_mb) }} / {{ fmt(p.size_mb) }} Mo (pic {{ fmt(p.peak_mb) }})</div>
            </div>
          </div>
          <div class="text-subtitle-2 mt-4 mb-2">Tests mémoire Windows</div>
          <v-alert v-for="t in mem.memory_test_results" :key="t.date" :type="t.errors ? 'error' : 'success'" variant="tonal" density="compact" class="mb-2">
            {{ fmtDate(t.date) }} — {{ t.message }}
          </v-alert>
          <div v-if="!mem.memory_test_results?.length" class="text-body-2 text-medium-emphasis">Aucun test enregistré. « Tester la RAM » le programme au prochain redémarrage.</div>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" lg="4">
      <v-card class="mb-6">
        <CardTitle title="Batterie" icon="mdi-battery-heart-variant" color="success">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_battery" @click="refresh('get_battery')" />
        </CardTitle>
        <template v-if="bat?.present">
          <apexchart type="radialBar" :height="210" :options="batOptions" :series="[bat.health_pct || 0]" />
          <v-list density="compact" class="bg-transparent">
            <v-list-item title="Capacité d'origine" :subtitle="bat.design_mwh ? fmt(bat.design_mwh) + ' mWh' : '—'" />
            <v-list-item title="Capacité réelle" :subtitle="bat.full_charge_mwh ? fmt(bat.full_charge_mwh) + ' mWh' : '—'" />
            <v-list-item title="Cycles de charge" :subtitle="bat.cycle_count ?? '—'" />
            <v-list-item title="Charge actuelle" :subtitle="`${bat.charge_pct} % ${bat.on_ac ? '(secteur)' : ''}`" />
          </v-list>
          <v-card-actions class="px-4 pb-4">
            <v-btn block variant="tonal" prepend-icon="mdi-file-chart" :loading="store.loading.battery_report" @click="batteryReport">Rapport détaillé Windows</v-btn>
          </v-card-actions>
        </template>
        <EmptyState v-else icon="mdi-power-plug" title="Pas de batterie" text="PC fixe ou batterie non détectée." />
      </v-card>

      <v-card>
        <CardTitle title="Températures" icon="mdi-thermometer" color="error">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_temperatures" @click="refresh('get_temperatures')" />
        </CardTitle>
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="t in temps" :key="t.label" :title="t.label" :subtitle="t.kind">
            <template #append><v-chip :color="tempColor(t.c)" variant="tonal">{{ fmt(t.c) }} °C</v-chip></template>
          </v-list-item>
        </v-list>
        <v-card-text class="text-caption text-medium-emphasis">{{ temp?.note }}</v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" lg="6">
      <v-card class="h-100">
        <CardTitle title="Périphériques en erreur" :subtitle="`${drv?.problem_devices?.length ?? 0} périphérique(s)`" icon="mdi-alert-circle-outline" color="warning">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_drivers" @click="refresh('get_drivers')" />
        </CardTitle>
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="d in drv?.problem_devices || []" :key="d.device_id" :title="d.name" :subtitle="`${d.class || ''} · code ${d.code} : ${d.meaning || 'inconnu'}`" prepend-icon="mdi-alert" />
        </v-list>
        <EmptyState v-if="drv && !drv.problem_devices?.length" icon="mdi-check-decagram" title="Aucun périphérique en erreur" />
      </v-card>
    </v-col>
    <v-col cols="12" lg="6">
      <v-card class="h-100">
        <CardTitle title="Pilotes anciens (plus de 5 ans)" subtitle="Hors pilotes Microsoft" icon="mdi-update" color="info" />
        <v-data-table :headers="oldHeaders" :items="drv?.old_drivers || []" :items-per-page="8" density="compact" />
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { store, refresh, ensure, runAction, fmt, fmtDate, chartBase, notify } from '../store'
import { api } from '../api'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

onMounted(() => ensure('get_memory_info', 'get_battery', 'get_temperatures', 'get_drivers'))

const mem = computed(() => store.results.get_memory_info)
const bat = computed(() => store.results.get_battery)
const temp = computed(() => store.results.get_temperatures)
const drv = computed(() => store.results.get_drivers)

const memHeaders = [
  { title: 'Emplacement', key: 'slot' },
  { title: 'Capacité', key: 'capacity_gb' },
  { title: 'Type', key: 'type' },
  { title: 'Fréquence', key: 'speed' },
  { title: 'Fabricant', key: 'manufacturer' },
  { title: 'Référence', key: 'part_number' },
]
const oldHeaders = [
  { title: 'Périphérique', key: 'device' },
  { title: 'Éditeur', key: 'provider' },
  { title: 'Version', key: 'version' },
  { title: 'Date', key: 'date' },
]

const temps = computed(() => {
  const t = temp.value
  if (!t) return []
  return [
    ...(t.acpi_zones || []).map((z) => ({ label: 'Zone thermique ' + (z.zone || '').split('\\').pop(), kind: 'ACPI (approximation CPU)', c: z.celsius })),
    ...(t.disks || []).map((d) => ({ label: d.disk, kind: 'Disque', c: d.celsius })),
    ...(t.gpus || []).map((g) => ({ label: g.name, kind: `GPU · charge ${g.load_pct} %`, c: g.celsius })),
  ]
})
const tempColor = (c) => (c >= 85 ? 'error' : c >= 70 ? 'warning' : 'success')

const batOptions = computed(() => {
  const h = bat.value?.health_pct || 0
  return chartBase({
    chart: { type: 'radialBar', sparkline: { enabled: true } },
    colors: [h < 40 ? '#ef5350' : h < 60 ? '#ffb547' : '#4caf7a'],
    plotOptions: { radialBar: { hollow: { size: '62%' }, track: { background: 'rgba(255,255,255,0.07)' }, dataLabels: { name: { show: true, offsetY: 24, color: '#9aa3b5', fontSize: '13px' }, value: { offsetY: -12, fontSize: '28px', fontWeight: 700, color: '#e8ebf2', formatter: (v) => Math.round(v) + ' %' } } } },
    labels: ['Santé'],
    stroke: { lineCap: 'round' },
  })
})

function memtest() {
  runAction('schedule_memory_test', {}, { title: 'Programmer le test de la RAM ?', text: "L'outil de diagnostic de la mémoire Windows se lancera au prochain redémarrage (10 à 30 minutes). Le résultat apparaîtra ici après le redémarrage." })
}
async function batteryReport() {
  const r = await api.RunTool('battery_report', {})
  if (r.status === 'ok') {
    const p = (r.data.output || '').split('\n').pop()
    notify('Rapport batterie enregistré')
    api.OpenPath(p).catch(() => {})
  } else notify(r.error || 'Rapport impossible', 'error')
}
</script>

<template>
  <v-row>
    <v-col cols="12" md="6" lg="3">
      <Gauge title="Processeur" icon="mdi-chip" :value="last.cpu" :subtitle="sys ? sys.cpu : 'Temps réel'" badge="Live" />
    </v-col>
    <v-col cols="12" md="6" lg="3">
      <Gauge title="Mémoire" icon="mdi-memory" :value="last.ram" :subtitle="`${fmt(last.ram_used_gb)} / ${fmt(last.ram_total_gb)} Go utilisés`" badge="Live" />
    </v-col>
    <v-col cols="12" md="6" lg="3">
      <Gauge title="Disque système" icon="mdi-harddisk" :value="diskUsed" :subtitle="`${fmt(last.disk_free_gb)} Go libres sur ${fmt(last.disk_total_gb)} Go`" />
    </v-col>
    <v-col cols="12" md="6" lg="3">
      <Gauge title="Indice de santé" icon="mdi-heart-pulse" :value="store.summary.score ?? 0" :empty="store.summary.score === null" suffix="" inverse :subtitle="scoreText" />
    </v-col>

    <v-col cols="12" lg="8">
      <v-card class="h-100">
        <CardTitle title="Activité en temps réel" subtitle="Processeur et mémoire, 90 dernières secondes" icon="mdi-chart-areaspline" />
        <apexchart type="area" :height="290" :options="liveOptions" :series="liveSeries" class="px-2" />
      </v-card>
    </v-col>

    <v-col cols="12" lg="4">
      <v-card class="h-100">
        <CardTitle title="Ce PC" icon="mdi-desktop-tower-monitor" color="secondary" />
        <v-list v-if="sys" density="compact" class="bg-transparent">
          <v-list-item v-for="row in sysRows" :key="row.label" :prepend-icon="row.icon">
            <v-list-item-subtitle>{{ row.label }}</v-list-item-subtitle>
            <v-list-item-title class="text-wrap">{{ row.value }}</v-list-item-title>
          </v-list-item>
        </v-list>
        <EmptyState v-else icon="mdi-stethoscope" title="Aucune donnée" text="Lancez un diagnostic complet.">
          <v-btn color="primary" variant="tonal" :loading="store.diag.running" @click="runDiagnostic">Diagnostic complet</v-btn>
        </EmptyState>
      </v-card>
    </v-col>

    <v-col cols="12" lg="7">
      <v-card class="h-100">
        <CardTitle title="Constats" :subtitle="alertsSubtitle" icon="mdi-clipboard-check-outline" color="warning">
          <div class="d-flex ga-2">
            <v-chip v-for="c in counts" :key="c.label" :color="c.color" size="small" variant="tonal">{{ c.n }} {{ c.label }}</v-chip>
          </div>
        </CardTitle>
        <v-card-text>
          <template v-if="store.summary.alerts.length">
            <v-alert
              v-for="(a, i) in store.summary.alerts"
              :key="i"
              :type="levelColor(a.level)"
              :icon="levelIcon(a.level)"
              variant="tonal"
              density="compact"
              class="mb-2"
            >
              <div class="font-weight-medium">{{ a.area }} — {{ a.text }}</div>
              <div v-if="a.advice" class="text-body-2 text-medium-emphasis">{{ a.advice }}</div>
            </v-alert>
          </template>
          <EmptyState v-else-if="store.summary.score === null" icon="mdi-magnify-scan" title="Pas encore de diagnostic" text="Les constats apparaîtront ici après l'analyse." />
          <EmptyState v-else icon="mdi-check-decagram" title="Aucun problème détecté" />
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" lg="5">
      <v-card class="h-100">
        <CardTitle title="Diagnostic" :subtitle="diagSubtitle" icon="mdi-format-list-checks" color="info" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="(s, i) in steps" :key="i">
            <template #prepend>
              <v-progress-circular v-if="s.status === 'running'" indeterminate size="20" width="2" color="primary" class="mr-8" />
              <v-icon v-else :icon="stepIcon(s.status)" :color="stepColor(s.status)" />
            </template>
            <v-list-item-title>{{ s.label }}</v-list-item-title>
            <template #append>
              <span class="text-caption text-medium-emphasis">{{ s.duration ? fmt(s.duration) + ' s' : '' }}</span>
            </template>
          </v-list-item>
        </v-list>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed } from 'vue'
import { store, fmt, levelColor, levelIcon, chartBase, runDiagnostic } from '../store'
import Gauge from '../components/Gauge.vue'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

const DIAG_LABELS = ['Informations système', 'Processus gourmands', 'Programmes au démarrage', 'Disques', 'Espace récupérable', 'Erreurs du journal', 'Services arrêtés', 'Performance du démarrage', 'Mises à jour et sécurité', "Mode d'alimentation", 'Réseau']
const DIAG_TOOLS = ['get_system_info', 'get_top_processes', 'get_startup_items', 'get_disk_info', 'get_cleanup_estimate', 'get_event_errors', 'get_failed_services', 'get_boot_performance', 'get_updates_security', 'get_power_plan', 'get_network_info']

const last = computed(() => store.live[store.live.length - 1] || {})
const diskUsed = computed(() => (last.value.disk_total_gb ? (1 - last.value.disk_free_gb / last.value.disk_total_gb) * 100 : 0))
const sys = computed(() => store.results.get_system_info)

const sysRows = computed(() => {
  const s = sys.value
  return [
    { label: 'Système', value: `${s.os} (build ${s.build})`, icon: 'mdi-microsoft-windows' },
    { label: 'Modèle', value: `${s.manufacturer} ${s.model}`, icon: 'mdi-laptop' },
    { label: 'Processeur', value: `${s.cpu} · ${s.cores} cœurs / ${s.threads} threads`, icon: 'mdi-chip' },
    { label: 'Mémoire', value: `${fmt(s.ram_total_gb)} Go`, icon: 'mdi-memory' },
    { label: 'Allumé depuis', value: s.uptime_hours >= 48 ? `${fmt(s.uptime_hours / 24)} jours` : `${fmt(s.uptime_hours)} h`, icon: 'mdi-timer-outline' },
    { label: 'Utilisateur', value: `${s.user}${s.is_admin ? ' (administrateur)' : ''}`, icon: 'mdi-account-outline' },
  ]
})

const counts = computed(() => {
  const a = store.summary.alerts || []
  return [
    { label: 'critique(s)', n: a.filter((x) => x.level === 2).length, color: 'error' },
    { label: 'attention', n: a.filter((x) => x.level === 1).length, color: 'warning' },
    { label: 'info', n: a.filter((x) => x.level === 0).length, color: 'info' },
  ].filter((c) => c.n > 0)
})

const scoreText = computed(() => {
  const s = store.summary.score
  if (s === null) return 'Lancez un diagnostic'
  return s >= 85 ? 'Bon état général' : s >= 60 ? 'Quelques points à corriger' : 'Intervention nécessaire'
})
const alertsSubtitle = computed(() => (store.summary.score === null ? 'En attente du diagnostic' : `${store.summary.alerts.length} constat(s) automatique(s)`))

const steps = computed(() =>
  DIAG_TOOLS.map((t, i) => {
    const s = store.diag.steps[i]
    if (s) return s
    return { label: DIAG_LABELS[i], status: store.results[t] ? 'ok' : 'pending' }
  }),
)
const diagSubtitle = computed(() => {
  const done = steps.value.filter((s) => s.status === 'ok').length
  return store.diag.running ? `Analyse en cours… ${done}/${DIAG_TOOLS.length}` : `${done}/${DIAG_TOOLS.length} contrôles effectués`
})
const stepIcon = (s) => ({ ok: 'mdi-check-circle', erreur: 'mdi-close-circle', pending: 'mdi-circle-outline' })[s] || 'mdi-circle-outline'
const stepColor = (s) => ({ ok: 'success', erreur: 'error' })[s] || 'grey'

const liveSeries = computed(() => [
  { name: 'Processeur', data: store.live.map((s) => [s.t, s.cpu]) },
  { name: 'Mémoire', data: store.live.map((s) => [s.t, s.ram]) },
])
const liveOptions = chartBase({
  chart: { type: 'area', animations: { enabled: false }, zoom: { enabled: false } },
  colors: ['#4f8cff', '#22c3a6'],
  stroke: { curve: 'smooth', width: 2 },
  fill: { type: 'gradient', gradient: { shadeIntensity: 1, opacityFrom: 0.35, opacityTo: 0.02, stops: [0, 95] } },
  xaxis: { type: 'datetime', labels: { datetimeUTC: false, format: 'HH:mm:ss' }, axisBorder: { show: false }, axisTicks: { show: false } },
  yaxis: { min: 0, max: 100, tickAmount: 4, labels: { formatter: (v) => Math.round(v) + ' %' } },
  legend: { position: 'top', horizontalAlign: 'right', labels: { colors: '#c7cdd9' } },
  tooltip: { theme: 'dark', x: { format: 'HH:mm:ss' }, y: { formatter: (v) => fmt(v) + ' %' } },
})
</script>

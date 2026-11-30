<template>
  <v-app>
    <v-navigation-drawer permanent :width="272" color="surface" border="e">
      <v-list-item class="py-5 px-5" lines="two">
        <template #prepend>
          <v-avatar color="primary" variant="tonal" rounded="lg" size="42">
            <v-icon icon="mdi-shield-check" size="26" />
          </v-avatar>
        </template>
        <v-list-item-title class="text-h6 font-weight-bold">Mitsabo PC</v-list-item-title>
        <v-list-item-subtitle>Maintenance Windows</v-list-item-subtitle>
      </v-list-item>

      <v-divider />

      <v-list nav density="comfortable" color="primary" class="px-3 py-3">
        <template v-for="item in nav" :key="item.value">
          <v-list-subheader v-if="item.header" class="text-uppercase text-caption font-weight-bold">{{ item.header }}</v-list-subheader>
          <v-list-item v-else :prepend-icon="item.icon" :title="item.title" :active="store.view === item.value" rounded="lg" @click="store.view = item.value">
            <template v-if="item.value === 'dashboard' && alertCount" #append>
              <v-badge :content="alertCount" :color="hasCritical ? 'error' : 'warning'" inline />
            </template>
          </v-list-item>
        </template>
      </v-list>

      <template #append>
        <v-divider />
        <div class="pa-4 d-flex flex-column ga-2">
          <v-chip v-if="isDemo()" color="info" variant="tonal" size="small" prepend-icon="mdi-test-tube">Mode démonstration</v-chip>
          <v-chip v-if="store.info.dry_run" color="warning" variant="tonal" size="small" prepend-icon="mdi-shield-off-outline">Simulation active</v-chip>
          <div class="text-caption text-medium-emphasis">Version {{ store.info.version }}</div>
        </div>
      </template>
    </v-navigation-drawer>

    <v-app-bar flat color="background" border="b" height="68">
      <v-app-bar-title>
        <div class="d-flex align-center ga-3">
          <span class="text-h6 font-weight-medium">{{ currentTitle }}</span>
        </div>
      </v-app-bar-title>
      <template #append>
        <div class="d-flex align-center ga-3 pr-4">
          <v-chip prepend-icon="mdi-desktop-tower-monitor" variant="tonal" class="d-none d-xl-flex">{{ store.info.machine }}</v-chip>
          <v-switch v-model="dry" color="warning" label="Simulation" hide-details density="compact" inset class="mr-2" />
          <v-btn variant="text" prepend-icon="mdi-restart" class="d-none d-lg-flex" @click="newIntervention">Nouvelle intervention</v-btn>
          <v-btn variant="text" icon="mdi-restart" class="d-lg-none" @click="newIntervention">
            <v-icon icon="mdi-restart" />
            <v-tooltip activator="parent" location="bottom">Nouvelle intervention</v-tooltip>
          </v-btn>
          <v-btn color="primary" variant="flat" prepend-icon="mdi-stethoscope" :loading="store.diag.running" @click="runDiagnostic">Diagnostic complet</v-btn>
        </div>
      </template>
      <v-progress-linear :active="store.diag.running" :model-value="diagProgress" color="primary" absolute location="bottom" height="3" />
    </v-app-bar>

    <v-main>
      <v-container fluid class="pa-6">
        <component :is="views[store.view]" />
      </v-container>
    </v-main>

    <ConfirmDialog />
    <v-snackbar v-model="store.snack.show" :color="store.snack.color" location="bottom right" timeout="3500">{{ store.snack.text }}</v-snackbar>
  </v-app>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { store, runDiagnostic, refreshInfo, refreshSummary } from './store'
import { api, isDemo } from './api'
import ConfirmDialog from './components/ConfirmDialog.vue'
import Dashboard from './views/Dashboard.vue'
import Processes from './views/Processes.vue'
import Startup from './views/Startup.vue'
import Storage from './views/Storage.vue'
import Disks from './views/Disks.vue'
import Hardware from './views/Hardware.vue'
import Crashes from './views/Crashes.vue'
import Security from './views/Security.vue'
import Network from './views/Network.vue'
import Sysinternals from './views/Sysinternals.vue'
import Maintenance from './views/Maintenance.vue'
import Apps from './views/Apps.vue'
import Assistant from './views/Assistant.vue'
import Reports from './views/Reports.vue'
import Settings from './views/Settings.vue'

const views = { dashboard: Dashboard, processes: Processes, startup: Startup, storage: Storage, disks: Disks, hardware: Hardware, crashes: Crashes, security: Security, network: Network, sysinternals: Sysinternals, maintenance: Maintenance, apps: Apps, assistant: Assistant, reports: Reports, settings: Settings }

const nav = [
  { header: 'Analyse' },
  { value: 'dashboard', title: 'Tableau de bord', icon: 'mdi-view-dashboard-outline' },
  { value: 'processes', title: 'Processus', icon: 'mdi-chip' },
  { value: 'startup', title: 'Démarrage', icon: 'mdi-rocket-launch-outline' },
  { value: 'disks', title: 'Santé des disques', icon: 'mdi-harddisk' },
  { value: 'storage', title: 'Stockage & nettoyage', icon: 'mdi-broom' },
  { value: 'hardware', title: 'Matériel', icon: 'mdi-memory' },
  { value: 'crashes', title: 'Écrans bleus', icon: 'mdi-monitor-off' },
  { value: 'security', title: 'Sécurité & journaux', icon: 'mdi-shield-search' },
  { value: 'network', title: 'Réseau', icon: 'mdi-lan' },
  { value: 'sysinternals', title: 'Sysinternals', icon: 'mdi-toolbox-outline' },
  { header: 'Intervention' },
  { value: 'maintenance', title: 'Maintenance', icon: 'mdi-wrench-outline' },
  { value: 'apps', title: 'Logiciels', icon: 'mdi-package-down' },
  { value: 'assistant', title: 'Assistant IA', icon: 'mdi-robot-outline' },
  { value: 'reports', title: 'Rapports', icon: 'mdi-file-chart-outline' },
  { value: 'settings', title: 'Paramètres', icon: 'mdi-cog-outline' },
]

const currentTitle = computed(() => nav.find((n) => n.value === store.view)?.title || '')
const alertCount = computed(() => store.summary.alerts?.filter((a) => a.level > 0).length || 0)
const hasCritical = computed(() => store.summary.alerts?.some((a) => a.level === 2))
const diagProgress = computed(() => (store.diag.steps.filter((s) => s && s.status !== 'running').length / store.diag.total) * 100)

const dry = computed({
  get: () => !!store.info.dry_run,
  set: async (v) => {
    await api.SetDryRun(v)
    await refreshInfo()
  },
})

// Option --diag : diagnostic complet dès l'ouverture.
onMounted(async () => {
  await refreshInfo()
  if (store.info.auto_diag && !store.diag.running) runDiagnostic()
})

async function newIntervention() {
  await api.NewIntervention()
  store.results = {}
  store.diag = { running: false, total: store.diagTools.length, steps: [] }
  await refreshSummary()
}
</script>

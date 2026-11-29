<template>
  <v-row>
    <v-col cols="12" lg="8">
      <v-card class="mb-6">
        <CardTitle title="Évolution de ce PC" :subtitle="history.length > 1 ? `${history.length} interventions enregistrées` : 'La courbe apparaît à partir de 2 interventions'" icon="mdi-chart-line" />
        <apexchart v-if="history.length > 1" type="line" :height="300" :options="trendOptions" :series="trendSeries" class="px-2" />
        <EmptyState v-else icon="mdi-chart-timeline-variant" title="Pas encore d'historique" text="Chaque rapport enregistré sur la clé alimente cette courbe." />
      </v-card>
      <v-card>
        <CardTitle title="Interventions" icon="mdi-history" color="secondary" />
        <v-data-table :headers="headers" :items="history" hide-default-footer>
          <template #item.date="{ item }">{{ fmtDate(item.date) }}</template>
          <template #item.alerts="{ item }">
            <div class="d-flex ga-1">
              <v-chip v-for="l in [2, 1, 0]" v-show="count(item, l)" :key="l" size="small" :color="levelColor(l)" variant="tonal">{{ count(item, l) }}</v-chip>
            </div>
          </template>
          <template #item.actions="{ item }">{{ item.actions?.length || 0 }}</template>
        </v-data-table>
      </v-card>
    </v-col>
    <v-col cols="12" lg="4">
      <v-card class="mb-6">
        <CardTitle title="Rapport de l'intervention" icon="mdi-file-document-outline" color="success" />
        <v-card-text>
          Génère un rapport HTML (constats, actions, mesures détaillées) dans le dossier <code>rapports</code> de la clé, à remettre au client ou à imprimer.
        </v-card-text>
        <v-card-actions class="px-4 pb-4 d-flex flex-column ga-2">
          <v-btn block color="success" variant="flat" prepend-icon="mdi-file-plus-outline" :loading="saving" @click="save">Générer le rapport</v-btn>
          <v-btn block variant="tonal" prepend-icon="mdi-folder-open-outline" @click="api.OpenPath('')">Ouvrir le dossier des rapports</v-btn>
        </v-card-actions>
      </v-card>
      <v-card>
        <CardTitle title="Rapports enregistrés" icon="mdi-file-chart-outline" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="f in files" :key="f" :title="f.split(/[\\/]/).pop()" prepend-icon="mdi-language-html5" @click="api.OpenPath(f)" />
        </v-list>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { fmtDate, levelColor, chartBase, notify } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

const history = ref([])
const files = ref([])
const saving = ref(false)

async function load() {
  history.value = await api.History()
  files.value = (await api.ReportFiles()) || []
}
onMounted(load)

async function save() {
  saving.value = true
  try {
    const p = await api.SaveReport()
    notify('Rapport enregistré : ' + p.split(/[\\/]/).pop())
    await load()
    api.OpenPath(p).catch(() => {})
  } catch (e) {
    notify(String(e), 'error')
  } finally {
    saving.value = false
  }
}

const headers = [
  { title: 'Date', key: 'date' },
  { title: 'Mode', key: 'mode' },
  { title: 'Constats', key: 'alerts', sortable: false },
  { title: 'Actions', key: 'actions', sortable: false },
]
const count = (s, l) => (s.alerts || []).filter((a) => a.level === l).length

const ordered = computed(() => [...history.value].reverse())
const trendSeries = computed(() => [
  { name: 'RAM utilisée (%)', data: ordered.value.map((s) => s.metrics?.ram_used_pct ?? null) },
  { name: 'Espace libre C: (Go)', data: ordered.value.map((s) => s.metrics?.system_free_gb ?? null) },
  { name: 'Programmes au démarrage', data: ordered.value.map((s) => s.metrics?.startup_enabled ?? null) },
])
const trendOptions = computed(() =>
  chartBase({
    colors: ['#4f8cff', '#22c3a6', '#ffb547'],
    stroke: { curve: 'smooth', width: 3 },
    markers: { size: 5 },
    xaxis: { categories: ordered.value.map((s) => fmtDate(s.date)) },
    legend: { position: 'top', labels: { colors: '#c7cdd9' } },
  }),
)
</script>

<template>
  <v-row>
    <v-col v-for="v in volumes" :key="v.drive" cols="12" md="6" lg="4">
      <v-card class="pa-5 h-100">
        <div class="d-flex align-center ga-4">
          <v-progress-circular :model-value="100 - v.free_pct" :color="volColor(v)" size="92" width="10">
            <div class="text-center">
              <div class="text-h6 font-weight-bold">{{ 100 - v.free_pct }} %</div>
              <div class="text-caption text-medium-emphasis">utilisé</div>
            </div>
          </v-progress-circular>
          <div class="flex-grow-1">
            <div class="d-flex align-center ga-2">
              <v-icon icon="mdi-harddisk" />
              <span class="text-h6 font-weight-bold">{{ v.drive }}</span>
              <span class="text-medium-emphasis">{{ v.label }}</span>
            </div>
            <div class="text-body-2 mt-1">{{ fmt(v.free_gb) }} Go libres sur {{ fmt(v.size_gb) }} Go</div>
            <v-chip size="small" variant="tonal" class="mt-2">{{ v.fs }}</v-chip>
          </div>
        </div>
      </v-card>
    </v-col>

    <v-col cols="12" xl="8">
      <v-card class="h-100">
        <CardTitle title="Disques physiques" subtitle="Type, santé et usure (données SMART)" icon="mdi-harddisk-plus" color="secondary">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_disk_info" @click="refresh('get_disk_info')" />
        </CardTitle>
        <v-data-table :headers="headers" :items="disk?.physical || []" hide-default-footer>
          <template #item.media="{ item }">
            <v-chip size="small" :color="item.media === 'HDD' ? 'warning' : item.media === 'SSD' ? 'success' : 'default'" variant="tonal">{{ mediaLabel(item.media) }}</v-chip>
          </template>
          <template #item.health="{ item }">
            <v-chip size="small" :color="item.health === 'Healthy' ? 'success' : 'error'" :prepend-icon="item.health === 'Healthy' ? 'mdi-check' : 'mdi-alert'" variant="tonal">
              {{ item.health === 'Healthy' ? 'Bonne santé' : item.health }}
            </v-chip>
          </template>
          <template #item.temperature_c="{ item }">{{ item.temperature_c ? item.temperature_c + ' °C' : '—' }}</template>
          <template #item.wear_pct="{ item }">{{ item.wear_pct ? item.wear_pct + ' %' : '—' }}</template>
          <template #item.read_errors="{ item }">{{ item.read_errors ?? '—' }}</template>
        </v-data-table>
        <v-card-text v-if="hasHdd">
          <v-alert type="warning" variant="tonal" density="compact" icon="mdi-speedometer-slow">
            Disque mécanique (HDD) détecté : c'est la première cause de lenteur. Un SSD changera bien plus les choses que n'importe quel nettoyage.
          </v-alert>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" xl="4">
      <v-card class="h-100">
        <CardTitle title="Espace récupérable" :subtitle="`${fmt(selectedTotal)} Mo sélectionnés`" icon="mdi-broom" color="success">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_cleanup_estimate" @click="refresh('get_cleanup_estimate')" />
        </CardTitle>
        <apexchart v-if="clean && total > 0" type="donut" :height="230" :options="donutOptions" :series="cats.map((c) => clean[c.key])" />
        <EmptyState v-else-if="clean" icon="mdi-check-circle-outline" title="Rien à nettoyer" />
        <v-card-text>
          <v-checkbox v-for="c in cats" :key="c.key" v-model="selected" :value="c.target" density="compact" hide-details :color="c.warn ? 'warning' : 'primary'">
            <template #label>
              <div class="d-flex justify-space-between w-100">
                <span>{{ c.label }}<v-chip v-if="c.warn" size="x-small" color="warning" variant="tonal" class="ml-2">{{ c.warn }}</v-chip></span>
                <span class="text-medium-emphasis ml-4">{{ fmt(clean?.[c.key]) }} Mo</span>
              </div>
            </template>
          </v-checkbox>
          <v-btn block color="success" variant="flat" class="mt-4" prepend-icon="mdi-broom" :disabled="!selected.length" :loading="store.loading.clean_temp" @click="cleanNow">Nettoyer la sélection</v-btn>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12">
      <v-card>
        <CardTitle title="Plus gros dossiers" :subtitle="folders ? `${fmt(folders.total_gb)} Go analysés dans ${folders.root} en ${folders.duration_s} s${folders.partial ? ' (analyse partielle)' : ''}` : 'Trouver ce qui remplit le disque'" icon="mdi-folder-search-outline" color="info">
          <div class="d-flex align-center ga-3">
            <v-text-field v-model="folderPath" label="Dossier" hide-details density="compact" class="path-field" />
            <v-btn color="info" variant="flat" prepend-icon="mdi-magnify" :loading="store.loading.get_folder_sizes" @click="refresh('get_folder_sizes', { path: folderPath })">Analyser</v-btn>
          </div>
        </CardTitle>
        <v-row v-if="folders" class="pa-2">
          <v-col cols="12" lg="6">
            <apexchart type="bar" :height="380" :options="folderOptions" :series="[{ name: 'Taille', data: topFolders.map((f) => f.size_gb) }]" />
          </v-col>
          <v-col cols="12" lg="6">
            <v-data-table :headers="folderHeaders" :items="folders.largest" :items-per-page="10" density="compact">
              <template #item.size_gb="{ item }"><span class="text-no-wrap">{{ fmt(item.size_gb) }} Go</span></template>
            </v-data-table>
          </v-col>
        </v-row>
        <EmptyState v-else icon="mdi-folder-search-outline" title="Pas encore analysé" text="L'analyse est limitée à 2 minutes." />
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, refresh, ensure, runAction, fmt, chartBase } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

onMounted(() => ensure('get_disk_info', 'get_cleanup_estimate'))

const disk = computed(() => store.results.get_disk_info)
const folders = computed(() => store.results.get_folder_sizes)
const folderPath = ref('C:\\')
const topFolders = computed(() => (folders.value?.top_level || []).slice(0, 12))
const folderHeaders = [
  { title: 'Dossier', key: 'path' },
  { title: 'Taille', key: 'size_gb', width: 110 },
  { title: 'Fichiers', key: 'files', width: 100 },
]
const folderOptions = computed(() =>
  chartBase({
    colors: ['#4fc3f7'],
    plotOptions: { bar: { horizontal: true, borderRadius: 4, barHeight: '65%' } },
    xaxis: { categories: topFolders.value.map((f) => f.path.split(/[\\/]/).pop()), labels: { formatter: (v) => fmt(+v) + ' Go' } },
    tooltip: { theme: 'dark', y: { formatter: (v) => fmt(v) + ' Go' } },
  }),
)
const clean = computed(() => store.results.get_cleanup_estimate)
const volumes = computed(() => disk.value?.volumes || [])
const hasHdd = computed(() => (disk.value?.physical || []).some((d) => d.media === 'HDD'))
const volColor = (v) => (v.free_pct < 10 ? 'error' : v.free_pct < 20 ? 'warning' : 'primary')
const mediaLabel = (m) => ({ HDD: 'HDD mécanique', SSD: 'SSD', Unspecified: 'Non précisé' })[m] || m || '—'

const headers = [
  { title: 'Disque', key: 'name' },
  { title: 'Type', key: 'media' },
  { title: 'Bus', key: 'bus' },
  { title: 'Taille', key: 'size_gb', value: (d) => d.size_gb + ' Go' },
  { title: 'Santé', key: 'health' },
  { title: 'Temp.', key: 'temperature_c' },
  { title: 'Usure', key: 'wear_pct' },
  { title: 'Erreurs', key: 'read_errors' },
]

const cats = [
  { key: 'user_temp_mb', target: 'user_temp', label: 'Temporaires utilisateur' },
  { key: 'windows_temp_mb', target: 'windows_temp', label: 'Temporaires Windows' },
  { key: 'wu_cache_mb', target: 'wu_cache', label: 'Cache Windows Update' },
  { key: 'delivery_opt_mb', target: 'delivery_opt', label: 'Optimisation de distribution' },
  { key: 'thumbnails_mb', target: 'thumbnails', label: 'Cache des miniatures' },
  { key: 'error_reports_mb', target: 'error_reports', label: "Rapports d'erreurs Windows" },
  { key: 'browser_cache_mb', target: 'browser_cache', label: 'Cache des navigateurs' },
  { key: 'minidumps_mb', target: 'minidumps', label: 'Vidages mémoire (écrans bleus)', warn: 'à garder si écrans bleus' },
  { key: 'recycle_bin_mb', target: 'recycle_bin', label: 'Corbeille', warn: "fichiers de l'utilisateur" },
]
const selected = ref(['user_temp', 'windows_temp', 'wu_cache', 'delivery_opt', 'thumbnails', 'error_reports', 'browser_cache'])
const total = computed(() => cats.reduce((s, c) => s + (clean.value?.[c.key] || 0), 0))
const selectedTotal = computed(() => cats.filter((c) => selected.value.includes(c.target)).reduce((s, c) => s + (clean.value?.[c.key] || 0), 0))

const donutOptions = computed(() =>
  chartBase({
    labels: cats.map((c) => c.label),
    colors: ['#4f8cff', '#22c3a6', '#ab7cff', '#4fc3f7', '#9ccc65', '#ff8a65', '#f06292', '#90a4ae', '#ffb547'],
    stroke: { colors: ['#1a1d27'], width: 2 },
    legend: { show: false },
    plotOptions: { pie: { donut: { size: '70%', labels: { show: true, value: { color: '#e8ebf2', formatter: (v) => fmt(+v) + ' Mo' }, total: { show: true, label: 'Récupérable', color: '#9aa3b5', formatter: () => fmt(total.value) + ' Mo' } } } } },
    tooltip: { theme: 'dark', y: { formatter: (v) => fmt(v) + ' Mo' } },
  }),
)

function cleanNow() {
  const bin = selected.value.includes('recycle_bin')
  runAction('clean_temp', { targets: [...selected.value] }, {
    title: 'Nettoyer les fichiers sélectionnés ?',
    text: `Environ ${fmt(selectedTotal.value)} Mo seront supprimés. Les fichiers en cours d'utilisation sont ignorés.` + (bin ? "\n\nAttention : la corbeille contient des fichiers de l'utilisateur, ils seront définitivement supprimés." : ''),
    refreshAfter: ['get_cleanup_estimate', 'get_disk_info'],
  })
}
</script>

<style scoped>
.path-field {
  width: 280px;
}
</style>

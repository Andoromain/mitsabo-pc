<template>
  <v-row>
    <v-col v-for="k in kpis" :key="k.label" cols="12" sm="6" lg="3">
      <v-card class="pa-4 h-100">
        <div class="d-flex align-center ga-3">
          <v-avatar :color="k.color" variant="tonal" rounded="lg" size="44"><v-icon :icon="k.icon" /></v-avatar>
          <div>
            <div class="text-caption text-medium-emphasis">{{ k.label }}</div>
            <div class="text-h5 font-weight-bold">{{ k.value }}</div>
          </div>
        </div>
      </v-card>
    </v-col>

    <v-col cols="12" lg="7">
      <v-card>
        <CardTitle title="Programmes lancés à l'ouverture de session" subtitle="Désactivation réversible, comme dans le Gestionnaire des tâches" icon="mdi-rocket-launch-outline">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_startup_items" @click="refresh('get_startup_items')" />
        </CardTitle>
        <v-data-table :headers="headers" :items="items" :loading="store.loading.get_startup_items" items-per-page="-1" hide-default-footer>
          <template #item.name="{ item }">
            <div class="py-2">
              <div class="font-weight-medium">{{ item.name }}</div>
              <div class="text-caption text-medium-emphasis text-truncate cmd">{{ item.command }}</div>
            </div>
          </template>
          <template #item.location="{ item }">
            <v-chip size="small" variant="tonal" :color="item.location.startsWith('HKLM') || item.location === 'Common Startup' ? 'info' : 'secondary'">
              {{ scope(item.location) }}
            </v-chip>
          </template>
          <template #item.enabled="{ item }">
            <v-switch :model-value="item.enabled" color="success" hide-details density="compact" class="d-inline-flex" :loading="busy === item.name" @update:model-value="toggle(item)" />
          </template>
          <template #no-data>
            <EmptyState icon="mdi-rocket-launch-outline" title="Aucun programme au démarrage" />
          </template>
        </v-data-table>
      </v-card>

      <v-card v-if="data?.logon_tasks?.length" class="mt-6">
        <CardTitle title="Tâches planifiées à l'ouverture de session" subtitle="Hors tâches Microsoft" icon="mdi-calendar-clock" color="info" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="t in data.logon_tasks" :key="t.path + t.name" :title="t.name" :subtitle="t.author || t.path" prepend-icon="mdi-clock-outline" />
        </v-list>
      </v-card>
    </v-col>

    <v-col cols="12" lg="5">
      <v-card class="h-100">
        <CardTitle title="Durée des démarrages" subtitle="Mesurée par Windows (Diagnostics-Performance)" icon="mdi-timer-sand" color="warning">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_boot_performance" @click="refresh('get_boot_performance')" />
        </CardTitle>
        <template v-if="boots.length">
          <apexchart type="bar" :height="230" :options="bootOptions" :series="bootSeries" />
          <v-card-text>
            <div class="text-subtitle-2 mb-2">Ce qui ralentit le démarrage</div>
            <v-list density="compact" class="bg-transparent">
              <v-list-item v-for="c in boot.slow_boot_causes" :key="c.name" :title="c.name" :subtitle="`${c.type} · ${c.occurrences} fois`">
                <template #append>
                  <v-chip size="small" :color="c.degradation_ms > 3000 ? 'error' : 'warning'" variant="tonal">+{{ fmt(c.degradation_ms / 1000) }} s</v-chip>
                </template>
              </v-list-item>
            </v-list>
          </v-card-text>
        </template>
        <EmptyState v-else icon="mdi-timer-off-outline" title="Pas de mesure disponible" :text="boot?.note || 'Lancez l’analyse du démarrage.'" />
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, refresh, ensure, runAction, fmt, fmtDate, chartBase } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

onMounted(() => ensure('get_startup_items', 'get_boot_performance'))

const data = computed(() => store.results.get_startup_items)
const boot = computed(() => store.results.get_boot_performance)
const items = computed(() => data.value?.items || [])
const boots = computed(() => [...(boot.value?.recent_boots || [])].reverse())
const busy = ref('')

const kpis = computed(() => [
  { label: 'Programmes activés', value: data.value ? data.value.enabled_count : '—', icon: 'mdi-rocket-launch', color: (data.value?.enabled_count || 0) > 10 ? 'warning' : 'primary' },
  { label: 'Programmes désactivés', value: data.value ? items.value.length - data.value.enabled_count : '—', icon: 'mdi-sleep', color: 'secondary' },
  { label: 'Dernier démarrage', value: boots.value.length ? fmt(boots.value[boots.value.length - 1].boot_time_s) + ' s' : '—', icon: 'mdi-timer-outline', color: 'warning' },
  { label: 'Démarrage rapide', value: boot.value ? (boot.value.fast_startup ? 'Activé' : 'Désactivé') : '—', icon: 'mdi-lightning-bolt', color: 'info' },
])

const headers = [
  { title: 'Programme', key: 'name' },
  { title: 'Portée', key: 'location', width: 180 },
  { title: 'Actif', key: 'enabled', width: 90, sortable: false, align: 'center' },
]
const scope = (loc) => (loc.startsWith('HKLM') ? 'Tous les utilisateurs' : loc === 'Common Startup' ? 'Dossier commun' : loc === 'Startup' ? 'Dossier utilisateur' : 'Utilisateur')

async function toggle(item) {
  const disable = item.enabled
  busy.value = item.name
  try {
    await runAction(disable ? 'disable_startup_item' : 'enable_startup_item', { name: item.name }, {
      title: `${disable ? 'Désactiver' : 'Réactiver'} « ${item.name} » au démarrage ?`,
      text: disable ? "Le programme ne se lancera plus à l'ouverture de session. Rien n'est supprimé : vous pourrez le réactiver ici." : "Le programme se lancera de nouveau à l'ouverture de session.",
      refreshAfter: ['get_startup_items'],
    })
  } finally {
    busy.value = ''
  }
}

const bootSeries = computed(() => [
  { name: "Jusqu'au bureau", data: boots.value.map((b) => b.main_path_s) },
  { name: 'Après le bureau', data: boots.value.map((b) => b.post_boot_s) },
])
const bootOptions = computed(() =>
  chartBase({
    chart: { stacked: true },
    colors: ['#4f8cff', '#ffb547'],
    plotOptions: { bar: { borderRadius: 4, columnWidth: '45%' } },
    xaxis: { categories: boots.value.map((b) => fmtDate(b.date)) },
    yaxis: { labels: { formatter: (v) => Math.round(v) + ' s' } },
    legend: { position: 'top', labels: { colors: '#c7cdd9' } },
    tooltip: { theme: 'dark', y: { formatter: (v) => fmt(v) + ' s' } },
  }),
)
</script>

<style scoped>
.cmd {
  max-width: 380px;
}
</style>

<template>
  <div class="d-flex align-center flex-wrap ga-3 mb-6">
    <v-chip-group v-model="selected" mandatory selected-class="border-opacity-100">
      <v-chip v-for="(d, i) in disks" :key="d.number" :value="i" size="large" variant="tonal" :color="healthColor(d.health)" class="px-4">
        <v-icon :icon="healthIcon(d.health)" start />
        <span class="font-weight-medium">Disque {{ d.number }}</span>
        <span class="ml-2 text-medium-emphasis">{{ d.temperature_c != null ? d.temperature_c + ' °C' : '' }}</span>
      </v-chip>
    </v-chip-group>
    <v-spacer />
    <v-btn variant="tonal" prepend-icon="mdi-refresh" :loading="store.loading.get_smart_details" @click="refresh('get_smart_details')">Relire le SMART</v-btn>
  </div>

  <EmptyState v-if="!disk" icon="mdi-harddisk" title="Aucune donnée SMART" text="Lancez le diagnostic complet ou relisez le SMART." />

  <v-row v-else>
    <v-col cols="12" lg="4">
      <v-card class="h-100">
        <v-sheet :color="healthColor(disk.health)" class="pa-6 text-center rounded-t-lg">
          <div class="text-overline">État de santé</div>
          <div class="text-h3 font-weight-bold">{{ disk.health }}</div>
          <div v-if="disk.life_remaining_pct != null" class="text-h6">{{ disk.life_remaining_pct }} % de vie restante</div>
        </v-sheet>
        <v-card-text>
          <div class="text-h6 mb-1">{{ disk.model }}</div>
          <div class="text-body-2 text-medium-emphasis mb-4">{{ fmt(disk.size_gb) }} Go · {{ disk.bus || disk.interface }} · {{ mediaLabel(disk.media) }}</div>
          <v-alert v-for="r in disk.reasons" :key="r" :type="disk.health === 'Mauvais' ? 'error' : disk.health === 'Prudence' ? 'warning' : 'info'" variant="tonal" density="compact" class="mb-2">{{ r }}</v-alert>
          <v-alert v-if="disk.health === 'Mauvais' || disk.health === 'Prudence'" type="error" variant="outlined" density="compact" icon="mdi-content-save-alert" class="mt-2">
            Sauvegardez les données du client avant toute autre opération.
          </v-alert>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" lg="8">
      <v-row>
        <v-col v-for="k in kpis" :key="k.label" cols="6" md="4">
          <v-card class="pa-4 h-100">
            <div class="d-flex align-center ga-3">
              <v-avatar :color="k.color" variant="tonal" rounded="lg"><v-icon :icon="k.icon" /></v-avatar>
              <div>
                <div class="text-caption text-medium-emphasis">{{ k.label }}</div>
                <div class="text-h6 font-weight-bold">{{ k.value }}</div>
              </div>
            </div>
          </v-card>
        </v-col>
      </v-row>
      <v-card class="mt-6">
        <CardTitle title="Identification" icon="mdi-card-account-details-outline" color="secondary" />
        <v-table density="compact">
          <tbody>
            <tr v-for="row in ident" :key="row[0]">
              <td class="text-medium-emphasis">{{ row[0] }}</td>
              <td class="font-weight-medium">{{ row[1] || '—' }}</td>
            </tr>
          </tbody>
        </v-table>
      </v-card>
    </v-col>

    <v-col v-if="disk.attributes?.length" cols="12">
      <v-card>
        <CardTitle title="Attributs SMART" :subtitle="`${disk.attributes.length} attributs · ${disk.source}`" icon="mdi-format-list-numbered" />
        <v-data-table :headers="attrHeaders" :items="disk.attributes" items-per-page="-1" hide-default-footer density="compact">
          <template #item.status="{ item }">
            <v-icon :icon="item.status === 'ok' ? 'mdi-circle' : 'mdi-alert-circle'" :color="item.status === 'ok' ? 'success' : item.status === 'prudence' ? 'warning' : 'error'" size="16" />
          </template>
          <template #item.raw="{ item }"><span class="mono">{{ item.raw }}</span></template>
        </v-data-table>
      </v-card>
    </v-col>

    <v-col v-if="disk.nvme" cols="12">
      <v-card>
        <CardTitle title="Journal de santé NVMe" icon="mdi-memory" />
        <v-table density="compact">
          <tbody>
            <tr v-for="row in nvmeRows" :key="row[0]">
              <td class="text-medium-emphasis">{{ row[0] }}</td>
              <td class="font-weight-medium">{{ row[1] }}</td>
            </tr>
          </tbody>
        </v-table>
      </v-card>
    </v-col>

    <v-col cols="12">
      <v-card>
        <CardTitle title="Test de vitesse" subtitle="Lecture et écriture réelles, sans le cache de Windows (façon CrystalDiskMark)" icon="mdi-speedometer" color="warning">
          <div class="d-flex align-center ga-3">
            <v-select v-model="benchDrive" :items="drives" label="Lecteur" hide-details density="compact" class="sel" />
            <v-select v-model="benchSize" :items="[256, 512, 1024]" label="Taille (Mo)" hide-details density="compact" class="sel" />
            <v-btn color="warning" variant="flat" prepend-icon="mdi-play" :loading="store.loading.disk_benchmark" @click="runBench">Lancer</v-btn>
          </div>
        </CardTitle>
        <v-card-text>
          <v-row>
            <v-col v-for="b in benchTiles" :key="b.label" cols="12" sm="6" lg="3">
              <v-sheet rounded="lg" color="surface-variant" class="pa-4">
                <div class="d-flex justify-space-between text-caption text-medium-emphasis">
                  <span>{{ b.label }}</span><span>{{ b.sub }}</span>
                </div>
                <div class="text-h4 font-weight-bold my-1">{{ bench ? fmt(b.value) : '—' }} <span class="text-body-1">Mo/s</span></div>
                <v-progress-linear :model-value="bench ? Math.min(100, (b.value / b.max) * 100) : 0" :color="b.color" height="8" rounded />
                <div v-if="bench && b.iops" class="text-caption text-medium-emphasis mt-1">{{ fmt(b.iops) }} IOPS</div>
              </v-sheet>
            </v-col>
          </v-row>
          <div class="text-caption text-medium-emphasis mt-3">
            Repères : HDD ≈ 100–200 Mo/s en séquentiel et &lt; 2 Mo/s en 4K aléatoire · SSD SATA ≈ 500 Mo/s · SSD NVMe 1 500 à 7 000 Mo/s. Évitez ce test sur un disque en mauvaise santé.
          </div>
        </v-card-text>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, refresh, ensure, runAction, fmt } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

onMounted(() => ensure('get_smart_details', 'get_disk_info'))

const selected = ref(0)
const disks = computed(() => store.results.get_smart_details?.disks || [])
const disk = computed(() => disks.value[selected.value])
const drives = computed(() => (store.results.get_disk_info?.volumes || []).map((v) => v.drive))
const benchDrive = ref('C:')
const benchSize = ref(512)
const bench = ref(null)

const healthColor = (h) => ({ Bon: 'success', Prudence: 'warning', Mauvais: 'error' })[h] || 'grey'
const healthIcon = (h) => ({ Bon: 'mdi-check-circle', Prudence: 'mdi-alert', Mauvais: 'mdi-close-octagon' })[h] || 'mdi-help-circle'
const mediaLabel = (m) => ({ HDD: 'HDD mécanique', SSD: 'SSD', Unspecified: 'type non précisé' })[m] || m || '—'

const kpis = computed(() => {
  const d = disk.value
  const t = d.temperature_c
  return [
    { label: 'Température', value: t != null ? `${t} °C` : '—', icon: 'mdi-thermometer', color: t >= 60 ? 'error' : t >= 50 ? 'warning' : 'info' },
    { label: 'Heures de fonctionnement', value: d.power_on_hours != null ? `${fmt(d.power_on_hours)} h` : '—', icon: 'mdi-timer-outline', color: 'primary' },
    { label: 'Allumages', value: d.power_cycles != null ? fmt(d.power_cycles) : '—', icon: 'mdi-power', color: 'secondary' },
    { label: 'Données écrites', value: d.host_writes_gb != null ? `${fmt(d.host_writes_gb / 1000)} To` : '—', icon: 'mdi-pencil', color: 'warning' },
    { label: 'Données lues', value: d.host_reads_gb != null ? `${fmt(d.host_reads_gb / 1000)} To` : '—', icon: 'mdi-book-open-variant', color: 'info' },
    { label: 'Vie restante', value: d.life_remaining_pct != null ? `${d.life_remaining_pct} %` : '—', icon: 'mdi-heart-pulse', color: d.life_remaining_pct != null && d.life_remaining_pct < 20 ? 'error' : 'success' },
  ]
})

const ident = computed(() => {
  const d = disk.value
  return [
    ['Modèle', d.model], ['Numéro de série', d.serial], ['Firmware', d.firmware], ['Interface', `${d.bus || ''} ${d.interface ? '(' + d.interface + ')' : ''}`],
    ['Capacité', `${fmt(d.size_gb)} Go`], ['Santé selon Windows', d.windows_health], ['Source des mesures', d.source],
  ]
})

const nvmeRows = computed(() => {
  const n = disk.value.nvme
  return [
    ['Avertissement critique', n.critical_warning ? `0x${n.critical_warning.toString(16)}` : 'Aucun'],
    ['Réserve disponible', `${n.available_spare_pct} % (seuil ${n.spare_threshold_pct} %)`],
    ['Usure', `${n.percentage_used} %`],
    ['Arrêts brutaux', fmt(n.unsafe_shutdowns)],
    ['Erreurs d’intégrité des données', fmt(n.media_errors)],
    ['Entrées du journal d’erreurs', fmt(n.error_log_entries)],
    ['Minutes en température d’alerte / critique', `${n.warning_temp_minutes} / ${n.critical_temp_minutes}`],
  ]
})

const attrHeaders = [
  { title: '', key: 'status', width: 40, sortable: false },
  { title: 'ID', key: 'id', width: 60 },
  { title: 'Attribut', key: 'name' },
  { title: 'Actuelle', key: 'current', width: 100 },
  { title: 'Pire', key: 'worst', width: 90 },
  { title: 'Seuil', key: 'threshold', width: 90 },
  { title: 'Valeur brute', key: 'raw', width: 160 },
]

const benchTiles = computed(() => {
  const b = bench.value || {}
  return [
    { label: 'SEQ 1M lecture', sub: 'séquentiel', value: b.seq_read_mbs, max: 3500, color: 'primary' },
    { label: 'SEQ 1M écriture', sub: 'séquentiel', value: b.seq_write_mbs, max: 3000, color: 'secondary' },
    { label: 'RND 4K lecture', sub: 'aléatoire QD1', value: b.rand4k_read_mbs, iops: b.rand4k_read_iops, max: 80, color: 'primary' },
    { label: 'RND 4K écriture', sub: 'aléatoire QD1', value: b.rand4k_write_mbs, iops: b.rand4k_write_iops, max: 250, color: 'secondary' },
  ]
})

async function runBench() {
  const r = await runAction('disk_benchmark', { drive: benchDrive.value, size_mb: benchSize.value }, {
    title: `Tester la vitesse de ${benchDrive.value} ?`,
    text: `Un fichier temporaire de ${benchSize.value} Mo sera écrit puis supprimé. Durée : environ 30 secondes à 2 minutes. À éviter si le disque est en mauvaise santé.`,
  })
  if (r && r.status === 'ok') bench.value = r.data
}
</script>

<style scoped>
.sel {
  width: 130px;
}
.mono {
  font-family: Consolas, 'Cascadia Mono', monospace;
}
</style>

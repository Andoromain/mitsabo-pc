<template>
  <v-row>
    <v-col cols="12" md="6" lg="4">
      <v-card class="h-100">
        <CardTitle title="Windows Update" icon="mdi-microsoft-windows" :color="upd && upd.days_since_update > 45 ? 'warning' : 'primary'">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_updates_security" @click="refresh('get_updates_security')" />
        </CardTitle>
        <v-card-text v-if="upd">
          <div class="d-flex align-end ga-2 mb-1">
            <span class="text-h3 font-weight-bold">{{ upd.days_since_update ?? '—' }}</span>
            <span class="text-medium-emphasis mb-2">jours depuis la dernière mise à jour</span>
          </div>
          <div class="text-body-2 text-medium-emphasis mb-4">Installée le {{ upd.last_update_date || '—' }} · service {{ upd.wuauserv_status || '—' }}</div>
          <v-chip :color="upd.reboot_pending ? 'warning' : 'success'" variant="tonal" :prepend-icon="upd.reboot_pending ? 'mdi-restart-alert' : 'mdi-check'">
            {{ upd.reboot_pending ? 'Redémarrage en attente' : 'Aucun redémarrage en attente' }}
          </v-chip>
          <v-list density="compact" class="bg-transparent mt-3">
            <v-list-item v-for="h in upd.recent_hotfixes" :key="h.id" :title="h.id" :subtitle="h.date" prepend-icon="mdi-package-variant-closed-check" />
          </v-list>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" md="6" lg="4">
      <v-card class="h-100">
        <CardTitle title="Protection antivirus" icon="mdi-shield-half-full" :color="def && !def.realtime_protection ? 'error' : 'success'" />
        <v-card-text v-if="upd">
          <v-list density="compact" class="bg-transparent">
            <v-list-item v-for="r in defRows" :key="r.label" :title="r.label">
              <template #append>
                <v-chip size="small" :color="r.color" variant="tonal">{{ r.value }}</v-chip>
              </template>
            </v-list-item>
          </v-list>
          <div class="text-subtitle-2 mt-4 mb-2">Antivirus déclarés</div>
          <div class="d-flex flex-wrap ga-2">
            <v-chip v-for="a in upd.antivirus_products" :key="a" prepend-icon="mdi-shield-check">{{ a }}</v-chip>
            <span v-if="!upd.antivirus_products?.length" class="text-medium-emphasis text-body-2">Aucun (ou Windows Server)</span>
          </div>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" lg="4">
      <v-card class="h-100">
        <CardTitle title="Événements graves (30 jours)" icon="mdi-alert-octagon-outline" color="error">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_event_errors" @click="refresh('get_event_errors')" />
        </CardTitle>
        <v-card-text v-if="ev">
          <v-row dense>
            <v-col v-for="c in critical" :key="c.key" cols="6">
              <v-sheet rounded="lg" :color="c.n ? c.color : 'surface-variant'" :class="c.n ? '' : 'text-medium-emphasis'" class="pa-3">
                <div class="text-h5 font-weight-bold">{{ c.n }}</div>
                <div class="text-caption">{{ c.label }}</div>
              </v-sheet>
            </v-col>
          </v-row>
        </v-card-text>
      </v-card>
    </v-col>

    <v-col cols="12" lg="8">
      <v-card>
        <CardTitle title="Erreurs les plus fréquentes" :subtitle="ev ? `${ev.total_errors} erreurs sur ${ev.period_days} jours (Système et Application)` : ''" icon="mdi-text-box-search-outline" color="warning" />
        <v-data-table :headers="evHeaders" :items="ev?.top || []" :items-per-page="10">
          <template #item.source="{ item }">
            <div class="py-2">
              <div class="font-weight-medium">{{ item.source }} <span class="text-medium-emphasis">#{{ item.id }}</span></div>
              <div class="text-caption text-medium-emphasis">{{ item.message }}</div>
            </div>
          </template>
          <template #item.count="{ item }"><v-chip size="small" variant="tonal" :color="item.count > 5 ? 'warning' : 'default'">{{ item.count }}</v-chip></template>
          <template #item.last="{ item }">{{ fmtDate(item.last) }}</template>
        </v-data-table>
      </v-card>
    </v-col>

    <v-col cols="12" lg="4">
      <v-card class="h-100">
        <CardTitle title="Services automatiques arrêtés" icon="mdi-cogs" color="info">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_failed_services" @click="refresh('get_failed_services')" />
        </CardTitle>
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="s in svc" :key="s.name" :title="s.display" :subtitle="`${s.name} · code ${s.exit_code}`">
            <template #prepend>
              <v-icon :icon="s.exit_code ? 'mdi-close-circle' : 'mdi-pause-circle-outline'" :color="s.exit_code ? 'error' : 'grey'" />
            </template>
            <template #append>
              <v-btn size="small" variant="tonal" prepend-icon="mdi-play" @click="start(s)">Démarrer</v-btn>
            </template>
          </v-list-item>
        </v-list>
        <v-card-text class="text-caption text-medium-emphasis">Code 0 : service à démarrage différé ou sur déclencheur, souvent normal.</v-card-text>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { store, refresh, ensure, runAction, fmtDate } from '../store'
import CardTitle from '../components/CardTitle.vue'

onMounted(() => ensure('get_updates_security', 'get_event_errors', 'get_failed_services'))

const upd = computed(() => store.results.get_updates_security)
const def = computed(() => upd.value?.defender)
const ev = computed(() => store.results.get_event_errors)
const svc = computed(() => store.results.get_failed_services?.stopped_auto_services || [])

const defRows = computed(() => {
  const d = def.value
  if (!d) return [{ label: 'Microsoft Defender', value: 'Non disponible', color: 'default' }]
  const scan = d.quick_scan_age_days > 100000 ? 'Jamais' : `il y a ${d.quick_scan_age_days} j`
  return [
    { label: 'Antivirus Defender', value: d.antivirus_enabled ? 'Actif' : 'Inactif', color: d.antivirus_enabled ? 'success' : 'error' },
    { label: 'Protection en temps réel', value: d.realtime_protection ? 'Active' : 'Désactivée', color: d.realtime_protection ? 'success' : 'error' },
    { label: 'Signatures', value: `${d.signatures_age_days} j`, color: d.signatures_age_days > 7 ? 'warning' : 'success' },
    { label: 'Dernière analyse rapide', value: scan, color: scan === 'Jamais' ? 'warning' : 'success' },
  ]
})

const critical = computed(() => {
  const c = ev.value?.critical_30d || {}
  return [
    { key: 'b', label: 'Écrans bleus', n: c.bsod_bugcheck_1001 || 0, color: 'error' },
    { key: 'k', label: 'Arrêts brutaux', n: c.unexpected_shutdown_kernel_power_41 || 0, color: 'warning' },
    { key: 'd', label: 'Erreurs disque', n: (c.disk_bad_block_7 || 0) + (c.disk_paging_error_51 || 0) + (c.disk_io_retried_153 || 0), color: 'error' },
    { key: 'n', label: 'Corruption NTFS', n: c.ntfs_corruption_55 || 0, color: 'warning' },
    { key: 's', label: 'Arrêts non propres', n: c.dirty_shutdown_6008 || 0, color: 'warning' },
    { key: 'r', label: 'Réinit. contrôleur', n: c.storport_reset_129 || 0, color: 'warning' },
  ]
})

const evHeaders = [
  { title: 'Source et message', key: 'source' },
  { title: 'Nombre', key: 'count', width: 100 },
  { title: 'Dernière', key: 'last', width: 160 },
]

function start(s) {
  runAction('restart_service', { name: s.name }, { title: `Démarrer « ${s.display} » ?`, text: 'Le service sera démarré (ou redémarré).', refreshAfter: ['get_failed_services'] })
}
</script>

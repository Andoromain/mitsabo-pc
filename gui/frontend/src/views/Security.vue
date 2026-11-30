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
        <CardTitle title="BitLocker" icon="mdi-lock-outline" :color="bl?.any_encrypted ? 'info' : 'primary'" :subtitle="bl && !bl.available ? bl.reason : ''">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_bitlocker_status" @click="refresh('get_bitlocker_status')" />
        </CardTitle>
        <v-card-text v-if="bl?.available">
          <v-list density="compact" class="bg-transparent">
            <v-list-item v-for="v in bl.volumes" :key="v.drive" :title="`${v.drive} · ${v.status}`" :subtitle="`${v.encrypted_pct ?? 0} % chiffré · ${v.protectors.join(', ') || 'aucun protecteur'}`">
              <template #prepend><v-icon :icon="v.protection === 'On' ? 'mdi-lock' : 'mdi-lock-open-variant-outline'" :color="v.protection === 'On' ? 'success' : undefined" /></template>
              <template #append>
                <v-chip v-if="v.protection === 'On' && !v.has_recovery_password" size="small" color="warning" variant="tonal">Pas de mot de passe de récupération</v-chip>
              </template>
            </v-list-item>
          </v-list>
          <v-alert v-if="bl.any_encrypted" type="info" variant="tonal" density="compact" class="mt-2 text-body-2">
            Avant de toucher au BIOS, à la carte mère ou au disque : vérifier que le client a sa clé de récupération (account.microsoft.com/devices/recoverykey). La clé n'est jamais affichée ici.
          </v-alert>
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

    <v-col cols="12" lg="5">
      <v-card class="h-100">
        <CardTitle title="Licence Windows" subtitle="Lecture seule" icon="mdi-license" :color="lic ? (lic.windows_activated ? 'success' : 'warning') : 'primary'">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_license_status" @click="refresh('get_license_status')" />
        </CardTitle>
        <v-card-text v-if="lic">
          <v-chip :color="lic.windows_activated ? 'success' : 'warning'" size="large" variant="tonal" :prepend-icon="lic.windows_activated ? 'mdi-check-decagram' : 'mdi-alert-decagram'" class="mb-4">
            {{ lic.windows_activated ? 'Windows est activé' : (lic.windows?.status || 'Non activé') }}
          </v-chip>
          <v-table density="compact" class="bg-transparent">
            <tbody>
              <tr><td class="text-medium-emphasis">Édition</td><td>{{ lic.edition }}</td></tr>
              <tr><td class="text-medium-emphasis">Canal</td><td>{{ lic.windows?.channel || '—' }}</td></tr>
              <tr><td class="text-medium-emphasis">Clé installée</td><td>…-{{ lic.windows?.partial_key || '—' }}</td></tr>
              <tr><td class="text-medium-emphasis">Clé OEM dans le BIOS</td><td>{{ lic.oem_key_in_bios ? `Oui (…-${lic.oem_key_partial}) ${lic.oem_key_edition || ''}` : 'Non' }}</td></tr>
              <tr v-if="lic.windows?.grace_days > 0 && !lic.windows_activated"><td class="text-medium-emphasis">Période de grâce</td><td>{{ lic.windows.grace_days }} jours</td></tr>
            </tbody>
          </v-table>
          <div v-for="p in otherProducts" :key="p.name" class="text-body-2 mt-2">
            <v-icon :icon="p.status_code === 1 ? 'mdi-check' : 'mdi-alert'" :color="p.status_code === 1 ? 'success' : 'warning'" size="16" /> {{ p.name }} : {{ p.status }}
          </div>
        </v-card-text>
        <v-card-actions v-if="lic && !lic.windows_activated" class="px-4 pb-4 d-flex flex-column align-stretch ga-2">
          <v-text-field v-model="productKey" label="Clé de produit du client (vide : clé OEM du BIOS)" placeholder="XXXXX-XXXXX-XXXXX-XXXXX-XXXXX" hide-details />
          <v-btn color="primary" variant="flat" prepend-icon="mdi-key-variant" :loading="store.loading.activate_windows" @click="activate">Activation officielle en ligne</v-btn>
        </v-card-actions>
      </v-card>
    </v-col>

    <v-col cols="12" lg="7">
      <v-card class="h-100">
        <CardTitle title="Écrans bleus (90 jours)" :subtitle="bsod ? `${bsod.crashes_90d} plantage(s) · ${bsod.minidumps?.length || 0} minidump(s)` : ''" icon="mdi-monitor-off" color="error">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_bsod_analysis" @click="refresh('get_bsod_analysis')" />
        </CardTitle>
        <template v-if="bsod && bsod.crashes_90d">
          <v-data-table :headers="bsodHeaders" :items="bsod.by_code" hide-default-footer density="compact">
            <template #item.count="{ item }"><v-chip size="small" color="error" variant="tonal">{{ item.count }}</v-chip></template>
          </v-data-table>
          <v-card-text class="text-caption text-medium-emphasis">{{ bsod.note }}</v-card-text>
        </template>
        <EmptyState v-else-if="bsod" icon="mdi-check-decagram" title="Aucun écran bleu sur 90 jours" />
      </v-card>
    </v-col>

    <v-col cols="12">
      <v-card>
        <CardTitle title="Audit : logiciels indésirables" :subtitle="audit?.note" icon="mdi-incognito" color="warning">
          <div class="d-flex ga-2">
            <v-btn variant="tonal" prepend-icon="mdi-refresh" :loading="store.loading.get_security_audit" @click="refresh('get_security_audit')">Analyser</v-btn>
            <v-btn variant="tonal" prepend-icon="mdi-update" :loading="store.loading.defender_update" @click="defUpdate">Mettre à jour Defender</v-btn>
            <v-btn color="warning" variant="flat" prepend-icon="mdi-shield-search" :loading="store.loading.defender_scan" @click="defScan('quick')">Analyse rapide</v-btn>
            <v-btn variant="outlined" color="warning" :loading="store.loading.defender_scan" @click="defScan('full')">Analyse complète</v-btn>
          </div>
        </CardTitle>
        <v-tabs v-model="auditTab" color="primary" class="px-4">
          <v-tab value="tasks">Tâches suspectes <v-chip size="x-small" class="ml-2" :color="audit?.suspicious_tasks?.length ? 'warning' : 'default'">{{ audit?.suspicious_tasks?.length || 0 }}</v-chip></v-tab>
          <v-tab value="ext">Extensions de navigateur <v-chip size="x-small" class="ml-2">{{ audit?.browser_extensions?.length || 0 }}</v-chip></v-tab>
          <v-tab value="hosts">Fichier hosts <v-chip size="x-small" class="ml-2" :color="audit?.hosts_entries?.length ? 'info' : 'default'">{{ audit?.hosts_entries?.length || 0 }}</v-chip></v-tab>
        </v-tabs>
        <v-window v-model="auditTab">
          <v-window-item value="tasks">
            <v-data-table :headers="taskHeaders" :items="audit?.suspicious_tasks || []" density="compact" :items-per-page="10">
              <template #item.command="{ item }"><span class="text-caption mono">{{ item.command }}</span></template>
            </v-data-table>
          </v-window-item>
          <v-window-item value="ext">
            <v-data-table :headers="extHeaders" :items="audit?.browser_extensions || []" density="compact" :items-per-page="10" />
          </v-window-item>
          <v-window-item value="hosts">
            <v-card-text>
              <v-sheet color="surface-variant" rounded="lg" class="pa-4 mono text-body-2 text-pre-wrap">{{ (audit?.hosts_entries || []).join('\n') || 'Aucune entrée active (fichier d’origine).' }}</v-sheet>
            </v-card-text>
          </v-window-item>
        </v-window>
        <v-card-text v-if="scanResult">
          <v-alert :type="scanResult.threats_found ? 'error' : 'success'" variant="tonal">
            Analyse {{ scanResult.scan === 'FullScan' ? 'complète' : 'rapide' }} terminée en {{ scanResult.duration_min }} min : {{ scanResult.threats_found }} menace(s).
            <div v-for="t in scanResult.threats" :key="t.name" class="text-body-2">{{ t.name }} — {{ t.resources }}</div>
          </v-alert>
        </v-card-text>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import EmptyState from '../components/EmptyState.vue'
import { computed, onMounted, ref } from 'vue'
import { store, refresh, ensure, runAction, fmtDate } from '../store'
import CardTitle from '../components/CardTitle.vue'

onMounted(() => ensure('get_bitlocker_status', 'get_updates_security', 'get_event_errors', 'get_failed_services', 'get_license_status', 'get_bsod_analysis', 'get_security_audit'))

const lic = computed(() => store.results.get_license_status)
const otherProducts = computed(() => (lic.value?.products || []).filter((p) => p.product !== 'Windows'))
const bsod = computed(() => store.results.get_bsod_analysis)
const audit = computed(() => store.results.get_security_audit)
const auditTab = ref('tasks')
const productKey = ref('')
const scanResult = ref(null)

const bsodHeaders = [
  { title: 'Code', key: 'code', width: 130 },
  { title: 'Signification', key: 'name' },
  { title: 'Nombre', key: 'count', width: 100 },
]
const taskHeaders = [
  { title: 'Tâche', key: 'name' },
  { title: 'Raison', key: 'reason' },
  { title: 'État', key: 'state', width: 100 },
  { title: 'Commande', key: 'command' },
]
const extHeaders = [
  { title: 'Navigateur', key: 'browser', width: 110 },
  { title: 'Extension', key: 'name' },
  { title: 'Version', key: 'version', width: 110 },
  { title: 'Profil', key: 'profile', width: 120 },
]

function activate() {
  const key = productKey.value.trim().toUpperCase()
  runAction('activate_windows', key ? { key } : {}, {
    title: 'Activer Windows en ligne ?',
    text: key ? 'La clé de produit fournie sera installée, puis Windows sera activé en ligne auprès de Microsoft.' : 'La clé OEM inscrite dans le BIOS de ce PC sera installée, puis Windows sera activé en ligne auprès de Microsoft.',
    refreshAfter: ['get_license_status'],
  })
}
function defUpdate() {
  runAction('defender_update', {}, { title: 'Mettre à jour Defender ?', text: 'Téléchargement des dernières signatures antivirus.', refreshAfter: ['get_updates_security'] })
}
async function defScan(type) {
  const r = await runAction('defender_scan', { type }, {
    title: type === 'full' ? 'Lancer une analyse complète ?' : 'Lancer une analyse rapide ?',
    text: type === 'full' ? 'Analyse de tout le disque : 1 à 3 heures, le PC reste utilisable mais ralenti.' : 'Analyse des emplacements sensibles : 5 à 15 minutes.',
  })
  if (r && r.status === 'ok') scanResult.value = r.data
}

const upd = computed(() => store.results.get_updates_security)
const bl = computed(() => store.results.get_bitlocker_status)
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

<style scoped>
.mono {
  font-family: Consolas, 'Cascadia Mono', monospace;
}
</style>

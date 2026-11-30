<template>
  <v-card class="mb-6">
    <CardTitle title="Suite Microsoft Sysinternals" :subtitle="statusText" icon="mdi-toolbox-outline" :color="status?.installed ? 'success' : 'warning'">
      <div class="d-flex align-center ga-4">
        <v-switch v-model="full" label="Suite complète (≈ 360 Mo)" color="primary" density="compact" hide-details />
        <v-btn :color="status?.installed ? undefined : 'primary'" :variant="status?.installed ? 'tonal' : 'flat'" prepend-icon="mdi-download" :loading="store.loading.sysinternals_install" @click="install">
          {{ status?.installed ? 'Mettre à jour' : 'Installer sur la clé' }}
        </v-btn>
      </div>
    </CardTitle>
    <v-card-text class="text-body-2 text-medium-emphasis pt-0">
      Outils officiels Microsoft téléchargés depuis download.sysinternals.com dans le dossier tools\sysinternals de la clé : les 9 outils essentiels par défaut (≈ 250 Mo à télécharger, 220 Mo sur la clé), ou toute la suite (≈ 360 Mo, 445 Mo sur la clé). Rien n'est installé sur le PC.
    </v-card-text>
  </v-card>

  <v-row class="mb-2">
    <v-col v-for="t in guiTools" :key="t.name" cols="12" md="6" xl="4">
      <v-card class="h-100" :disabled="!t.available" @click="launch(t.name)">
        <v-card-item>
          <template #prepend>
            <v-avatar color="primary" variant="tonal" rounded="lg" size="40"><v-icon :icon="icons[t.name] || 'mdi-application-outline'" /></v-avatar>
          </template>
          <v-card-title class="text-subtitle-1 font-weight-bold">{{ t.title }}</v-card-title>
          <v-card-subtitle class="text-wrap">{{ t.text }}</v-card-subtitle>
          <template #append><v-icon icon="mdi-open-in-new" color="primary" /></template>
        </v-card-item>
      </v-card>
    </v-col>
  </v-row>

  <v-card class="mb-6">
    <CardTitle title="Autoruns : tout ce qui démarre avec Windows" :subtitle="autoruns ? `${autoruns.total} élément(s)${withMs ? '' : ' hors Microsoft'} · ${autoruns.suspicious_count} à vérifier en priorité · ${autoruns.unsigned_count} non signé(s) · ${autoruns.orphan_count} orphelin(s)` : 'Services, pilotes, tâches, extensions, navigateurs… avec vérification des signatures (1 à 5 min)'" icon="mdi-rocket-launch-outline" :color="autoruns?.suspicious_count ? 'warning' : 'primary'">
      <div class="d-flex align-center ga-4">
        <v-switch v-model="withMs" label="Inclure Microsoft" color="primary" density="compact" hide-details />
        <v-btn variant="tonal" prepend-icon="mdi-magnify" :loading="store.loading.get_autoruns" :disabled="!status?.installed" @click="refresh('get_autoruns', { include_microsoft: withMs })">Analyser</v-btn>
      </div>
    </CardTitle>
    <template v-if="autoruns">
      <v-card-text class="d-flex flex-wrap align-center ga-2 pt-0">
        <v-chip v-for="(n, c) in autoruns.by_category" :key="c" size="small" variant="tonal">{{ c }} · {{ n }}</v-chip>
        <v-spacer />
        <v-btn-toggle v-model="filter" density="compact" variant="outlined" divided mandatory>
          <v-btn value="all">Tout</v-btn>
          <v-btn value="risk">Non signés</v-btn>
          <v-btn value="orphan">Orphelins</v-btn>
        </v-btn-toggle>
        <v-text-field v-model="search" prepend-inner-icon="mdi-magnify" placeholder="Filtrer" density="compact" hide-details class="filter" />
      </v-card-text>
      <v-data-table :headers="arHeaders" :items="arItems" :search="search" density="compact" :items-per-page="15">
        <template #item.entry="{ item }">
          <div class="font-weight-medium">{{ item.entry }}</div>
          <div class="text-caption text-medium-emphasis text-truncate path">{{ item.image_path || item.launch }}</div>
        </template>
        <template #item.signer="{ item }">
          <v-chip v-if="!item.orphan" size="small" :color="item.verified ? 'success' : 'warning'" variant="tonal" :prepend-icon="item.verified ? 'mdi-check-decagram' : 'mdi-help-rhombus-outline'">
            {{ item.signer || 'Aucune signature' }}
          </v-chip>
        </template>
        <template #item.risk="{ item }">
          <v-chip v-if="item.risk === 'élevé'" size="small" color="error" variant="flat" prepend-icon="mdi-alert">À vérifier</v-chip>
          <v-chip v-else-if="item.risk" size="small" color="warning" variant="tonal">Non signé</v-chip>
          <v-chip v-else-if="item.orphan" size="small" variant="tonal" prepend-icon="mdi-link-variant-off">Orphelin</v-chip>
        </template>
        <template #item.enabled="{ item }"><v-icon :icon="item.enabled ? 'mdi-toggle-switch' : 'mdi-toggle-switch-off-outline'" :color="item.enabled ? 'success' : 'grey'" /></template>
      </v-data-table>
    </template>
  </v-card>

  <v-row>
    <v-col cols="12" lg="6">
      <v-card class="h-100">
        <CardTitle title="Sigcheck : fichiers non signés" :subtitle="unsigned ? `${unsigned.unsigned_count} fichier(s) non signé(s) dans ${unsigned.path}` : 'Un pilote système non signé est anormal sur Windows 10/11'" icon="mdi-certificate-outline" :color="unsigned?.unsigned_count ? 'warning' : 'primary'" />
        <v-card-text>
          <div class="d-flex ga-2 mb-2">
            <v-text-field v-model="sigPath" label="Dossier" density="compact" hide-details />
            <v-btn variant="tonal" :loading="store.loading.get_unsigned_files" :disabled="!status?.installed" @click="refresh('get_unsigned_files', { path: sigPath, recursive: sigRec })">Vérifier</v-btn>
          </div>
          <v-checkbox v-model="sigRec" label="Inclure les sous-dossiers (plus lent)" density="compact" hide-details />
          <v-alert v-if="unsigned && !unsigned.unsigned_count" type="success" variant="tonal" density="compact" class="mt-3">Tous les fichiers exécutables de ce dossier sont signés.</v-alert>
          <v-list v-if="unsigned?.unsigned_count" density="compact" class="bg-transparent">
            <v-list-item v-for="f in unsigned.files" :key="f.path" :title="f.path" :subtitle="[f.company, f.product, f.version].filter(Boolean).join(' · ') || 'Aucune information éditeur'" prepend-icon="mdi-file-alert-outline" />
          </v-list>
        </v-card-text>
      </v-card>
    </v-col>
    <v-col cols="12" lg="6">
      <v-card class="h-100">
        <CardTitle title="Handle : qui bloque ce fichier ?" :subtitle="locks ? `${locks.count} verrou(s) pour « ${locks.search} »` : 'Fichier impossible à supprimer, clé USB impossible à éjecter'" icon="mdi-lock-question" />
        <v-card-text>
          <div class="d-flex ga-2">
            <v-text-field v-model="lockName" label="Nom du fichier, dossier ou lecteur (ex. E:\)" density="compact" hide-details @keyup.enter="findLocks" />
            <v-btn variant="tonal" :loading="store.loading.find_file_locks" :disabled="!status?.installed || !lockName" @click="findLocks">Chercher</v-btn>
          </div>
          <v-alert v-if="locks && !locks.count" type="info" variant="tonal" density="compact" class="mt-3">Aucun programme ne tient ce fichier ouvert.</v-alert>
          <v-table v-if="locks?.count" density="compact" class="mt-3">
            <thead><tr><th>Programme</th><th>PID</th><th>Chemin</th><th></th></tr></thead>
            <tbody>
              <tr v-for="l in locks.locks.slice(0, 50)" :key="l.pid + l.path">
                <td class="font-weight-medium">{{ l.process }}</td>
                <td>{{ l.pid }}</td>
                <td><div class="text-caption text-truncate lock-path" :title="l.path">{{ l.path }}</div></td>
                <td><v-btn size="small" variant="text" color="error" icon="mdi-close-circle-outline" @click="kill(l)" /></td>
              </tr>
            </tbody>
          </v-table>
        </v-card-text>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, ensure, refresh, runAction, notify, fmtDate } from '../store'
import { api } from '../api'
import CardTitle from '../components/CardTitle.vue'

const tools = ref([])
async function loadTools() {
  tools.value = (await api.SysTools()) || []
}
onMounted(async () => {
  await refresh('get_sysinternals_status')
  await loadTools()
  ensure('get_autoruns', 'get_unsigned_files')
})

const status = computed(() => store.results.get_sysinternals_status)
const statusText = computed(() => {
  const s = status.value
  if (!s) return ''
  if (!s.installed) return 'Non installée sur la clé'
  return `${s.files} outils · ${s.size_mb} Mo${s.date ? ' · ' + fmtDate(s.date) : ''}`
})

const full = ref(false)
async function install() {
  const r = await runAction('sysinternals_install', { complete: full.value }, {
    title: status.value?.installed ? 'Mettre à jour Sysinternals ?' : 'Installer Sysinternals sur la clé ?',
    text: (full.value ? 'Suite complète : environ 360 Mo à télécharger' : 'Outils essentiels : Autoruns, Sigcheck, Handle, Process Explorer, Process Monitor, TCPView, RAMMap, DiskMon, ZoomIt') + ', depuis download.sysinternals.com (Microsoft), extraits dans tools\\sysinternals sur la clé. Le PC n’est pas modifié.',
    refreshAfter: ['get_sysinternals_status'],
  })
  if (r) await loadTools()
}

const order = ['procexp', 'autoruns', 'procmon', 'tcpview', 'rammap', 'diskmon', 'ZoomIt']
const icons = { procexp: 'mdi-chip', autoruns: 'mdi-rocket-launch-outline', procmon: 'mdi-pulse', tcpview: 'mdi-lan-connect', rammap: 'mdi-memory', diskmon: 'mdi-harddisk', ZoomIt: 'mdi-magnify-plus-outline' }
const guiTools = computed(() =>
  [...tools.value]
    .sort((a, b) => order.indexOf(a.name) - order.indexOf(b.name))
    .map((t) => {
      const [title, ...rest] = t.description.split(' : ')
      const text = rest.join(' : ')
      return { ...t, title, text: text.charAt(0).toUpperCase() + text.slice(1) }
    }),
)
async function launch(name) {
  try {
    await api.LaunchSysinternals(name)
    notify('Ouverture en cours…', 'info')
  } catch (e) {
    notify(String(e), 'error')
  }
}

const withMs = ref(false)
const filter = ref('all')
const search = ref('')
const autoruns = computed(() => store.results.get_autoruns)
const rank = (e) => (e.risk === 'élevé' ? 0 : e.risk ? 1 : e.orphan ? 3 : 2)
const arItems = computed(() =>
  (autoruns.value?.entries || [])
    .filter((e) => filter.value === 'all' || (filter.value === 'risk' ? !!e.risk : e.orphan))
    .sort((a, b) => rank(a) - rank(b)),
)
const arHeaders = [
  { title: 'Élément', key: 'entry' },
  { title: 'Catégorie', key: 'category', width: 150 },
  { title: 'Signature', key: 'signer', width: 260 },
  { title: 'État', key: 'risk', width: 140 },
  { title: 'Actif', key: 'enabled', width: 70 },
]

const sigPath = ref('C:\\Windows\\System32\\drivers')
const sigRec = ref(false)
const unsigned = computed(() => store.results.get_unsigned_files)

const lockName = ref('')
const locks = computed(() => store.results.find_file_locks)
const findLocks = () => lockName.value && refresh('find_file_locks', { name: lockName.value })
async function kill(l) {
  await runAction('kill_process', { pid: l.pid, name: l.process }, {
    title: `Arrêter ${l.process} (PID ${l.pid}) ?`,
    text: 'Le programme sera fermé de force : ses données non enregistrées seront perdues. Préférez le fermer normalement si possible.',
    refreshAfter: [],
  })
  findLocks()
}
</script>

<style scoped>
.filter {
  max-width: 240px;
}
.path {
  max-width: 520px;
}
.lock-path {
  max-width: 340px;
}
</style>

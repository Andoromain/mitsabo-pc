<template>
  <v-card class="mb-4">
    <CardTitle title="Microsoft Sysinternals" :subtitle="statusText" icon="mdi-toolbox-outline" :color="status?.installed ? 'success' : 'warning'">
      <div class="d-flex align-center ga-4">
        <v-switch v-model="full" label="Suite complète (≈ 360 Mo)" color="primary" density="compact" hide-details />
        <v-btn :color="status?.installed ? undefined : 'primary'" :variant="status?.installed ? 'tonal' : 'flat'" prepend-icon="mdi-download" :loading="store.loading.sysinternals_install" @click="install">
          {{ status?.installed ? 'Mettre à jour' : 'Installer sur la clé' }}
        </v-btn>
      </div>
    </CardTitle>
    <v-card-text class="text-body-2 text-medium-emphasis pt-0">
      Outils officiels Microsoft téléchargés depuis download.sysinternals.com dans tools\sysinternals sur la clé : 15 outils essentiels par défaut, ou toute la suite. Rien n'est installé sur le PC.
    </v-card-text>
    <v-tabs v-model="tab" color="primary" class="px-2">
      <v-tab value="tools" prepend-icon="mdi-apps">Outils</v-tab>
      <v-tab value="startup" prepend-icon="mdi-shield-search">Démarrage &amp; signatures</v-tab>
      <v-tab value="system" prepend-icon="mdi-cog-outline">Système</v-tab>
      <v-tab value="network" prepend-icon="mdi-lan">Réseau</v-tab>
    </v-tabs>
  </v-card>

  <v-window v-model="tab">
    <!-- Outils graphiques -->
    <v-window-item value="tools">
      <v-row>
        <v-col v-for="t in guiTools" :key="t.name" cols="12" md="6" xl="4">
          <v-card class="h-100" :disabled="!t.available" @click="launch(t.name)">
            <v-card-item>
              <template #prepend>
                <v-avatar :color="t.essential ? 'primary' : 'secondary'" variant="tonal" rounded="lg" size="40"><v-icon :icon="icons[t.name] || 'mdi-application-outline'" /></v-avatar>
              </template>
              <v-card-title class="text-subtitle-1 font-weight-bold">{{ t.title }}</v-card-title>
              <v-card-subtitle class="text-wrap">{{ t.available ? t.text : 'Suite complète requise' }}</v-card-subtitle>
              <template #append><v-icon :icon="t.available ? 'mdi-open-in-new' : 'mdi-download-off-outline'" :color="t.available ? 'primary' : undefined" /></template>
            </v-card-item>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>

    <!-- Démarrage & signatures -->
    <v-window-item value="startup">
      <v-card class="mb-4">
        <CardTitle title="Autoruns : tout ce qui démarre avec Windows" :subtitle="arSubtitle" icon="mdi-rocket-launch-outline" :color="autoruns?.suspicious_count ? 'warning' : 'primary'">
          <div class="d-flex align-center ga-4">
            <v-switch v-model="withMs" label="Microsoft" color="primary" density="compact" hide-details />
            <v-switch v-model="arVT" label="VirusTotal" color="primary" density="compact" hide-details />
            <v-btn variant="tonal" prepend-icon="mdi-magnify" :loading="store.loading.get_autoruns" :disabled="!ready" @click="refresh('get_autoruns', { include_microsoft: withMs, virustotal: arVT })">Analyser</v-btn>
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
            <template #item.vt="{ item }"><VTChip :vt="item.vt" /></template>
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
            <CardTitle title="VirusTotal : vérifier des fichiers" :subtitle="vt ? `${vt.checked} fichier(s) · ${vt.detected_count} détecté(s) · ${vt.unknown_count} inconnu(s)` : 'Seule l’empreinte des fichiers est envoyée, jamais le fichier'" icon="mdi-virus-outline" :color="vt?.detected_count ? 'error' : 'primary'" />
            <v-card-text>
              <div class="d-flex ga-2 mb-2">
                <v-text-field v-model="vtPath" label="Fichier ou dossier (vide : Téléchargements)" density="compact" hide-details />
                <v-btn variant="tonal" :loading="store.loading.virustotal_check" :disabled="!ready" @click="refresh('virustotal_check', vtPath ? { path: vtPath } : {})">Vérifier</v-btn>
              </div>
              <v-list v-if="vt?.files?.length" density="compact" class="bg-transparent list-scroll">
                <v-list-item v-for="f in vt.files.slice(0, 40)" :key="f.path" :title="f.path" :subtitle="[f.publisher, f.version].filter((x) => x && x !== 'n/a').join(' · ') || (f.verified === 'Unsigned' ? 'Non signé' : f.verified)">
                  <template #append><VTChip :vt="f.vt" /></template>
                </v-list-item>
              </v-list>
            </v-card-text>
          </v-card>
        </v-col>
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="ListDLLs : DLL non signées en mémoire" :subtitle="dlls ? `${dlls.unsigned_count} DLL non signée(s) · ${dlls.risky_count} depuis AppData/Temp` : 'Repère les modules injectés dans les programmes'" icon="mdi-puzzle-outline" :color="dlls?.risky_count ? 'warning' : 'primary'">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_unsigned_dlls" :disabled="!ready" @click="refresh('get_unsigned_dlls')" />
            </CardTitle>
            <v-card-text>
              <v-alert v-if="dlls && !dlls.unsigned_count" type="success" variant="tonal" density="compact">Aucune DLL non signée chargée.</v-alert>
              <v-list v-if="dlls?.unsigned_count" density="compact" class="bg-transparent list-scroll">
                <v-list-item v-for="d in dlls.dlls.slice(0, 40)" :key="d.path" :title="d.path" :subtitle="d.processes.join(', ')">
                  <template #prepend><v-icon :icon="d.risky ? 'mdi-alert' : 'mdi-puzzle-outline'" :color="d.risky ? 'error' : undefined" /></template>
                </v-list-item>
              </v-list>
            </v-card-text>
          </v-card>
        </v-col>
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="Sigcheck : fichiers non signés" :subtitle="unsigned ? `${unsigned.unsigned_count} fichier(s) non signé(s) dans ${unsigned.path}` : 'Un pilote système non signé est anormal sur Windows 10/11'" icon="mdi-certificate-outline" :color="unsigned?.unsigned_count ? 'warning' : 'primary'" />
            <v-card-text>
              <div class="d-flex ga-2 mb-2">
                <v-text-field v-model="sigPath" label="Dossier" density="compact" hide-details />
                <v-btn variant="tonal" :loading="store.loading.get_unsigned_files" :disabled="!ready" @click="refresh('get_unsigned_files', { path: sigPath, recursive: sigRec })">Vérifier</v-btn>
              </div>
              <v-checkbox v-model="sigRec" label="Inclure les sous-dossiers (plus lent)" density="compact" hide-details />
              <v-alert v-if="unsigned && !unsigned.unsigned_count" type="success" variant="tonal" density="compact" class="mt-3">Tous les exécutables de ce dossier sont signés.</v-alert>
              <v-list v-if="unsigned?.unsigned_count" density="compact" class="bg-transparent">
                <v-list-item v-for="f in unsigned.files" :key="f.path" :title="f.path" :subtitle="[f.company, f.product, f.version].filter(Boolean).join(' · ') || 'Aucune information éditeur'" prepend-icon="mdi-file-alert-outline" />
              </v-list>
            </v-card-text>
          </v-card>
        </v-col>
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="Streams : données cachées (ADS)" :subtitle="streams ? `${streams.unusual_count} flux inhabituel(s) · ${streams.downloaded_marks} marque(s) « téléchargé d’Internet »` : 'Flux NTFS cachés derrière des fichiers ordinaires'" icon="mdi-eye-off-outline" :color="streams?.unusual_count ? 'warning' : 'primary'" />
            <v-card-text>
              <div class="d-flex ga-2 mb-2">
                <v-text-field v-model="stPath" label="Dossier (vide : profil utilisateur)" density="compact" hide-details />
                <v-btn variant="tonal" :loading="store.loading.find_alternate_streams" :disabled="!ready" @click="refresh('find_alternate_streams', stPath ? { path: stPath } : {})">Analyser</v-btn>
              </div>
              <v-alert v-if="streams && !streams.unusual_count" type="success" variant="tonal" density="compact">Aucun flux inhabituel.</v-alert>
              <v-list v-if="streams?.unusual_count" density="compact" class="bg-transparent list-scroll">
                <v-list-item v-for="s in streams.unusual" :key="s.file + s.stream" :title="s.file" :subtitle="`:${s.stream} · ${fmt(s.size)} octets`" prepend-icon="mdi-file-hidden" />
              </v-list>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>

    <!-- Système -->
    <v-window-item value="system">
      <v-row>
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="Handle : qui bloque ce fichier ?" :subtitle="locks ? `${locks.count} verrou(s) pour « ${locks.search} »` : 'Fichier impossible à supprimer, clé USB impossible à éjecter'" icon="mdi-lock-question" />
            <v-card-text>
              <div class="d-flex ga-2">
                <v-text-field v-model="lockName" label="Nom du fichier, dossier ou lecteur (ex. E:\)" density="compact" hide-details @keyup.enter="findLocks" />
                <v-btn variant="tonal" :loading="store.loading.find_file_locks" :disabled="!ready || !lockName" @click="findLocks">Chercher</v-btn>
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
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="ProcDump : capturer un programme figé" subtitle="Vidage mémoire enregistré sur la clé, analysé si le débogueur est présent" icon="mdi-camera-timer" />
            <v-card-text>
              <div class="d-flex ga-2">
                <v-autocomplete v-model="dumpProc" :items="procItems" item-title="label" return-object label="Programme" density="compact" hide-details no-data-text="Chargement des processus…" @focus="loadProcs" />
                <v-btn color="warning" variant="flat" :loading="store.loading.capture_process_dump" :disabled="!ready || !dumpProc" @click="captureDump">Capturer</v-btn>
              </div>
              <v-sheet v-if="dumpRes" color="surface-variant" rounded="lg" class="pa-3 mt-3 text-body-2">
                <div class="font-weight-medium text-break">{{ dumpRes.dump }} ({{ dumpRes.size_mb }} Mo)</div>
                <template v-if="dumpRes.analysis">
                  <div>Module : {{ dumpRes.analysis.module || '—' }} · Exception : {{ dumpRes.analysis.exception || '—' }}</div>
                  <div class="text-medium-emphasis">{{ dumpRes.analysis.bucket }}</div>
                </template>
                <div v-else class="text-medium-emphasis">{{ dumpRes.analysis_note }}</div>
              </v-sheet>
            </v-card-text>
          </v-card>
        </v-col>
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="Coreinfo : virtualisation" :subtitle="cpu?.cpu || 'WSL, Hyper-V, émulateurs Android, machines virtuelles'" icon="mdi-cpu-64-bit" :color="cpu && !cpu.virtualization ? 'warning' : 'primary'">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_cpu_features" :disabled="!ready" @click="refresh('get_cpu_features')" />
            </CardTitle>
            <v-card-text v-if="cpu">
              <v-alert :type="cpu.virtualization ? 'success' : 'warning'" variant="tonal" density="compact" class="mb-2">{{ cpu.note }}</v-alert>
              <v-list density="compact" class="bg-transparent">
                <v-list-item v-for="f in cpu.features" :key="f.name" :title="f.name" :subtitle="f.description">
                  <template #append><v-icon :icon="f.present ? 'mdi-check-circle' : 'mdi-minus-circle-outline'" :color="f.present ? 'success' : undefined" /></template>
                </v-list-item>
              </v-list>
            </v-card-text>
          </v-card>
        </v-col>
        <v-col cols="12" lg="6">
          <v-card class="h-100">
            <CardTitle title="PendMoves : opérations au redémarrage" :subtitle="moves ? `${moves.count} opération(s) : ${moves.replacements} remplacement(s), ${moves.deletions} suppression(s)` : 'Fichiers que Windows modifiera au prochain démarrage'" icon="mdi-restart-alert">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_pending_file_moves" :disabled="!ready" @click="refresh('get_pending_file_moves')" />
            </CardTitle>
            <v-card-text>
              <v-alert v-if="moves && !moves.count" type="success" variant="tonal" density="compact">Aucune opération en attente.</v-alert>
              <v-list v-if="moves?.count" density="compact" class="bg-transparent list-scroll">
                <v-list-item v-for="(m, i) in moves.moves" :key="i" :title="m.source" :subtitle="m.target === 'DELETE' ? 'Suppression' : '→ ' + m.target" />
              </v-list>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>

    <!-- Réseau -->
    <v-window-item value="network">
      <v-row>
        <v-col cols="12" lg="7">
          <v-card class="h-100">
            <CardTitle title="Connexions par programme (Tcpvcon)" :subtitle="tcp ? `${tcp.total} connexion(s)` : 'Qui communique avec Internet ?'" icon="mdi-lan-connect">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_tcp_connections" :disabled="!ready" @click="refresh('get_tcp_connections')" />
            </CardTitle>
            <v-data-table v-if="tcp" :headers="tcpHeaders" :items="tcp.by_process" density="compact" :items-per-page="12">
              <template #item.remotes="{ item }">
                <div class="text-caption text-truncate path">{{ (item.remotes || []).join(', ') }}</div>
              </template>
            </v-data-table>
          </v-card>
        </v-col>
        <v-col cols="12" lg="5">
          <v-card class="h-100">
            <CardTitle title="PsPing : latence TCP" subtitle="Fonctionne même si le ping classique est bloqué" icon="mdi-timer-outline" />
            <v-card-text>
              <div class="d-flex ga-2 mb-4">
                <v-text-field v-model="pingTarget" label="Hôte:port" density="compact" hide-details />
                <v-btn variant="tonal" :loading="store.loading.tcp_ping" :disabled="!ready" @click="refresh('tcp_ping', { target: pingTarget })">Mesurer</v-btn>
              </div>
              <v-row v-if="ping" dense>
                <v-col v-for="m in pingStats" :key="m.label" cols="6">
                  <v-sheet color="surface-variant" rounded="lg" class="pa-3">
                    <div class="text-h5 font-weight-bold">{{ m.value }}</div>
                    <div class="text-caption text-medium-emphasis">{{ m.label }}</div>
                  </v-sheet>
                </v-col>
              </v-row>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>
  </v-window>
</template>

<script setup>
import { computed, h, onMounted, ref } from 'vue'
import { VChip } from 'vuetify/components'
import { store, ensure, refresh, runAction, notify, fmt, fmtDate } from '../store'
import { api } from '../api'
import CardTitle from '../components/CardTitle.vue'

// Pastille VirusTotal : « 3/72 » en rouge, « 0/72 » en vert, sinon le statut.
const VTChip = (props) => {
  const v = props.vt
  if (!v) return null
  const color = v.positives >= 3 ? 'error' : v.positives > 0 ? 'warning' : v.total ? 'success' : undefined
  // Fichier jamais vu par VirusTotal, ou erreur de la requête (texte de Windows).
  const text = v.total ? `${v.positives}/${v.total}` : /^unknown$/i.test(v.status) ? 'Inconnu' : 'Non vérifié'
  return h(VChip, { size: 'small', variant: 'tonal', color, prependIcon: 'mdi-virus-outline', title: v.status }, () => text)
}
VTChip.props = ['vt']

const tab = ref('tools')
const tools = ref([])
async function loadTools() {
  tools.value = (await api.SysTools()) || []
}
onMounted(async () => {
  await refresh('get_sysinternals_status')
  await loadTools()
  ensure('get_autoruns', 'get_unsigned_files', 'get_unsigned_dlls', 'get_cpu_features', 'get_tcp_connections', 'get_pending_file_moves')
})

const status = computed(() => store.results.get_sysinternals_status)
const ready = computed(() => !!status.value?.installed)
const statusText = computed(() => {
  const s = status.value
  if (!s) return ''
  if (!s.installed) return 'Non installé sur la clé'
  return `${s.files} fichiers · ${s.size_mb} Mo${s.date ? ' · ' + fmtDate(s.date) : ''}`
})

const full = ref(false)
async function install() {
  const r = await runAction('sysinternals_install', { complete: full.value }, {
    title: status.value?.installed ? 'Mettre à jour Sysinternals ?' : 'Installer Sysinternals sur la clé ?',
    text: (full.value ? 'Suite complète : environ 360 Mo à télécharger' : '15 outils essentiels (Autoruns, Sigcheck, Handle, Process Explorer, Process Monitor, TCPView, RAMMap, DiskMon, ZoomIt, ListDLLs, ProcDump, Coreinfo, Streams, PendMoves, PsTools)') + ', depuis download.sysinternals.com (Microsoft), extraits dans tools\\sysinternals sur la clé. Le PC n’est pas modifié.',
    refreshAfter: ['get_sysinternals_status'],
  })
  if (r) await loadTools()
}

const order = ['procexp', 'autoruns', 'procmon', 'tcpview', 'rammap', 'diskmon', 'ZoomIt', 'vmmap', 'DiskView', 'disk2vhd', 'AccessEnum', 'ShareEnum', 'LoadOrd', 'Winobj', 'Desktops', 'Bginfo']
const icons = {
  procexp: 'mdi-chip', autoruns: 'mdi-rocket-launch-outline', procmon: 'mdi-pulse', tcpview: 'mdi-lan-connect', rammap: 'mdi-memory', diskmon: 'mdi-harddisk',
  ZoomIt: 'mdi-magnify-plus-outline', vmmap: 'mdi-chart-tree', DiskView: 'mdi-chart-pie', disk2vhd: 'mdi-content-save-all-outline', AccessEnum: 'mdi-account-lock-outline',
  ShareEnum: 'mdi-folder-network-outline', LoadOrd: 'mdi-sort-numeric-ascending', Winobj: 'mdi-file-tree-outline', Desktops: 'mdi-monitor-multiple', Bginfo: 'mdi-wallpaper',
}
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

// Autoruns
const withMs = ref(false)
const arVT = ref(false)
const filter = ref('all')
const search = ref('')
const autoruns = computed(() => store.results.get_autoruns)
const arSubtitle = computed(() => {
  const a = autoruns.value
  if (!a) return 'Services, pilotes, tâches, extensions, navigateurs… avec vérification des signatures (1 à 5 min)'
  return `${a.total} élément(s)${withMs.value ? '' : ' hors Microsoft'} · ${a.suspicious_count} à vérifier en priorité · ${a.unsigned_count} non signé(s) · ${a.orphan_count} orphelin(s)`
})
const rank = (e) => (e.risk === 'élevé' ? 0 : e.risk ? 1 : e.orphan ? 3 : 2)
const arItems = computed(() =>
  (autoruns.value?.entries || [])
    .filter((e) => filter.value === 'all' || (filter.value === 'risk' ? !!e.risk : e.orphan))
    .sort((a, b) => rank(a) - rank(b)),
)
const arHeaders = computed(() => [
  { title: 'Élément', key: 'entry' },
  { title: 'Catégorie', key: 'category', width: 140 },
  { title: 'Signature', key: 'signer', width: 240 },
  ...(autoruns.value?.entries?.some((e) => e.vt) ? [{ title: 'VirusTotal', key: 'vt', width: 120 }] : []),
  { title: 'État', key: 'risk', width: 130 },
  { title: 'Actif', key: 'enabled', width: 70 },
])

// Signatures, VirusTotal, DLL, flux
const sigPath = ref('C:\\Windows\\System32\\drivers')
const sigRec = ref(false)
const unsigned = computed(() => store.results.get_unsigned_files)
const vtPath = ref('')
const vt = computed(() => store.results.virustotal_check)
const dlls = computed(() => store.results.get_unsigned_dlls)
const stPath = ref('')
const streams = computed(() => store.results.find_alternate_streams)

// Système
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

const dumpProc = ref(null)
const procItems = computed(() => {
  const t = store.results.get_top_processes || {}
  const seen = new Set()
  return [...(t.by_cpu || []), ...(t.by_ram || []), ...(t.by_io || [])]
    .filter((p) => !seen.has(p.pid) && seen.add(p.pid))
    .map((p) => ({ pid: p.pid, name: p.name, label: `${p.name} (PID ${p.pid})` }))
})
const loadProcs = () => ensure('get_top_processes')
const dumpRes = ref(null)
async function captureDump() {
  const p = dumpProc.value
  const r = await runAction('capture_process_dump', { pid: p.pid, name: p.name }, {
    title: `Capturer ${p.name} (PID ${p.pid}) ?`,
    text: 'ProcDump enregistre l’état du programme sur la clé sans l’arrêter (quelques secondes de pause). Le vidage peut contenir des données personnelles : à supprimer après l’intervention.',
    refreshAfter: [],
  })
  if (r?.status === 'ok') dumpRes.value = r.data
}
const cpu = computed(() => store.results.get_cpu_features)
const moves = computed(() => store.results.get_pending_file_moves)

// Réseau
const tcp = computed(() => store.results.get_tcp_connections)
const tcpHeaders = [
  { title: 'Programme', key: 'process' },
  { title: 'Établies', key: 'established', width: 100 },
  { title: 'En écoute', key: 'listening', width: 100 },
  { title: 'Destinations', key: 'remotes' },
]
const pingTarget = ref('1.1.1.1:443')
const ping = computed(() => store.results.tcp_ping?.stats)
const pingStats = computed(() => {
  const s = ping.value
  return [
    { label: 'Moyenne', value: `${fmt(s.avg_ms)} ms` },
    { label: 'Pertes', value: `${fmt(s.loss_pct)} %` },
    { label: 'Minimum', value: `${fmt(s.min_ms)} ms` },
    { label: 'Maximum', value: `${fmt(s.max_ms)} ms` },
  ]
})
</script>

<style scoped>
.filter {
  max-width: 220px;
}
.path {
  max-width: 480px;
}
.lock-path {
  max-width: 340px;
}
.list-scroll {
  max-height: 360px;
  overflow-y: auto;
}
</style>

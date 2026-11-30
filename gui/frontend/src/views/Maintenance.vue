<template>
  <v-alert v-if="store.info.dry_run" type="warning" variant="tonal" icon="mdi-shield-off-outline" class="mb-6">
    Mode simulation actif : les actions sont journalisées mais rien n'est modifié sur le PC.
  </v-alert>
  <v-card class="mb-6">
    <CardTitle title="Windows Update" :subtitle="pending ? `${pending.count} mise(s) à jour en attente · ${fmt(pending.total_mb)} Mo` : 'Recherche des mises à jour : 1 à 5 minutes'" icon="mdi-microsoft-windows" color="primary">
      <div class="d-flex ga-2">
        <v-btn variant="tonal" prepend-icon="mdi-magnify" :loading="store.loading.get_pending_updates" @click="refresh('get_pending_updates')">Rechercher</v-btn>
        <v-btn color="primary" variant="flat" prepend-icon="mdi-download" :disabled="!pending?.count" :loading="store.loading.install_updates" @click="installUpdates">Installer</v-btn>
      </div>
    </CardTitle>
    <v-data-table v-if="pending?.count" :headers="updHeaders" :items="pending.updates" hide-default-footer density="compact">
      <template #item.size_mb="{ item }">{{ fmt(item.size_mb) }} Mo</template>
      <template #item.reboot="{ item }"><v-icon v-if="item.reboot" icon="mdi-restart" color="warning" size="18" /></template>
    </v-data-table>
  </v-card>
  <v-row class="mb-2">
    <v-col cols="12" lg="7">
      <v-card class="h-100">
        <CardTitle title="Historique Windows Update" :subtitle="hist ? `${hist.total} installation(s) · ${hist.failed_count} échec(s)` : ''" icon="mdi-history" :color="hist?.repeated_failures?.length ? 'warning' : 'primary'">
          <div class="d-flex ga-2">
            <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_update_history" @click="refresh('get_update_history')" />
            <v-btn color="warning" variant="flat" prepend-icon="mdi-wrench" :loading="store.loading.reset_windows_update" @click="resetWU">Réparer</v-btn>
          </div>
        </CardTitle>
        <v-card-text v-if="hist">
          <v-alert v-for="r in hist.repeated_failures" :key="r.title" type="warning" variant="tonal" density="compact" class="mb-2">
            Échoue {{ r.failures }} fois : {{ r.title }}
          </v-alert>
          <v-alert v-if="!hist.failed_count" type="success" variant="tonal" density="compact" class="mb-2">Aucun échec d'installation récent.</v-alert>
          <v-list density="compact" class="bg-transparent">
            <v-list-item v-for="(h, i) in histItems" :key="i" :title="h.title" :subtitle="fmtDate(h.date) + (h.code ? ` · ${h.code}` : '') + (h.hint ? ` · ${h.hint}` : '')">
              <template #prepend>
                <v-icon :icon="h.failed ? 'mdi-close-circle' : 'mdi-check-circle'" :color="h.failed ? 'error' : 'success'" />
              </template>
            </v-list-item>
          </v-list>
          <v-btn v-if="hist.history.length > 8" variant="text" size="small" @click="allHist = !allHist">{{ allHist ? 'Moins' : `Tout afficher (${hist.history.length})` }}</v-btn>
        </v-card-text>
      </v-card>
    </v-col>
    <v-col cols="12" lg="5">
      <v-card class="h-100">
        <CardTitle title="Imprimantes" :subtitle="prn ? `Spouleur : ${prn.spooler || '—'} · ${prn.spool_files} fichier(s) dans la file` : ''" icon="mdi-printer-outline" :color="prnBlocked ? 'warning' : 'primary'">
          <div class="d-flex ga-2">
            <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_printers" @click="refresh('get_printers')" />
            <v-btn color="warning" variant="flat" prepend-icon="mdi-printer-off-outline" :loading="store.loading.clear_print_queue" @click="clearQueue">Débloquer</v-btn>
          </div>
        </CardTitle>
        <v-list v-if="prn" density="compact" class="bg-transparent">
          <v-list-item v-for="p in prn.printers" :key="p.name" :title="p.name" :subtitle="`${p.status || '—'} · ${p.port}`">
            <template #prepend><v-icon :icon="p.default ? 'mdi-star' : 'mdi-printer'" :color="p.default ? 'amber' : undefined" /></template>
            <template #append>
              <v-chip v-if="p.jobs" size="small" :color="p.jobs_error ? 'error' : 'info'" variant="tonal">{{ p.jobs }} travail(aux)</v-chip>
            </template>
          </v-list-item>
        </v-list>
      </v-card>
    </v-col>
  </v-row>

  <v-row>
    <v-col v-for="a in actions" :key="a.tool" cols="12" md="6" xl="4">
      <v-card class="h-100 d-flex flex-column">
        <v-card-item>
          <template #prepend>
            <v-avatar :color="a.color" variant="tonal" rounded="lg" size="44"><v-icon :icon="a.icon" /></v-avatar>
          </template>
          <v-card-title class="text-subtitle-1 font-weight-bold">{{ a.title }}</v-card-title>
          <v-card-subtitle>{{ a.duration }}</v-card-subtitle>
          <template #append>
            <v-chip size="small" :color="riskColor(a.risk)" variant="tonal">{{ a.risk }}</v-chip>
          </template>
        </v-card-item>
        <v-card-text class="flex-grow-1">
          {{ a.text }}
          <v-select v-if="a.tool === 'set_power_plan'" v-model="plan" :items="plans" item-title="name" item-value="guid" label="Mode d'alimentation" class="mt-4" hide-details />
          <v-text-field v-if="a.tool === 'schedule_chkdsk'" v-model="drive" label="Lecteur" class="mt-4" hide-details />
          <v-text-field v-if="a.tool === 'restart_service'" v-model="service" label="Nom du service (ex. Spooler)" class="mt-4" hide-details />
        </v-card-text>
        <v-card-actions class="px-4 pb-4">
          <v-chip v-if="results[a.tool]" size="small" :color="results[a.tool].status === 'ok' ? 'success' : results[a.tool].status === 'simulé' ? 'info' : 'error'" variant="tonal" prepend-icon="mdi-history">
            {{ results[a.tool].status }}
          </v-chip>
          <v-spacer />
          <v-btn v-if="results[a.tool]" variant="text" @click="show = results[a.tool]">Résultat</v-btn>
          <v-btn :color="a.color" variant="flat" :loading="store.loading[a.tool]" :prepend-icon="a.btnIcon || 'mdi-play'" @click="run(a)">{{ a.btn }}</v-btn>
        </v-card-actions>
      </v-card>
    </v-col>
  </v-row>

  <v-dialog :model-value="!!show" max-width="720" @update:model-value="show = null">
    <v-card v-if="show">
      <v-card-title class="pa-4">{{ show.label }}</v-card-title>
      <v-card-text>
        <v-sheet color="surface-variant" rounded="lg" class="pa-4 mono text-body-2 text-pre-wrap overflow-auto">{{ pretty(show) }}</v-sheet>
      </v-card-text>
      <v-card-actions><v-spacer /><v-btn @click="show = null">Fermer</v-btn></v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { store, ensure, runAction, refresh, fmt, fmtDate } from '../store'
import CardTitle from '../components/CardTitle.vue'

onMounted(() => ensure('get_power_plan', 'get_update_history', 'get_printers'))

const hist = computed(() => store.results.get_update_history)
const allHist = ref(false)
const histItems = computed(() => {
  const h = hist.value?.history || []
  return allHist.value ? h : h.slice(0, 8)
})
async function resetWU() {
  const r = await runAction('reset_windows_update', {}, {
    title: 'Réparer Windows Update ?',
    text: 'Arrêt des services de mise à jour, renommage des caches SoftwareDistribution et catroot2 (conservés en .old), puis redémarrage des services. Les mises à jour déjà installées restent. À compléter par DISM puis SFC.',
    refreshAfter: ['get_update_history'],
  })
  if (r) results.reset_windows_update = r
}
const prn = computed(() => store.results.get_printers)
const prnBlocked = computed(() => prn.value?.printers?.some((p) => p.jobs_error) || false)
async function clearQueue() {
  const r = await runAction('clear_print_queue', {}, {
    title: "Vider la file d'impression ?",
    text: `Tous les documents en attente (${prn.value?.spool_files ?? 0} fichier(s)) seront supprimés et le spouleur redémarré. Il faudra relancer les impressions.`,
    refreshAfter: ['get_printers'],
  })
  if (r) results.clear_print_queue = r
}

const results = reactive({})
const pending = computed(() => store.results.get_pending_updates)
const updHeaders = [
  { title: 'Mise à jour', key: 'title' },
  { title: 'KB', key: 'kb', width: 120 },
  { title: 'Taille', key: 'size_mb', width: 100 },
  { title: 'Gravité', key: 'severity', width: 110 },
  { title: 'Redém.', key: 'reboot', width: 80 },
]
async function installUpdates() {
  const r = await runAction('install_updates', {}, {
    title: 'Installer les mises à jour ?',
    text: `${pending.value.count} mise(s) à jour (${fmt(pending.value.total_mb)} Mo) seront téléchargées et installées. Cela peut durer longtemps ; un redémarrage peut être nécessaire.`,
    refreshAfter: ['get_pending_updates', 'get_updates_security'],
  })
  if (r) results.install_updates = r
}
const show = ref(null)
const drive = ref('C:')
const service = ref('Spooler')
const plan = ref(null)
const plans = computed(() => store.results.get_power_plan?.plans || [])
watch(plans, (p) => {
  if (!plan.value) plan.value = p.find((x) => x.active)?.guid || null
}, { immediate: true })

const actions = [
  { tool: 'create_restore_point', title: 'Point de restauration', icon: 'mdi-backup-restore', color: 'primary', risk: 'Sans risque', duration: '≈ 1 min', btn: 'Créer', text: 'Sauvegarde l’état du système. Fait automatiquement avant la première action de la session ; Windows en autorise un par 24 h.' },
  { tool: 'run_dism', title: "Réparer l'image Windows (DISM)", icon: 'mdi-wrench-cog-outline', color: 'primary', risk: 'Sans risque', duration: '10 à 40 min', btn: 'Lancer', text: 'Répare le magasin de composants de Windows. À lancer avant SFC. Connexion Internet conseillée.' },
  { tool: 'run_sfc', title: 'Vérifier les fichiers système (SFC)', icon: 'mdi-file-check-outline', color: 'primary', risk: 'Sans risque', duration: '10 à 30 min', btn: 'Lancer', text: 'Vérifie et répare les fichiers système protégés (sfc /scannow).' },
  { tool: 'set_power_plan', title: "Mode d'alimentation", icon: 'mdi-lightning-bolt-outline', color: 'secondary', risk: 'Réversible', duration: 'Immédiat', btn: 'Appliquer', btnIcon: 'mdi-check', text: 'Évite le mode « Économie d’énergie » sur un PC fixe : il bride le processeur.' },
  { tool: 'schedule_chkdsk', title: 'Vérification du disque', icon: 'mdi-harddisk-remove', color: 'warning', risk: 'Redémarrage long', duration: 'Au prochain démarrage', btn: 'Programmer', btnIcon: 'mdi-calendar-check', text: 'Programme un chkdsk complet au redémarrage. Sauvegardez d’abord si le disque montre des erreurs.' },
  { tool: 'restart_service', title: 'Redémarrer un service', icon: 'mdi-cog-refresh-outline', color: 'info', risk: 'Réversible', duration: 'Quelques secondes', btn: 'Redémarrer', text: 'Utile pour un spouleur d’impression bloqué ou un service planté. Les services système critiques sont protégés.' },
]

const riskColor = (r) => ({ 'Sans risque': 'success', Réversible: 'info', 'Redémarrage long': 'warning' })[r] || 'default'

async function run(a) {
  let input = {}
  if (a.tool === 'set_power_plan') {
    if (!plan.value) return
    input = { guid: plan.value }
  }
  if (a.tool === 'schedule_chkdsk') input = { drive: drive.value }
  if (a.tool === 'restart_service') input = { name: service.value }
  const r = await runAction(a.tool, input, { title: a.title, text: a.text + `\n\nDurée : ${a.duration}.`, refreshAfter: a.tool === 'set_power_plan' ? ['get_power_plan'] : [] })
  if (r) results[a.tool] = r
}

const pretty = (r) => (typeof r.data === 'string' ? r.data : JSON.stringify(r.data, null, 2)) + (r.error ? '\n\nErreur : ' + r.error : '')
</script>

<style scoped>
.mono {
  font-family: Consolas, 'Cascadia Mono', monospace;
  max-height: 420px;
}
</style>

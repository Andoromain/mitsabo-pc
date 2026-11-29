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
import { store, ensure, runAction, refresh, fmt } from '../store'
import CardTitle from '../components/CardTitle.vue'

onMounted(() => ensure('get_power_plan'))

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

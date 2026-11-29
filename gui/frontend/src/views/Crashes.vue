<template>
  <v-row>
    <v-col v-for="k in kpis" :key="k.label" cols="12" sm="6" lg="3">
      <v-card class="pa-4 h-100">
        <div class="d-flex align-center ga-3">
          <v-avatar :color="k.color" variant="tonal" rounded="lg" size="44"><v-icon :icon="k.icon" /></v-avatar>
          <div class="min-w-0">
            <div class="text-caption text-medium-emphasis">{{ k.label }}</div>
            <div class="text-h6 font-weight-bold text-truncate">{{ k.value }}</div>
          </div>
        </div>
      </v-card>
    </v-col>

    <v-col cols="12">
      <v-card>
        <CardTitle title="Plantages enregistrés" :subtitle="subtitle" icon="mdi-monitor-off" color="error">
          <div class="d-flex ga-2">
            <v-btn variant="tonal" prepend-icon="mdi-refresh" :loading="store.loading.get_crash_dumps_quick" @click="refresh('get_crash_dumps_quick')">Relire</v-btn>
            <v-btn color="primary" variant="flat" prepend-icon="mdi-microscope" :loading="store.loading.get_crash_dumps" @click="deep">Analyse approfondie</v-btn>
          </div>
        </CardTitle>

        <v-alert v-if="bsod && bsod.dump_enabled === false" type="warning" variant="tonal" class="mx-4 mb-4" icon="mdi-content-save-off">
          L'enregistrement des vidages mémoire est désactivé : le prochain écran bleu ne laissera aucun fichier à analyser.
          <template #append>
            <v-btn color="warning" variant="flat" :loading="store.loading.enable_minidumps" @click="enableDumps">Activer</v-btn>
          </template>
        </v-alert>

        <v-expansion-panels v-if="dumps.length" variant="accordion" class="px-4 pb-4">
          <v-expansion-panel v-for="d in dumps" :key="d.file" bg-color="surface-variant" rounded="lg">
            <v-expansion-panel-title>
              <div class="d-flex align-center flex-wrap ga-3 w-100">
                <span class="text-body-2 text-medium-emphasis date">{{ fmtDate(d.date) }}</span>
                <v-chip size="small" color="error" variant="tonal" class="mono">{{ d.code || '—' }}</v-chip>
                <span class="font-weight-medium">{{ d.name || d.error }}</span>
                <v-spacer />
                <v-chip v-if="culprit(d)" size="small" color="warning" variant="flat" prepend-icon="mdi-puzzle-outline">{{ culprit(d) }}</v-chip>
                <v-chip v-if="d.deep" size="small" color="primary" variant="tonal" prepend-icon="mdi-microscope">cdb</v-chip>
              </div>
            </v-expansion-panel-title>
            <v-expansion-panel-text>
              <v-row>
                <v-col cols="12" lg="6">
                  <div class="text-body-1 mb-3">{{ d.meaning }}</div>
                  <v-alert type="info" variant="tonal" density="compact" icon="mdi-wrench" class="mb-3">{{ d.advice }}</v-alert>
                  <div v-if="culprit(d)" class="mb-3">
                    <div class="text-subtitle-2">Pilote en cause</div>
                    <div class="text-h6">{{ culprit(d) }}</div>
                    <div class="text-caption text-medium-emphasis">{{ d.deep?.image ? 'Désigné par le débogueur Microsoft (!analyze -v) : ' + d.deep.image + (d.deep.version ? ' · version ' + d.deep.version : '') : 'Probable : ' + d.culprit_how }}</div>
                    <div v-if="culprit(d) === 'Noyau Windows'" class="text-body-2 mt-1">Aucun pilote tiers identifié : la cause est souvent matérielle (RAM, disque, surchauffe) ou le vidage n'est pas un plantage.</div>
                  </div>
                  <div v-if="d.stack_drivers?.length">
                    <div class="text-subtitle-2 mb-1">Pilotes présents dans la pile d'appels</div>
                    <div class="d-flex flex-wrap ga-1">
                      <v-chip v-for="s in d.stack_drivers" :key="s" size="small" variant="outlined" :color="s === culprit(d) ? 'warning' : undefined">{{ s }}</v-chip>
                    </div>
                  </div>
                  <v-alert v-for="n in d.notes || []" :key="n" type="warning" variant="text" density="compact" class="px-0">{{ n }}</v-alert>
                  <v-alert v-if="d.error" type="error" variant="tonal" density="compact">{{ d.error }}</v-alert>
                </v-col>
                <v-col cols="12" lg="6">
                  <v-table density="compact" class="bg-transparent">
                    <tbody>
                      <tr><td class="text-medium-emphasis">Fichier</td><td class="text-caption">{{ d.file }}</td></tr>
                      <tr><td class="text-medium-emphasis">Type de vidage</td><td>{{ d.type }} · {{ fmt(d.size_kb) }} Ko</td></tr>
                      <tr><td class="text-medium-emphasis">Cause probable</td><td>{{ d.suspect }}</td></tr>
                      <tr v-for="(p, i) in d.params || []" :key="i"><td class="text-medium-emphasis">Paramètre {{ i + 1 }}</td><td class="mono text-caption">{{ p }}</td></tr>
                      <tr v-if="d.deep?.bucket"><td class="text-medium-emphasis">Signature (bucket)</td><td class="mono text-caption">{{ d.deep.bucket }}</td></tr>
                      <tr v-if="d.deep?.process"><td class="text-medium-emphasis">Processus</td><td>{{ d.deep.process }}</td></tr>
                    </tbody>
                  </v-table>
                  <template v-if="d.deep?.stack?.length">
                    <div class="text-subtitle-2 mt-3 mb-1">Pile d'appels (cdb)</div>
                    <v-sheet color="surface" rounded="lg" class="pa-3 mono text-caption text-pre-wrap">{{ d.deep.stack.join('\n') }}</v-sheet>
                  </template>
                  <v-alert v-if="d.deep?.error" type="warning" variant="tonal" density="compact" class="mt-3">Analyse cdb : {{ d.deep.error }}</v-alert>
                </v-col>
              </v-row>
            </v-expansion-panel-text>
          </v-expansion-panel>
        </v-expansion-panels>
        <EmptyState v-else icon="mdi-check-decagram" title="Aucun fichier de vidage" text="Aucun minidump dans C:\Windows\Minidump. Si des écrans bleus ont eu lieu, vérifiez que l'enregistrement des vidages est activé." />
      </v-card>
    </v-col>

    <v-col cols="12" lg="6">
      <v-card class="h-100">
        <CardTitle title="Codes d'arrêt (journal, 90 jours)" icon="mdi-chart-bar" color="warning" />
        <apexchart v-if="codes.length" type="bar" :height="260" :options="codeOptions" :series="[{ name: 'Plantages', data: codes.map((c) => c.count) }]" />
        <EmptyState v-else icon="mdi-check-decagram" title="Aucun écran bleu dans le journal" />
      </v-card>
    </v-col>
    <v-col cols="12" lg="6">
      <v-card class="h-100">
        <CardTitle title="Analyse approfondie (cdb)" icon="mdi-microscope" :color="info?.cdb?.available ? 'success' : 'info'" />
        <v-card-text v-if="info?.cdb?.available">
          Débogueur Microsoft trouvé : <span class="mono text-caption">{{ info.cdb.path }}</span>. « Analyse approfondie » lance <span class="mono">!analyze -v</span> sur les 3 vidages les plus récents : module et version exacts du pilote. Les symboles sont téléchargés depuis Microsoft (Internet requis) puis gardés sur la clé.
        </v-card-text>
        <v-card-text v-else>
          <p class="mb-3">Sans débogueur, le pilote est déduit comme dans BlueScreenView : adresse fautive puis pile d'appels. C'est fiable dans la plupart des cas.</p>
          <p class="mb-2 font-weight-medium">Pour l'analyse exacte, une fois pour toutes :</p>
          <ol class="ml-5 text-body-2">
            <li>Installer « Debugging Tools for Windows » (Windows SDK, gratuit) sur votre PC.</li>
            <li>Copier le dossier <span class="mono">Windows Kits\10\Debuggers\x64</span> dans <span class="mono">tools\debuggers\x64</span> sur la clé.</li>
          </ol>
        </v-card-text>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { store, refresh, ensure, runAction, fmt, fmtDate, chartBase } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

onMounted(() => ensure('get_crash_dumps_quick', 'get_bsod_analysis'))

const info = computed(() => store.results.get_crash_dumps || store.results.get_crash_dumps_quick)
const dumps = computed(() => info.value?.dumps || [])
const bsod = computed(() => store.results.get_bsod_analysis)
const codes = computed(() => bsod.value?.by_code || [])
const CORE = ['ntoskrnl.exe', 'ntkrnlmp.exe', 'ntkrnlpa.exe', 'ntkrpamp.exe', 'hal.dll', 'halmacpi.dll', 'kdcom.dll', 'pshed.dll', 'werkernel.sys']
const isCore = (n) => CORE.includes((n || '').toLowerCase())
const culprit = (d) => {
  const n = d.deep?.image || d.culprit || ''
  return isCore(n) ? 'Noyau Windows' : n
}

const top = computed(() => {
  const t = info.value?.top_culprits || {}
  const e = Object.entries(t).filter(([k]) => !isCore(k)).sort((a, b) => b[1] - a[1])[0]
  return e ? `${e[0]} (${e[1]})` : '—'
})
const kpis = computed(() => [
  { label: 'Écrans bleus (90 jours)', value: bsod.value ? bsod.value.crashes_90d : '—', icon: 'mdi-monitor-off', color: bsod.value?.crashes_90d ? 'error' : 'success' },
  { label: 'Fichiers de vidage', value: info.value ? info.value.count : '—', icon: 'mdi-file-alert-outline', color: 'warning' },
  { label: 'Pilote le plus souvent en cause', value: top.value, icon: 'mdi-puzzle-outline', color: 'secondary' },
  { label: 'Enregistrement des vidages', value: bsod.value?.dump_setting || '—', icon: 'mdi-content-save-outline', color: bsod.value?.dump_enabled === false ? 'warning' : 'info' },
])
const subtitle = computed(() => (info.value ? `${info.value.count} vidage(s) lu(s), du plus récent au plus ancien` : 'Lecture des minidumps'))

const codeOptions = computed(() =>
  chartBase({
    colors: ['#ef5350'],
    plotOptions: { bar: { horizontal: true, borderRadius: 4, barHeight: '60%' } },
    xaxis: { categories: codes.value.map((c) => c.name || c.code) },
  }),
)

function deep() {
  refresh('get_crash_dumps', { deep: true })
}
function enableDumps() {
  runAction('enable_minidumps', {}, { title: 'Activer les vidages mémoire ?', text: "Windows enregistrera un fichier lors du prochain écran bleu (réglage « Automatique »), ce qui permettra d'identifier le pilote en cause.", refreshAfter: ['get_bsod_analysis'] })
}
</script>

<style scoped>
.mono {
  font-family: Consolas, 'Cascadia Mono', monospace;
}
.date {
  min-width: 130px;
}
.min-w-0 {
  min-width: 0;
}
</style>

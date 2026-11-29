<template>
  <v-row>
    <v-col cols="12" lg="8">
      <v-card class="d-flex flex-column chat">
        <CardTitle title="Assistant de maintenance" :subtitle="store.info.model" icon="mdi-robot-outline">
          <div class="d-flex ga-2">
            <v-btn v-if="busy" variant="tonal" color="error" prepend-icon="mdi-stop" @click="stop">Arrêter</v-btn>
            <v-btn variant="tonal" prepend-icon="mdi-file-document-edit-outline" :loading="reporting" :disabled="busy || !messages.length" @click="report">Rapport IA</v-btn>
          </div>
        </CardTitle>
        <v-divider />

        <div v-if="!unlocked" class="flex-grow-1 d-flex align-center justify-center">
          <v-card variant="tonal" class="pa-6 unlock">
            <div class="text-h6 mb-2">Déverrouiller l'assistant</div>
            <template v-if="store.info.has_key">
              <div class="text-body-2 text-medium-emphasis mb-4">Saisissez le mot de passe de la clé API enregistrée sur la clé USB.</div>
              <v-text-field v-model="password" type="password" label="Mot de passe" prepend-inner-icon="mdi-lock" autofocus @keyup.enter="unlock" />
              <v-btn block color="primary" variant="flat" @click="unlock">Déverrouiller</v-btn>
            </template>
            <template v-else>
              <div class="text-body-2 text-medium-emphasis mb-4">Aucune clé API enregistrée. Sans clé, utilisez le diagnostic et les outils manuels.</div>
              <v-btn block color="primary" variant="flat" @click="store.view = 'settings'">Configurer la clé</v-btn>
            </template>
          </v-card>
        </div>

        <div v-else ref="scroller" class="flex-grow-1 overflow-y-auto pa-5">
          <EmptyState v-if="!messages.length" icon="mdi-chat-question-outline" title="Décrivez le problème du PC" text="L'assistant mesure, explique ce qu'il trouve et propose des corrections que vous validez une par une.">
            <div class="d-flex flex-wrap justify-center ga-2">
              <v-chip v-for="s in suggestions" :key="s" variant="outlined" prepend-icon="mdi-lightning-bolt" @click="send(s)">{{ s }}</v-chip>
            </div>
          </EmptyState>

          <template v-for="(m, i) in messages" :key="i">
            <div v-if="m.role === 'user'" class="d-flex justify-end mb-4">
              <v-sheet color="primary" rounded="xl" class="px-4 py-3 bubble text-pre-wrap">{{ m.text }}</v-sheet>
            </div>
            <div v-else-if="m.role === 'assistant'" class="d-flex ga-3 mb-4">
              <v-avatar color="secondary" variant="tonal" size="34"><v-icon icon="mdi-robot-outline" size="20" /></v-avatar>
              <v-sheet color="surface-variant" rounded="xl" class="px-4 py-3 bubble text-pre-wrap">{{ m.text }}</v-sheet>
            </div>
            <div v-else-if="m.role === 'tool'" class="d-flex ga-2 mb-2 ml-12">
              <v-chip size="small" :color="toolColor(m)" variant="tonal">
                <template #prepend>
                  <v-progress-circular v-if="m.status === 'running'" indeterminate size="14" width="2" class="mr-2" />
                  <v-icon v-else :icon="toolIcon(m)" start />
                </template>
                {{ m.label }}<span v-if="m.duration" class="ml-2 text-medium-emphasis">{{ fmt(m.duration) }} s</span>
              </v-chip>
            </div>
            <div v-else-if="m.role === 'info'" class="text-caption text-medium-emphasis mb-2 ml-12">{{ m.text }}</div>
            <div v-else-if="m.role === 'error'" class="mb-4 ml-12"><v-alert type="error" variant="tonal" density="compact">{{ m.text }}</v-alert></div>
            <div v-else-if="m.role === 'confirm'" class="mb-4 ml-12">
              <v-card :color="m.answered === undefined ? 'warning' : 'surface-variant'" variant="tonal" class="confirm">
                <v-card-item>
                  <template #prepend><v-icon icon="mdi-hand-back-right-outline" /></template>
                  <v-card-title class="text-subtitle-1 font-weight-bold">Action proposée : {{ m.label }}</v-card-title>
                  <v-card-subtitle class="text-wrap">{{ m.description }}</v-card-subtitle>
                </v-card-item>
                <v-card-text v-if="Object.keys(m.input || {}).length">
                  <v-chip v-for="(v, k) in m.input" :key="k" size="small" class="mr-2">{{ k }} : {{ Array.isArray(v) ? v.join(', ') : v }}</v-chip>
                </v-card-text>
                <v-card-actions v-if="m.answered === undefined" class="px-4 pb-3">
                  <v-btn color="success" variant="flat" prepend-icon="mdi-check" @click="answer(m, true)">Exécuter</v-btn>
                  <v-btn variant="text" prepend-icon="mdi-close" @click="answer(m, false)">Refuser</v-btn>
                  <span v-if="store.info.dry_run" class="text-caption ml-2">Simulation : rien ne sera modifié</span>
                </v-card-actions>
                <v-card-text v-else class="pt-0">
                  <v-chip size="small" :color="m.answered ? 'success' : 'default'" variant="tonal">{{ m.answered ? 'Accepté' : 'Refusé' }}</v-chip>
                </v-card-text>
              </v-card>
            </div>
          </template>
          <div v-if="busy && !waitingConfirm" class="d-flex align-center ga-3 ml-12 text-medium-emphasis">
            <v-progress-circular indeterminate size="18" width="2" color="secondary" /> L'assistant travaille…
          </div>
        </div>

        <v-divider />
        <div class="pa-4 d-flex ga-3 align-end">
          <v-textarea v-model="input" :disabled="!unlocked" label="Décrivez le problème ou répondez à l'assistant" rows="1" auto-grow max-rows="5" hide-details @keydown.enter.exact.prevent="send()" />
          <v-btn icon="mdi-send" color="primary" size="large" :disabled="!unlocked || busy || !input.trim()" @click="send()" />
        </div>
      </v-card>
    </v-col>

    <v-col cols="12" lg="4">
      <v-card class="mb-6">
        <CardTitle title="Actions de la session" icon="mdi-format-list-checks" color="warning" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="(a, i) in actionsDone" :key="i" :title="a.label" :subtitle="a.status">
            <template #prepend><v-icon :icon="toolIcon(a)" :color="toolColor(a)" /></template>
          </v-list-item>
          <v-list-item v-if="!actionsDone.length" subtitle="Aucune action pour l'instant" />
        </v-list>
      </v-card>
      <v-card>
        <CardTitle title="Garde-fous" icon="mdi-shield-lock-outline" color="success" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="g in guards" :key="g" prepend-icon="mdi-check"><v-list-item-title class="text-wrap">{{ g }}</v-list-item-title></v-list-item>
        </v-list>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, nextTick, onMounted, ref } from 'vue'
import { api, on } from '../api'
import { store, fmt, notify, refreshInfo } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

// La conversation est conservée entre les changements d'onglet.
const chat = (window.__mitsaboChat ||= { messages: [], busy: false, bound: false })
const messages = ref(chat.messages)
const busy = ref(chat.busy)
const input = ref('')
const password = ref('')
const reporting = ref(false)
const scroller = ref(null)

const unlocked = computed(() => store.info.unlocked)
const waitingConfirm = computed(() => messages.value.some((m) => m.role === 'confirm' && m.answered === undefined))
const actionsDone = computed(() => messages.value.filter((m) => m.role === 'tool' && m.action && m.status !== 'running'))
const suggestions = ['Le PC est très lent', 'Le disque C: est plein', 'Le démarrage prend plusieurs minutes', 'Internet coupe souvent']
const guards = ['24 outils intégrés, aucun accès libre au système', 'Chaque action est validée par vous', 'Point de restauration avant la première action', 'Processus et services système protégés', 'Tout est journalisé sur la clé']

const push = (m) => {
  messages.value.push(m)
  nextTick(() => scroller.value && (scroller.value.scrollTop = scroller.value.scrollHeight))
}
const setBusy = (v) => (busy.value = chat.busy = v)

onMounted(() => {
  if (chat.bound) return
  chat.bound = true
  on('agent:text', (t) => push({ role: 'assistant', text: t }))
  on('agent:info', (t) => push({ role: 'info', text: t }))
  on('agent:tool-start', (t) => push({ role: 'tool', tool: t.tool, label: t.label, action: t.action, status: 'running' }))
  on('agent:tool-end', (r) => {
    const m = [...messages.value].reverse().find((x) => x.role === 'tool' && x.tool === r.tool && x.status === 'running')
    if (m) Object.assign(m, { status: r.status, duration: r.duration })
    if (r.status === 'ok' && r.tool.startsWith('get_')) store.results[r.tool] = r.data
  })
  on('agent:confirm', (c) => push({ role: 'confirm', ...c }))
  on('agent:error', (e) => push({ role: 'error', text: e }))
  on('agent:done', () => setBusy(false))
})

async function send(text) {
  const t = (text ?? input.value).trim()
  if (!t || busy.value) return
  input.value = ''
  push({ role: 'user', text: t })
  setBusy(true)
  try {
    await api.AgentSend(t)
  } catch (e) {
    setBusy(false)
    push({ role: 'error', text: String(e) })
  }
}

function answer(m, ok) {
  m.answered = ok
  api.AgentConfirm(m.id, ok)
}

function stop() {
  api.AgentStop()
  messages.value.filter((m) => m.role === 'confirm' && m.answered === undefined).forEach((m) => (m.answered = false))
}

async function unlock() {
  try {
    await api.Unlock(password.value)
    password.value = ''
    await refreshInfo()
  } catch (e) {
    notify(String(e), 'error')
  }
}

async function report() {
  reporting.value = true
  try {
    const r = await api.AgentReport()
    push({ role: 'assistant', text: r.summary })
    notify('Rapport enregistré')
    api.OpenPath(r.path).catch(() => {})
  } catch (e) {
    notify(String(e), 'error')
  } finally {
    reporting.value = false
  }
}

const toolIcon = (m) => ({ ok: 'mdi-check-circle', erreur: 'mdi-close-circle', refusé: 'mdi-cancel', simulé: 'mdi-test-tube' })[m.status] || (m.action ? 'mdi-wrench' : 'mdi-magnify')
const toolColor = (m) => ({ ok: 'success', erreur: 'error', refusé: 'default', simulé: 'info', running: 'primary' })[m.status] || 'default'
</script>

<style scoped>
.chat {
  height: calc(100vh - 140px);
  min-height: 560px;
}
.bubble {
  max-width: 78%;
}
.unlock {
  width: 420px;
}
.confirm {
  max-width: 620px;
}
</style>

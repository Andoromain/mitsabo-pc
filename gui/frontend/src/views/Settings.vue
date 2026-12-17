<template>
  <v-row>
    <v-col cols="12" lg="7">
      <v-card class="mb-6">
        <CardTitle title="Clé API Anthropic" subtitle="Chiffrée sur la clé USB (AES-256-GCM, mot de passe)" icon="mdi-key-chain-variant" />
        <v-card-text>
          <div class="d-flex flex-wrap ga-2 mb-6">
            <v-chip :color="store.info.has_key ? 'success' : 'warning'" variant="tonal" :prepend-icon="store.info.has_key ? 'mdi-check' : 'mdi-alert'">{{ store.info.has_key ? 'Clé enregistrée' : 'Aucune clé enregistrée' }}</v-chip>
            <v-chip :color="store.info.unlocked ? 'success' : 'default'" variant="tonal" :prepend-icon="store.info.unlocked ? 'mdi-lock-open-variant' : 'mdi-lock'">{{ store.info.unlocked ? 'Déverrouillée pour cette session' : 'Verrouillée' }}</v-chip>
            <v-chip v-if="store.info.env_key" color="info" variant="tonal">Variable ANTHROPIC_API_KEY détectée</v-chip>
          </div>
          <v-form @submit.prevent="saveKey">
            <v-text-field v-model="key" label="Clé API (sk-ant-…)" type="password" prepend-inner-icon="mdi-key" class="mb-3" />
            <v-row dense>
              <v-col cols="6"><v-text-field v-model="pw1" label="Mot de passe (8 caractères min.)" type="password" /></v-col>
              <v-col cols="6"><v-text-field v-model="pw2" label="Confirmer" type="password" :error-messages="pw2 && pw1 !== pw2 ? 'Différent' : ''" /></v-col>
            </v-row>
            <v-btn type="submit" color="primary" variant="flat" prepend-icon="mdi-content-save-outline" :disabled="!key || pw1.length < 8 || pw1 !== pw2">Enregistrer la clé</v-btn>
          </v-form>
        </v-card-text>
      </v-card>
      <v-card>
        <CardTitle title="Modèle de l'assistant" icon="mdi-brain" color="secondary" />
        <v-card-text>
          <v-combobox v-model="model" :items="models" label="Modèle" hint="Sonnet : bon équilibre · Opus : plus puissant · Haiku : plus rapide et moins cher" persistent-hint />
          <v-btn class="mt-4" variant="tonal" @click="saveModel">Appliquer</v-btn>
        </v-card-text>
      </v-card>
    </v-col>
    <v-col cols="12" lg="5">
      <v-card class="mb-6">
        <CardTitle title="Windows-MCP : uv" :subtitle="uvText" icon="mdi-monitor-eye" :color="uv?.installed ? 'success' : 'warning'">
          <v-btn :color="uv?.installed ? undefined : 'primary'" :variant="uv?.installed ? 'tonal' : 'flat'" prepend-icon="mdi-download" :loading="store.loading.uv_install" @click="installUV">
            {{ uv?.installed ? 'Réinstaller' : 'Installer uv' }}
          </v-btn>
        </CardTitle>
        <v-card-text class="text-body-2 text-medium-emphasis pt-0">
          uv lance Windows-MCP, qui permet à l'assistant de voir et piloter l'écran. Téléchargé depuis sa release officielle sur GitHub, empreinte vérifiée, dans tools\uv sur la clé. L'assistant le fait aussi tout seul au premier lancement. Rien n'est installé sur le PC.
        </v-card-text>
      </v-card>
      <v-card>
        <CardTitle title="À propos" icon="mdi-information-outline" color="info" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item title="Version" :subtitle="store.info.version" />
          <v-list-item title="Dossier de travail" :subtitle="store.info.base_dir" />
          <v-list-item title="Machine" :subtitle="store.info.machine" />
          <v-list-item title="Sécurité">
            <v-list-item-subtitle class="text-wrap">L'assistant n'a pas d'accès libre au système : il ne peut utiliser que les 53 outils intégrés, et chaque action est validée par le technicien. Un point de restauration est créé avant la première action.</v-list-item-subtitle>
          </v-list-item>
        </v-list>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { store, notify, refreshInfo, refresh, runAction } from '../store'
import CardTitle from '../components/CardTitle.vue'

onMounted(() => refresh('get_uv_status'))
const uv = computed(() => store.results.get_uv_status)
const uvText = computed(() => {
  const s = uv.value
  if (!s) return ''
  return s.installed ? `Installé sur la clé${s.version ? ' · version ' + s.version : ''}` : 'Pas encore sur la clé'
})
async function installUV() {
  await runAction('uv_install', {}, {
    title: uv.value?.installed ? 'Réinstaller uv ?' : 'Installer uv sur la clé ?',
    text: 'Téléchargement d’uv (≈ 20 Mo) depuis sa release officielle sur GitHub (astral-sh/uv), empreinte SHA-256 vérifiée, dans tools\\uv sur la clé. Le PC n’est pas modifié.',
    refreshAfter: ['get_uv_status'],
  })
}

const key = ref('')
const pw1 = ref('')
const pw2 = ref('')
const model = ref(store.info.model)
const models = ['claude-sonnet-5-5', 'claude-opus-5-5', 'claude-haiku-5-5']

async function saveKey() {
  try {
    await api.SetKey(key.value, pw1.value)
    key.value = pw1.value = pw2.value = ''
    notify('Clé enregistrée et déverrouillée')
    refreshInfo()
  } catch (e) {
    notify(String(e), 'error')
  }
}
async function saveModel() {
  try {
    await api.SetModel(model.value)
    notify('Modèle : ' + model.value)
    refreshInfo()
  } catch (e) {
    notify(String(e), 'error')
  }
}
</script>

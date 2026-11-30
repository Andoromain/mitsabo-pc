<template>
  <v-alert v-if="store.info.dry_run" type="warning" variant="tonal" icon="mdi-shield-off-outline" class="mb-6">
    Mode simulation actif : rien ne sera téléchargé ni installé.
  </v-alert>

  <v-card class="mb-6">
    <CardTitle title="Installer des logiciels" :subtitle="`${selected.length} sélectionné(s) · installation silencieuse pour tous les utilisateurs`" icon="mdi-package-down" color="primary">
      <div class="d-flex align-center ga-2">
        <v-btn variant="text" @click="selectMissing">Tout ce qui manque</v-btn>
        <v-btn variant="tonal" prepend-icon="mdi-usb-flash-drive-outline" :disabled="!selected.length" :loading="store.loading.download_app_installers" @click="prepare">Préparer sur la clé</v-btn>
        <v-btn color="primary" variant="flat" prepend-icon="mdi-download" :disabled="!selected.length" :loading="store.loading.install_apps" @click="install">Installer</v-btn>
      </div>
    </CardTitle>
    <v-card-text class="text-body-2 text-medium-emphasis pt-0">
      Chaque installeur vient du site officiel de l'éditeur et sa signature numérique est vérifiée. Il est gardé 30 jours sur la clé (tools\installers) : chez le client suivant, l'installation se fait sans le retélécharger.
    </v-card-text>
  </v-card>

  <v-row>
    <v-col v-for="a in apps" :key="a.id" cols="12" md="6" xl="4">
      <v-card class="h-100" :class="selected.includes(a.id) ? 'border-md border-primary border-opacity-100' : ''" @click="toggle(a.id)">
        <v-card-item>
          <template #prepend>
            <v-avatar :color="a.color" variant="tonal" rounded="lg" size="48"><v-icon :icon="a.icon" size="28" /></v-avatar>
          </template>
          <v-card-title class="text-subtitle-1 font-weight-bold">{{ a.name }}</v-card-title>
          <v-card-subtitle>{{ a.publisher }}</v-card-subtitle>
          <template #append>
            <v-checkbox-btn :model-value="selected.includes(a.id)" color="primary" @click.stop="toggle(a.id)" />
          </template>
        </v-card-item>
        <v-card-text class="d-flex flex-wrap ga-2">
          <v-chip v-if="st(a.id)?.installed" size="small" color="success" variant="tonal" prepend-icon="mdi-check-circle">Installé {{ st(a.id).version }}</v-chip>
          <v-chip v-else-if="st(a.id)" size="small" variant="tonal" prepend-icon="mdi-minus-circle-outline">Non installé</v-chip>
          <v-chip v-if="st(a.id)?.cached" size="small" color="info" variant="tonal" prepend-icon="mdi-usb-flash-drive">Sur la clé · {{ fmt(st(a.id).cache_mb) }} Mo</v-chip>
          <v-chip v-if="res(a.id)?.status === 'échec'" size="small" color="error" variant="flat" prepend-icon="mdi-alert">Échec</v-chip>
          <v-chip v-else-if="res(a.id)?.status?.startsWith('mis à jour')" size="small" color="success" variant="flat" prepend-icon="mdi-update">{{ res(a.id).status }}</v-chip>
          <v-chip v-if="res(a.id)?.reboot" size="small" color="warning" variant="tonal" prepend-icon="mdi-restart">Redémarrage requis</v-chip>
        </v-card-text>
        <v-card-text v-if="res(a.id)?.error" class="pt-0 text-caption text-error">{{ res(a.id).error }}</v-card-text>
        <v-card-text v-else-if="a.note" class="pt-0 text-caption text-medium-emphasis">{{ a.note }}</v-card-text>
      </v-card>
    </v-col>
  </v-row>

  <v-row class="mt-2">
    <v-col cols="12">
      <v-checkbox v-model="force" label="Réinstaller même si le logiciel est déjà présent (mise à jour ou réparation)" density="compact" hide-details />
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, refresh, runAction, fmt } from '../store'
import CardTitle from '../components/CardTitle.vue'

const apps = [
  { id: 'chrome', name: 'Google Chrome', publisher: 'Google · version Entreprise (MSI)', icon: 'mdi-google-chrome', color: 'success' },
  { id: 'firefox', name: 'Mozilla Firefox', publisher: 'Mozilla · en français', icon: 'mdi-firefox', color: 'orange' },
  { id: 'opera', name: 'Opera', publisher: 'Opera Norway', icon: 'mdi-opera', color: 'error', note: 'Installeur en ligne : Opera télécharge le reste pendant l’installation.' },
  { id: 'teams', name: 'Microsoft Teams', publisher: 'Microsoft · nouveau Teams, tous les utilisateurs', icon: 'mdi-microsoft-teams', color: 'deep-purple', note: 'Le programme d’installation télécharge Teams pendant l’installation.' },
  { id: 'citrix', name: 'Citrix Workspace', publisher: 'Citrix / Cloud Software Group', icon: 'mdi-remote-desktop', color: 'info', note: 'L’installation vaut acceptation de la licence Citrix pour le client.' },
]

onMounted(() => refresh('get_apps_status'))

const status = computed(() => store.results.get_apps_status?.apps || [])
const st = (id) => status.value.find((a) => a.id === id)
const last = ref({})
const res = (id) => last.value[id]

const selected = ref([])
const toggle = (id) => {
  selected.value = selected.value.includes(id) ? selected.value.filter((x) => x !== id) : [...selected.value, id]
}
const selectMissing = () => {
  selected.value = apps.filter((a) => !st(a.id)?.installed).map((a) => a.id)
}
const force = ref(false)
const names = () => apps.filter((a) => selected.value.includes(a.id)).map((a) => a.name).join(', ')

function keep(r) {
  if (!r?.data?.results) return
  const m = { ...last.value }
  r.data.results.forEach((x) => (m[x.id] = x))
  last.value = m
}

async function install() {
  const r = await runAction('install_apps', { apps: selected.value, force: force.value }, {
    title: 'Installer ces logiciels ?',
    text: `${names()}.\n\nTéléchargement depuis le site officiel (ou installeur de la clé), vérification de la signature, puis installation silencieuse pour tous les utilisateurs. Compter 1 à 5 minutes par logiciel.`,
    refreshAfter: ['get_apps_status'],
  })
  keep(r)
}

async function prepare() {
  const r = await runAction('download_app_installers', { apps: selected.value }, {
    title: 'Préparer les installeurs sur la clé ?',
    text: `${names()}.\n\nLes installeurs officiels sont téléchargés et vérifiés sur la clé, sans rien installer sur ce PC.`,
    refreshAfter: ['get_apps_status'],
  })
  keep(r)
}
</script>

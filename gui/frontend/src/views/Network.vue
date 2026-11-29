<template>
  <v-row>
    <v-col v-for="k in kpis" :key="k.label" cols="12" sm="6" lg="3">
      <v-card class="pa-4 h-100">
        <div class="d-flex align-center ga-3">
          <v-avatar :color="k.color" variant="tonal" rounded="lg" size="44"><v-icon :icon="k.icon" /></v-avatar>
          <div>
            <div class="text-caption text-medium-emphasis">{{ k.label }}</div>
            <div class="text-h6 font-weight-bold">{{ k.value }}</div>
          </div>
        </div>
      </v-card>
    </v-col>

    <v-col cols="12" lg="8">
      <v-card class="mb-6">
        <CardTitle title="Cartes réseau actives" icon="mdi-ethernet" color="secondary">
          <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_network_info" @click="refresh('get_network_info')" />
        </CardTitle>
        <v-data-table :headers="adHeaders" :items="net?.adapters || []" hide-default-footer />
      </v-card>
      <v-card>
        <CardTitle title="Configuration IP" icon="mdi-ip-network-outline" />
        <v-data-table :headers="ipHeaders" :items="net?.ip_config || []" hide-default-footer>
          <template #item.ipv4="{ item }">{{ item.ipv4.join(', ') }}</template>
          <template #item.gateway="{ item }">{{ item.gateway.join(', ') }}</template>
          <template #item.dns="{ item }">{{ item.dns.join(', ') }}</template>
        </v-data-table>
      </v-card>
    </v-col>

    <v-col cols="12" lg="4">
      <v-card class="mb-6">
        <CardTitle title="Tests de connectivité" icon="mdi-access-point-network" color="info" />
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="p in net?.ping || []" :key="p.target" :title="`Ping ${p.target}`" :subtitle="p.target === '1.1.1.1' ? 'Internet' : 'Passerelle'">
            <template #append>
              <v-chip size="small" :color="p.ok ? 'success' : 'error'" variant="tonal">{{ p.ok ? p.avg_ms + ' ms' : 'Échec' }}</v-chip>
            </template>
          </v-list-item>
          <v-list-item v-if="net" title="Résolution DNS" subtitle="www.microsoft.com">
            <template #append>
              <v-chip size="small" :color="net.dns_resolve.ok ? 'success' : 'error'" variant="tonal">{{ net.dns_resolve.ok ? net.dns_resolve.ms + ' ms' : 'Échec' }}</v-chip>
            </template>
          </v-list-item>
          <v-list-item v-if="net" title="Proxy" :subtitle="net.proxy_server || 'Aucun serveur'">
            <template #append>
              <v-chip size="small" variant="tonal">{{ net.proxy_enabled ? 'Activé' : 'Désactivé' }}</v-chip>
            </template>
          </v-list-item>
        </v-list>
      </v-card>
      <v-card>
        <CardTitle title="Réparer le réseau" icon="mdi-lan-pending" color="warning" />
        <v-card-text class="d-flex flex-column ga-3">
          <v-btn variant="tonal" prepend-icon="mdi-dns-outline" :loading="store.loading.flush_dns" @click="flush">Vider le cache DNS</v-btn>
          <v-btn variant="tonal" color="warning" prepend-icon="mdi-lan-disconnect" :loading="store.loading.reset_network" @click="reset">Réinitialiser la pile réseau</v-btn>
          <div class="text-caption text-medium-emphasis">La réinitialisation demande un redémarrage et peut effacer une adresse IP fixe.</div>
        </v-card-text>
      </v-card>
    </v-col>
  </v-row>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { store, refresh, ensure, runAction } from '../store'
import CardTitle from '../components/CardTitle.vue'

onMounted(() => ensure('get_network_info'))
const net = computed(() => store.results.get_network_info)
const internet = computed(() => net.value?.ping?.find((p) => p.target === '1.1.1.1'))

const kpis = computed(() => [
  { label: 'Cartes actives', value: net.value ? net.value.adapters.length : '—', icon: 'mdi-ethernet', color: 'secondary' },
  { label: 'Adresse IPv4', value: net.value?.ip_config?.[0]?.ipv4?.[0] || '—', icon: 'mdi-ip-network', color: 'primary' },
  { label: 'Internet', value: internet.value ? (internet.value.ok ? `${internet.value.avg_ms} ms` : 'Injoignable') : '—', icon: 'mdi-web', color: internet.value && !internet.value.ok ? 'error' : 'success' },
  { label: 'DNS', value: net.value ? (net.value.dns_resolve.ok ? `${net.value.dns_resolve.ms} ms` : 'Échec') : '—', icon: 'mdi-dns', color: net.value && !net.value.dns_resolve.ok ? 'error' : 'info' },
])

const adHeaders = [
  { title: 'Nom', key: 'name' },
  { title: 'Description', key: 'description' },
  { title: 'Débit', key: 'speed' },
  { title: 'MAC', key: 'mac' },
]
const ipHeaders = [
  { title: 'Interface', key: 'interface' },
  { title: 'IPv4', key: 'ipv4' },
  { title: 'Passerelle', key: 'gateway' },
  { title: 'DNS', key: 'dns' },
]

const flush = () => runAction('flush_dns', {}, { title: 'Vider le cache DNS ?', text: 'Sans risque, sans redémarrage.', refreshAfter: ['get_network_info'] })
const reset = () => runAction('reset_network', {}, { title: 'Réinitialiser la pile réseau ?', text: 'Winsock et TCP/IP seront réinitialisés. Un redémarrage sera nécessaire et une configuration IP fixe peut être perdue.' })
</script>

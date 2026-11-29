<template>
  <v-tabs v-model="tab" color="primary" class="mb-6">
    <v-tab value="wifi" prepend-icon="mdi-wifi">Wi-Fi</v-tab>
    <v-tab value="speed" prepend-icon="mdi-speedometer">Débit et ping</v-tab>
    <v-tab value="diag" prepend-icon="mdi-stethoscope">Diagnostic</v-tab>
    <v-tab value="conn" prepend-icon="mdi-lan-connect">Connexions et pare-feu</v-tab>
    <v-tab value="cards" prepend-icon="mdi-ethernet">Cartes et réparation</v-tab>
  </v-tabs>

  <v-window v-model="tab">
    <!-- ============================ WI-FI ============================ -->
    <v-window-item value="wifi">
      <v-row v-if="wifi?.available && conn">
        <v-col cols="12" lg="4">
          <v-card class="h-100">
            <CardTitle :title="conn.ssid || 'Non connecté'" :subtitle="conn.adapter" icon="mdi-wifi" :color="sigColor">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_wifi" @click="refresh('get_wifi', { scan: true })" />
            </CardTitle>
            <apexchart type="radialBar" :height="230" :options="sigOptions" :series="[conn.signal_pct || 0]" />
            <div class="text-center mt-n4 mb-4">
              <v-chip :color="sigColor" variant="tonal">{{ conn.rssi_dbm != null ? conn.rssi_dbm + ' dBm · ' : '' }}{{ sigLabel }}</v-chip>
            </div>
            <v-list density="compact" class="bg-transparent">
              <v-list-item title="Bande et canal" :subtitle="conn.band ? `${conn.band} · canal ${conn.channel}` : '—'" prepend-icon="mdi-sine-wave" />
              <v-list-item title="Norme" :subtitle="conn.standard" prepend-icon="mdi-router-wireless" />
              <v-list-item title="Débit de liaison" :subtitle="`${fmt(conn.rx_mbps)} Mbit/s en réception · ${fmt(conn.tx_mbps)} Mbit/s en émission`" prepend-icon="mdi-swap-vertical" />
              <v-list-item title="Sécurité" :subtitle="`${conn.security} · ${conn.cipher}`" prepend-icon="mdi-lock-outline" />
              <v-list-item title="Point d'accès" :subtitle="conn.bssid" prepend-icon="mdi-access-point" />
            </v-list>
          </v-card>
        </v-col>
        <v-col cols="12" lg="8">
          <v-card class="mb-6">
            <CardTitle title="Conseils Wi-Fi" icon="mdi-lightbulb-on-outline" color="warning" />
            <v-card-text>
              <v-alert v-for="a in wifi.advice || []" :key="a" type="warning" variant="tonal" density="compact" class="mb-2">{{ a }}</v-alert>
              <v-alert v-if="!wifi.advice?.length" type="success" variant="tonal" density="compact">Connexion Wi-Fi correcte : bon signal, canal dégagé.</v-alert>
            </v-card-text>
          </v-card>
          <v-card>
            <CardTitle title="Réseaux voisins par canal" :subtitle="`${wifi.networks.length} points d'accès visibles`" icon="mdi-chart-scatter-plot" color="secondary">
              <v-btn-toggle v-model="band" mandatory density="compact" variant="outlined" color="primary" divided>
                <v-btn value="2,4 GHz">2,4 GHz</v-btn>
                <v-btn value="5 GHz">5 GHz</v-btn>
              </v-btn-toggle>
            </CardTitle>
            <apexchart type="scatter" :height="280" :options="chanOptions" :series="chanSeries" class="px-2" />
          </v-card>
        </v-col>
        <v-col cols="12">
          <v-card>
            <CardTitle title="Points d'accès visibles" icon="mdi-format-list-bulleted" />
            <v-data-table :headers="netHeaders" :items="wifi.networks" :items-per-page="10" density="compact">
              <template #item.ssid="{ item }">
                <span class="font-weight-medium">{{ item.ssid || '(réseau masqué)' }}</span>
                <v-chip v-if="item.connected" size="x-small" color="success" class="ml-2">connecté</v-chip>
              </template>
              <template #item.rssi_dbm="{ item }">
                <div class="d-flex align-center ga-2">
                  <v-progress-linear :model-value="Math.max(0, Math.min(100, (item.rssi_dbm + 100) * 2))" :color="rssiColor(item.rssi_dbm)" height="6" rounded class="bar" />
                  <span class="text-no-wrap">{{ item.rssi_dbm }} dBm</span>
                </div>
              </template>
            </v-data-table>
          </v-card>
        </v-col>
      </v-row>
      <v-card v-else>
        <EmptyState icon="mdi-wifi-off" :title="wifi ? 'Pas de Wi-Fi' : 'Wi-Fi non analysé'" :text="wifi?.reason || 'Analyser les réseaux Wi-Fi à proximité.'">
          <v-btn color="primary" variant="tonal" :loading="store.loading.get_wifi" @click="refresh('get_wifi', { scan: true })">Analyser le Wi-Fi</v-btn>
        </EmptyState>
      </v-card>
    </v-window-item>

    <!-- ============================ DÉBIT ============================ -->
    <v-window-item value="speed">
      <v-row>
        <v-col cols="12" lg="8">
          <v-card class="h-100">
            <CardTitle title="Test de débit Internet" :subtitle="speed ? `${speed.server}${speed.isp ? ' · ' + speed.isp : ''} · ${fmt(speed.data_used_mb)} Mo utilisés` : 'Serveurs de mesure Cloudflare'" icon="mdi-speedometer" color="primary">
              <div class="d-flex align-center ga-3">
                <v-btn-toggle v-model="profile" mandatory density="compact" variant="outlined" color="primary" divided>
                  <v-btn value="leger">Léger</v-btn>
                  <v-btn value="complet">Complet</v-btn>
                </v-btn-toggle>
                <v-btn color="primary" variant="flat" prepend-icon="mdi-play" :loading="store.loading.speed_test" @click="runSpeed">Lancer</v-btn>
              </div>
            </CardTitle>
            <v-progress-linear v-if="store.loading.speed_test" indeterminate color="primary" />
            <v-card-text>
              <v-row>
                <v-col v-for="m in speedTiles" :key="m.label" cols="6" md="3">
                  <v-sheet rounded="lg" color="surface-variant" class="pa-4 text-center">
                    <v-icon :icon="m.icon" :color="m.color" size="28" />
                    <div class="text-caption text-medium-emphasis mt-1">{{ m.label }}</div>
                    <div class="text-h4 font-weight-bold">{{ speed ? fmt(m.value) : '—' }}</div>
                    <div class="text-caption text-medium-emphasis">{{ m.unit }}</div>
                  </v-sheet>
                </v-col>
              </v-row>
              <div v-if="speed" class="d-flex align-center ga-3 mt-4">
                <v-chip :color="rateColor" size="large" variant="tonal" prepend-icon="mdi-check-decagram">Connexion {{ speed.rating.toLowerCase() }}</v-chip>
                <span class="text-body-2 text-medium-emphasis">IP publique {{ speed.client_ip || '—' }} · {{ fmt(speed.duration_s) }} s</span>
              </div>
              <v-alert v-for="a in speed?.advice || []" :key="a" type="warning" variant="tonal" density="compact" class="mt-3">{{ a }}</v-alert>
              <div class="text-caption text-medium-emphasis mt-4">
                Profil léger : 70 Mo de données au maximum, adapté aux forfaits limités. Complet : 400 Mo au maximum, plus précis sur la fibre. Pour savoir si le Wi-Fi est en cause, refaire le test en câble Ethernet.
              </div>
            </v-card-text>
          </v-card>
        </v-col>
        <v-col cols="12" lg="4">
          <v-card class="h-100">
            <CardTitle title="Test de ping" :subtitle="ping ? `${ping.target} · ${ping.received}/${ping.sent} réponses` : 'Stabilité de la connexion'" icon="mdi-pulse" color="secondary" />
            <v-card-text>
              <div class="d-flex ga-2 mb-3">
                <v-text-field v-model="pingTarget" label="Adresse (vide : la box)" hide-details density="compact" />
                <v-btn color="secondary" variant="flat" :loading="store.loading.ping_test" @click="refresh('ping_test', pingTarget ? { target: pingTarget, count: 30 } : { count: 30 })">Tester</v-btn>
              </div>
              <template v-if="ping">
                <v-alert v-if="ping.received === 0" type="info" variant="tonal" density="compact" class="mb-3">Aucune réponse : le ping (ICMP) est peut-être bloqué par la cible ou par le réseau (entreprise, cloud). Tester la box ou une autre adresse.</v-alert>
                <apexchart v-else type="line" :height="160" :options="pingOptions" :series="[{ name: 'Latence', data: ping.samples }]" />
                <div class="d-flex flex-wrap ga-2">
                  <v-chip :color="ping.loss_pct >= 5 ? 'error' : ping.loss_pct > 0 ? 'warning' : 'success'" variant="tonal">{{ ping.loss_pct }} % de pertes</v-chip>
                  <v-chip variant="tonal">moy. {{ fmt(ping.avg_ms) }} ms</v-chip>
                  <v-chip variant="tonal">min {{ ping.min_ms ?? '—' }} / max {{ ping.max_ms ?? '—' }} ms</v-chip>
                  <v-chip variant="tonal">gigue {{ fmt(ping.jitter_ms) }} ms</v-chip>
                </div>
              </template>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>

    <!-- ============================ DIAGNOSTIC ============================ -->
    <v-window-item value="diag">
      <v-row>
        <v-col cols="12">
          <div class="d-flex align-center ga-3">
            <v-btn color="primary" variant="flat" prepend-icon="mdi-stethoscope" :loading="store.loading.get_network_diagnostics" @click="refresh('get_network_diagnostics')">Lancer le diagnostic réseau</v-btn>
            <span class="text-body-2 text-medium-emphasis">DNS, ports, box, chemin vers Internet · 1 à 3 minutes</span>
          </div>
        </v-col>
        <template v-if="diag">
          <v-col cols="12" lg="6">
            <v-card class="h-100">
              <CardTitle title="Vitesse des serveurs DNS" subtitle="Temps moyen de résolution, 3 sites" icon="mdi-dns" color="info" />
              <apexchart type="bar" :height="220" :options="dnsOptions" :series="[{ name: 'Temps', data: diag.dns.map((d) => d.avg_ms ?? 0) }]" />
              <v-card-text>
                <v-chip v-for="d in diag.dns.filter((x) => x.failed)" :key="d.server" color="error" variant="tonal" class="mr-2">{{ d.server }} : {{ d.failed }} échec(s)</v-chip>
              </v-card-text>
            </v-card>
          </v-col>
          <v-col cols="12" lg="6">
            <v-card class="h-100">
              <CardTitle title="Accès aux services" icon="mdi-door-open" color="secondary" />
              <v-list density="compact" class="bg-transparent">
                <v-list-item v-for="p in diag.ports" :key="p.port + p.host" :title="p.service" :subtitle="`${p.host}:${p.port}`">
                  <template #append><v-chip :color="p.ok ? 'success' : 'error'" variant="tonal">{{ p.ok ? 'Accessible' : 'Bloqué' }}</v-chip></template>
                </v-list-item>
                <v-list-item v-if="diag.gateway" title="Box (passerelle)" :subtitle="`${diag.gateway.gateway} · ${diag.gateway.received}/${diag.gateway.sent} réponses · moy. ${diag.gateway.avg_ms ?? '—'} ms`">
                  <template #append><v-chip :color="diag.gateway.loss_pct ? 'warning' : 'success'" variant="tonal">{{ diag.gateway.loss_pct }} % de pertes</v-chip></template>
                </v-list-item>
              </v-list>
            </v-card>
          </v-col>
          <v-col cols="12">
            <v-card>
              <CardTitle title="Chemin jusqu'à Internet (traceroute vers 1.1.1.1)" icon="mdi-map-marker-path" />
              <apexchart v-if="traceOk" type="bar" :height="240" :options="traceOptions" :series="[{ name: 'Latence', data: diag.traceroute.map((h) => h.ms ?? 0) }]" class="px-2" />
              <EmptyState v-else icon="mdi-map-marker-off" title="Traceroute sans réponse" text="Les routeurs ne répondent pas au ping (ICMP bloqué par le réseau) : cela n'empêche pas Internet de fonctionner." />
            </v-card>
          </v-col>
        </template>
      </v-row>
    </v-window-item>

    <!-- ============================ CONNEXIONS ============================ -->
    <v-window-item value="conn">
      <v-row>
        <v-col cols="12" lg="8">
          <v-card>
            <CardTitle title="Programmes connectés à Internet" :subtitle="conns ? `${conns.established} connexions établies` : ''" icon="mdi-lan-connect" color="primary">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_network_connections" @click="refresh('get_network_connections')" />
            </CardTitle>
            <v-data-table :headers="connHeaders" :items="conns?.by_process || []" :items-per-page="10" density="compact">
              <template #item.process="{ item }">
                <div class="py-1">
                  <div class="font-weight-medium">{{ item.process }}</div>
                  <div class="text-caption text-medium-emphasis text-truncate path">{{ item.path || '—' }}</div>
                </div>
              </template>
              <template #item.remotes="{ item }"><span class="text-caption mono">{{ item.remotes.join(', ') }}</span></template>
            </v-data-table>
          </v-card>
        </v-col>
        <v-col cols="12" lg="4">
          <v-card class="mb-6">
            <CardTitle title="Pare-feu Windows" icon="mdi-wall-fire" :color="fwOff ? 'error' : 'success'">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_firewall_status" @click="refresh('get_firewall_status')" />
            </CardTitle>
            <v-list density="compact" class="bg-transparent">
              <v-list-item v-for="p in fw?.profiles || []" :key="p.profile" :title="`Profil ${p.profile}`" :subtitle="`Entrant : ${p.inbound} · Sortant : ${p.outbound}`">
                <template #append><v-chip :color="p.enabled ? 'success' : 'error'" variant="tonal">{{ p.enabled ? 'Activé' : 'Désactivé' }}</v-chip></template>
              </v-list-item>
              <v-list-item v-for="n in fw?.active_networks || []" :key="n.interface" :title="n.network" :subtitle="`${n.interface} · réseau ${n.category}`" prepend-icon="mdi-lan" />
            </v-list>
            <v-card-text v-if="fw" class="text-caption text-medium-emphasis">{{ fw.inbound_allow_rules }} règles entrantes autorisées{{ fw.third_party?.length ? ' · pare-feu tiers : ' + fw.third_party.join(', ') : '' }}</v-card-text>
          </v-card>
          <v-card>
            <CardTitle title="Ports en écoute" icon="mdi-ear-hearing" color="info" />
            <v-list density="compact" class="bg-transparent list-scroll">
              <v-list-item v-for="l in conns?.listening || []" :key="l.port + l.address" :title="`Port ${l.port}`" :subtitle="l.process" />
            </v-list>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>

    <!-- ============================ CARTES ============================ -->
    <v-window-item value="cards">
      <v-row>
        <v-col cols="12" lg="8">
          <v-card class="mb-6">
            <CardTitle title="Cartes réseau actives" icon="mdi-ethernet" color="secondary">
              <v-btn icon="mdi-refresh" variant="tonal" :loading="store.loading.get_network_info" @click="refresh('get_network_info')" />
            </CardTitle>
            <v-data-table :headers="adHeaders" :items="net?.adapters || []" hide-default-footer density="compact">
              <template #item.actions="{ item }">
                <v-btn size="small" variant="tonal" prepend-icon="mdi-restart" @click="restartAdapter(item.name)">Redémarrer</v-btn>
              </template>
            </v-data-table>
          </v-card>
          <v-card>
            <CardTitle title="Configuration IP" icon="mdi-ip-network-outline" />
            <v-data-table :headers="ipHeaders" :items="net?.ip_config || []" hide-default-footer density="compact">
              <template #item.ipv4="{ item }">{{ item.ipv4.join(', ') }}</template>
              <template #item.gateway="{ item }">{{ item.gateway.join(', ') }}</template>
              <template #item.dns="{ item }">{{ item.dns.join(', ') }}</template>
            </v-data-table>
          </v-card>
        </v-col>
        <v-col cols="12" lg="4">
          <v-card>
            <CardTitle title="Réparer la connexion" subtitle="Du plus léger au plus lourd" icon="mdi-lan-pending" color="warning" />
            <v-card-text class="d-flex flex-column ga-3">
              <v-btn variant="tonal" prepend-icon="mdi-dns-outline" :loading="store.loading.flush_dns" @click="flush">Vider le cache DNS</v-btn>
              <div class="d-flex ga-2">
                <v-select v-model="dnsMode" :items="dnsModes" item-title="t" item-value="v" label="Serveurs DNS" hide-details density="compact" />
                <v-btn variant="tonal" :loading="store.loading.set_dns" @click="setDns">Appliquer</v-btn>
              </div>
              <v-btn variant="tonal" prepend-icon="mdi-ip-network" :loading="store.loading.renew_ip" @click="renew">Renouveler l'adresse IP</v-btn>
              <v-btn variant="tonal" color="warning" prepend-icon="mdi-lan-disconnect" :loading="store.loading.reset_network" @click="reset">Réinitialiser la pile réseau</v-btn>
              <div class="text-caption text-medium-emphasis">La réinitialisation demande un redémarrage et peut effacer une adresse IP fixe.</div>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </v-window-item>
  </v-window>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { store, refresh, ensure, runAction, fmt, chartBase } from '../store'
import CardTitle from '../components/CardTitle.vue'
import EmptyState from '../components/EmptyState.vue'

const tab = ref('wifi')
const band = ref('2,4 GHz')
const profile = ref('leger')
const pingTarget = ref('')
const dnsMode = ref('cloudflare')
const dnsModes = [
  { t: 'Cloudflare (1.1.1.1)', v: 'cloudflare' },
  { t: 'Google (8.8.8.8)', v: 'google' },
  { t: 'Automatique (box)', v: 'auto' },
]

onMounted(() => ensure('get_wifi', 'get_network_info', 'get_firewall_status'))

const wifi = computed(() => store.results.get_wifi)
const conn = computed(() => (wifi.value?.connections || []).find((c) => c.state === 'connectée') || wifi.value?.connections?.[0])
const net = computed(() => store.results.get_network_info)
const speed = computed(() => store.results.speed_test)
const ping = computed(() => store.results.ping_test)
const diag = computed(() => store.results.get_network_diagnostics)
const conns = computed(() => store.results.get_network_connections)
const fw = computed(() => store.results.get_firewall_status)
const traceOk = computed(() => (diag.value?.traceroute || []).some((h) => h.ip && h.ip !== '0.0.0.0'))
const fwOff = computed(() => (fw.value?.profiles || []).some((p) => !p.enabled))

const sigColor = computed(() => {
  const s = conn.value?.signal_pct || 0
  return s >= 70 ? 'success' : s >= 40 ? 'warning' : 'error'
})
const sigLabel = computed(() => {
  const r = conn.value?.rssi_dbm
  const s = conn.value?.signal_pct || 0
  const v = r ?? (s >= 70 ? -55 : s >= 40 ? -68 : -80)
  return v >= -55 ? 'excellent' : v >= -67 ? 'bon' : v >= -75 ? 'faible' : 'très faible'
})
const rssiColor = (r) => (r >= -60 ? 'success' : r >= -72 ? 'warning' : 'error')

const sigOptions = computed(() =>
  chartBase({
    chart: { type: 'radialBar', sparkline: { enabled: true } },
    colors: [{ success: '#4caf7a', warning: '#ffb547', error: '#ef5350' }[sigColor.value]],
    plotOptions: { radialBar: { startAngle: -125, endAngle: 125, hollow: { size: '62%' }, track: { background: 'rgba(255,255,255,0.07)' }, dataLabels: { name: { show: true, offsetY: 26, color: '#9aa3b5', fontSize: '13px' }, value: { offsetY: -10, fontSize: '30px', fontWeight: 700, color: '#e8ebf2', formatter: (v) => Math.round(v) + ' %' } } } },
    labels: ['Signal'],
    stroke: { lineCap: 'round' },
  }),
)

const chanSeries = computed(() => {
  const nets = (wifi.value?.networks || []).filter((n) => n.band === band.value)
  return [
    { name: 'Réseaux voisins', data: nets.filter((n) => !n.connected).map((n) => ({ x: n.channel, y: n.rssi_dbm, ssid: n.ssid })) },
    { name: 'Votre réseau', data: nets.filter((n) => n.connected).map((n) => ({ x: n.channel, y: n.rssi_dbm, ssid: n.ssid })) },
  ]
})
const chanOptions = computed(() =>
  chartBase({
    chart: { type: 'scatter', zoom: { enabled: false } },
    colors: ['#9aa3b5', '#4f8cff'],
    markers: { size: 9 },
    xaxis: { type: 'numeric', title: { text: 'Canal' }, tickAmount: band.value === '2,4 GHz' ? 13 : 10, min: band.value === '2,4 GHz' ? 0 : 30, max: band.value === '2,4 GHz' ? 14 : 170, labels: { formatter: (v) => Math.round(v) } },
    yaxis: { min: -100, max: -20, title: { text: 'Signal (dBm)' } },
    tooltip: { theme: 'dark', custom: ({ seriesIndex, dataPointIndex, w }) => { const p = w.config.series[seriesIndex].data[dataPointIndex]; return `<div class="pa-2">${p.ssid || '(masqué)'} · canal ${p.x} · ${p.y} dBm</div>` } },
    legend: { position: 'top', labels: { colors: '#c7cdd9' } },
  }),
)
const netHeaders = [
  { title: 'Réseau', key: 'ssid' },
  { title: 'Signal', key: 'rssi_dbm', width: 200 },
  { title: 'Canal', key: 'channel', width: 80 },
  { title: 'Bande', key: 'band', width: 100 },
  { title: 'Norme', key: 'standard' },
  { title: 'Point d’accès', key: 'bssid' },
]

const speedTiles = computed(() => {
  const s = speed.value || {}
  return [
    { label: 'Réception', value: s.download_mbps, unit: 'Mbit/s', icon: 'mdi-download', color: 'primary' },
    { label: 'Envoi', value: s.upload_mbps, unit: 'Mbit/s', icon: 'mdi-upload', color: 'secondary' },
    { label: 'Ping', value: s.ping_ms, unit: 'ms', icon: 'mdi-timer-outline', color: 'warning' },
    { label: 'Gigue', value: s.jitter_ms, unit: 'ms', icon: 'mdi-pulse', color: 'info' },
  ]
})
const rateColor = computed(() => ({ Excellente: 'success', Bonne: 'success', Correcte: 'info', Lente: 'warning' })[speed.value?.rating] || 'error')

function runSpeed() {
  runAction('speed_test', { profile: profile.value }, {
    title: 'Lancer le test de débit ?',
    text: profile.value === 'leger' ? 'Profil léger : 70 Mo de données au maximum, 15 secondes environ.' : 'Profil complet : 400 Mo de données au maximum, 25 secondes environ. À éviter sur un forfait limité.',
  }).then((r) => {
    if (r && r.status === 'ok') store.results.speed_test = r.data
  })
}

const pingOptions = computed(() =>
  chartBase({
    chart: { type: 'line', sparkline: { enabled: false }, zoom: { enabled: false } },
    colors: ['#22c3a6'],
    stroke: { width: 2, curve: 'straight' },
    xaxis: { labels: { show: false }, axisTicks: { show: false } },
    yaxis: { labels: { formatter: (v) => Math.round(v) + ' ms' } },
    tooltip: { theme: 'dark', y: { formatter: (v) => (v == null ? 'perdu' : v + ' ms') } },
  }),
)
const dnsOptions = computed(() =>
  chartBase({
    colors: ['#4fc3f7'],
    plotOptions: { bar: { horizontal: true, borderRadius: 4, barHeight: '55%', distributed: false } },
    xaxis: { categories: (diag.value?.dns || []).map((d) => d.server), labels: { formatter: (v) => v + ' ms' } },
    tooltip: { theme: 'dark', y: { formatter: (v) => v + ' ms' } },
  }),
)
const traceOptions = computed(() =>
  chartBase({
    colors: ['#ab7cff'],
    plotOptions: { bar: { borderRadius: 4, columnWidth: '55%' } },
    xaxis: { categories: (diag.value?.traceroute || []).map((h) => `${h.hop}. ${h.ip}`), labels: { rotate: -35, style: { fontSize: '10px' } } },
    yaxis: { labels: { formatter: (v) => Math.round(v) + ' ms' } },
    tooltip: { theme: 'dark', y: { formatter: (v) => (v ? v + ' ms' : 'pas de réponse') } },
  }),
)

const connHeaders = [
  { title: 'Programme', key: 'process' },
  { title: 'Connexions', key: 'count', width: 110 },
  { title: 'Adresses distantes', key: 'remotes' },
]
const adHeaders = [
  { title: 'Nom', key: 'name' },
  { title: 'Description', key: 'description' },
  { title: 'Débit', key: 'speed' },
  { title: 'MAC', key: 'mac' },
  { title: '', key: 'actions', sortable: false, width: 140 },
]
const ipHeaders = [
  { title: 'Interface', key: 'interface' },
  { title: 'IPv4', key: 'ipv4' },
  { title: 'Passerelle', key: 'gateway' },
  { title: 'DNS', key: 'dns' },
]

const flush = () => runAction('flush_dns', {}, { title: 'Vider le cache DNS ?', text: 'Sans risque, sans redémarrage.', refreshAfter: ['get_network_info'] })
const setDns = () => runAction('set_dns', { mode: dnsMode.value }, { title: 'Changer les serveurs DNS ?', text: 'Les DNS de la carte connectée à Internet seront modifiés. Réversible avec « Automatique (box) ».', refreshAfter: ['get_network_info'] })
const renew = () => runAction('renew_ip', {}, { title: "Renouveler l'adresse IP ?", text: 'La connexion sera coupée quelques secondes.', refreshAfter: ['get_network_info'] })
const reset = () => runAction('reset_network', {}, { title: 'Réinitialiser la pile réseau ?', text: 'Winsock et TCP/IP seront réinitialisés. Un redémarrage sera nécessaire et une configuration IP fixe peut être perdue.' })
const restartAdapter = (name) => runAction('restart_adapter', { name }, { title: `Redémarrer la carte « ${name} » ?`, text: 'La connexion sera coupée une dizaine de secondes.', refreshAfter: ['get_network_info', 'get_wifi'] })
</script>

<style scoped>
.bar {
  max-width: 90px;
}
.mono {
  font-family: Consolas, 'Cascadia Mono', monospace;
}
.path {
  max-width: 420px;
}
.list-scroll {
  max-height: 320px;
  overflow-y: auto;
}
</style>

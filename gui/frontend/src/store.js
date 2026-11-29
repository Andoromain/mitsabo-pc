import { reactive } from 'vue'
import { api, on } from './api'

// État global de l'interface.
export const store = reactive({
  info: {},
  results: {}, // nom d'outil -> données JSON
  loading: {}, // nom d'outil -> bool
  summary: { alerts: [], score: null, metrics: {} },
  diag: { running: false, total: 0, steps: [] },
  diagTools: [], // [{name, label}] outils du diagnostic complet
  live: [], // dernières mesures temps réel
  confirm: null, // boîte de confirmation ouverte
  snack: { show: false, text: '', color: 'success' },
  view: 'dashboard',
})

export function notify(text, color = 'success') {
  store.snack = { show: true, text, color }
}

export async function refreshDiagTools() {
  store.diagTools = await api.DiagTools()
  store.diag.total = store.diagTools.length
}

export async function refreshInfo() {
  store.info = await api.Info()
}

export async function refreshSummary() {
  store.summary = await api.Summary()
}

// Lance un outil de lecture et met le résultat en cache.
export async function refresh(name, input = {}) {
  store.loading[name] = true
  try {
    const r = await api.RunTool(name, input)
    if (r.status === 'ok') store.results[name] = r.data
    else notify(`${r.label} : ${r.error || 'échec'}`, 'error')
    await refreshSummary()
    return r
  } finally {
    store.loading[name] = false
  }
}

// Charge un outil seulement s'il n'a jamais été lancé.
export async function ensure(...names) {
  for (const n of names) {
    if (store.results[n] === undefined && !store.loading[n]) {
      const cached = await api.Cached(n)
      if (cached) store.results[n] = cached
      else refresh(n)
    }
  }
}

// Ouvre la boîte de confirmation et renvoie une promesse (true = accepté).
export function askConfirm({ title, text, details = null, color = 'warning', icon = 'mdi-alert', okText = 'Exécuter' }) {
  return new Promise((resolve) => {
    store.confirm = { title, text, details, color, icon, okText, resolve }
  })
}

// Lance une action après confirmation. Renvoie le résultat ou null si refusé.
export async function runAction(name, input, { title, text, refreshAfter = [] }) {
  const details = Object.keys(input || {}).length ? input : null
  const sim = store.info.dry_run ? '\n\nMode simulation : rien ne sera réellement modifié.' : ''
  const ok = await askConfirm({ title, text: text + sim, details })
  if (!ok) return null
  store.loading[name] = true
  try {
    const r = await api.RunTool(name, input || {})
    if (r.status === 'ok') notify(`${r.label} : terminé`, 'success')
    else if (r.status === 'simulé') notify(`${r.label} : simulé (aucune modification)`, 'info')
    else notify(`${r.label} : ${r.error || 'échec'}`, 'error')
    for (const n of refreshAfter) refresh(n)
    return r
  } finally {
    store.loading[name] = false
  }
}

export async function runDiagnostic() {
  try {
    await api.RunDiagnostic()
  } catch (e) {
    notify(String(e), 'error')
  }
}

let started = false
export function startStore() {
  if (started) return
  started = true
  refreshInfo()
  refreshSummary()
  refreshDiagTools()

  on('diag:start', (total) => {
    store.diag = { running: true, total, steps: [] }
  })
  on('diag:step', (s) => {
    store.diag.steps[s.index] = { ...s, status: 'running' }
  })
  on('diag:progress', (p) => {
    const r = p.result
    store.diag.steps[p.index] = { index: p.index, tool: r.tool, label: r.label, status: r.status, duration: r.duration, error: r.error }
    if (r.status === 'ok') store.results[r.tool] = r.data
  })
  on('diag:done', (summary) => {
    store.diag.running = false
    store.summary = summary
    notify('Diagnostic terminé', 'success')
  })
  on('info', (msg) => notify(msg, 'info'))

  const tick = async () => {
    try {
      const s = await api.Live()
      store.live.push(s)
      if (store.live.length > 90) store.live.shift()
    } catch (e) {
      /* ignoré */
    }
  }
  tick()
  setInterval(tick, 1000)
}

// ------------------------------------------------------------------ format

const nf = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
export const fmt = (v, unit = '') => (v === null || v === undefined || v === '' ? '—' : nf.format(v) + (unit ? ' ' + unit : ''))

export const levelColor = (l) => ['info', 'warning', 'error'][l] || 'info'
export const levelIcon = (l) => ['mdi-information-outline', 'mdi-alert-outline', 'mdi-alert-octagon-outline'][l] || 'mdi-information-outline'
export const levelLabel = (l) => ['Info', 'Attention', 'Critique'][l] || 'Info'

export function fmtDate(s) {
  if (!s) return '—'
  const d = new Date(s)
  if (isNaN(d)) return s
  return d.toLocaleString('fr-FR', { dateStyle: 'short', timeStyle: 'short' })
}

// Options communes des graphiques ApexCharts (thème sombre).
export function chartBase(extra = {}) {
  return {
    chart: { background: 'transparent', foreColor: '#9aa3b5', toolbar: { show: false }, fontFamily: 'inherit', ...(extra.chart || {}) },
    theme: { mode: 'dark' },
    grid: { borderColor: 'rgba(255,255,255,0.06)', strokeDashArray: 4 },
    tooltip: { theme: 'dark' },
    dataLabels: { enabled: false },
    legend: { labels: { colors: '#c7cdd9' } },
    ...Object.fromEntries(Object.entries(extra).filter(([k]) => k !== 'chart')),
  }
}

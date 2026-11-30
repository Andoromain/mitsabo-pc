import { reactive } from 'vue'
import { api, on } from './api'
import { store } from './store'

// Conversation de l'assistant, au niveau du module : elle survit aux
// changements de page, et les événements de l'agent mettent à jour ce même
// objet quel que soit l'écran affiché (avant, l'indicateur « travaille »
// restait bloqué si l'on revenait sur la page pendant que l'agent répondait).
export const chat = reactive({ messages: [], busy: false })

const listeners = []
export const onChatPush = (cb) => listeners.push(cb)
export function push(m) {
  chat.messages.push(m)
  listeners.forEach((cb) => cb(m))
}

let bound = false
export function bindChat() {
  if (bound) return
  bound = true
  on('agent:text', (t) => push({ role: 'assistant', text: t }))
  on('agent:info', (t) => push({ role: 'info', text: t }))
  on('agent:tool-start', (t) => push({ role: 'tool', tool: t.tool, label: t.label, action: t.action, status: 'running' }))
  on('agent:tool-end', (r) => {
    const m = [...chat.messages].reverse().find((x) => x.role === 'tool' && x.tool === r.tool && x.status === 'running')
    if (m) Object.assign(m, { status: r.status, duration: r.duration })
    if (r.status === 'ok' && r.tool.startsWith('get_')) store.results[r.tool] = r.data
  })
  on('agent:confirm', (c) => push({ role: 'confirm', ...c }))
  on('agent:error', (e) => push({ role: 'error', text: e }))
  on('agent:done', () => (chat.busy = false))
}

// Resynchronise l'indicateur avec l'état réel de l'agent (filet de sécurité
// si un événement « terminé » a été manqué).
export async function syncBusy() {
  try {
    if (api.AgentBusy) chat.busy = await api.AgentBusy()
  } catch {
    /* ancienne version du backend : on garde l'état local */
  }
}

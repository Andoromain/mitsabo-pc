// Accès au backend Go (Wails). Dans un navigateur sans Wails, un backend de
// démonstration est chargé (mock.js) pour développer l'interface.
let backend = null
let events = null

export async function init() {
  if (window.go && window.go.main && window.go.main.App) {
    backend = window.go.main.App
    events = { on: (name, cb) => window.runtime.EventsOn(name, cb) }
  } else {
    const m = await import('./mock.js')
    backend = m.backend
    events = m.events
  }
}

export const isDemo = () => !(window.go && window.go.main)

export const api = new Proxy({}, { get: (_, k) => (...args) => backend[k](...args) })

export const on = (name, cb) => events.on(name, cb)

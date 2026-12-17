// Backend de démonstration pour le navigateur (sans Wails).
// Les mesures viennent d'une exécution réelle de Mitsabo PC sur un runner
// Windows Server 2025 (GitHub Actions). Les réponses de l'assistant sont
// scriptées : elles ne viennent pas d'un modèle.
import data from './mock-data.json'

const listeners = {}
export const events = {
  on(name, cb) {
    ;(listeners[name] ||= []).push(cb)
    return () => {}
  },
}
const emit = (name, payload) => (listeners[name] || []).forEach((cb) => cb(payload))
const sleep = (ms) => new Promise((r) => setTimeout(r, ms))

const LABELS = {
  get_system_info: 'Informations système', get_top_processes: 'Processus gourmands', get_startup_items: 'Programmes au démarrage',
  get_disk_info: 'Disques', get_cleanup_estimate: 'Espace récupérable', get_event_errors: 'Erreurs du journal',
  get_failed_services: 'Services arrêtés', get_boot_performance: 'Performance du démarrage', get_network_info: 'Réseau',
  get_updates_security: 'Mises à jour et sécurité', get_power_plan: "Mode d'alimentation", get_installed_programs: 'Programmes installés',
  create_restore_point: 'Créer un point de restauration', kill_process: 'Arrêter un processus', disable_startup_item: 'Désactiver au démarrage',
  enable_startup_item: 'Réactiver au démarrage', clean_temp: 'Nettoyer les fichiers temporaires', restart_service: 'Redémarrer un service',
  set_power_plan: "Changer le mode d'alimentation", run_sfc: 'Vérifier les fichiers système (SFC)', run_dism: "Réparer l'image Windows (DISM)",
  flush_dns: 'Vider le cache DNS', reset_network: 'Réinitialiser la pile réseau', schedule_chkdsk: 'Programmer une vérification disque',
  get_smart_details: 'Santé SMART des disques', get_memory_info: 'Mémoire (barrettes)', get_temperatures: 'Températures', get_battery: 'Batterie',
  get_drivers: 'Pilotes', get_license_status: 'Licence Windows', get_bsod_analysis: 'Écrans bleus', get_security_audit: 'Audit de sécurité',
  get_pending_updates: 'Mises à jour en attente', get_folder_sizes: 'Plus gros dossiers', battery_report: 'Rapport batterie Windows',
  disk_benchmark: 'Test de vitesse du disque', schedule_memory_test: 'Programmer le test de la RAM', defender_update: 'Mettre à jour Defender',
  defender_scan: 'Analyse antivirus Defender', install_updates: 'Installer les mises à jour', activate_windows: 'Activer Windows (clé officielle)',
  get_wifi: 'Wi-Fi : signal et réseaux voisins', get_network_diagnostics: 'Diagnostic réseau', ping_test: 'Test de ping', get_network_connections: 'Connexions réseau actives', get_firewall_status: 'Pare-feu', speed_test: 'Test de débit Internet', renew_ip: "Renouveler l'adresse IP", set_dns: 'Changer les serveurs DNS', restart_adapter: 'Redémarrer une carte réseau',
  get_sysinternals_status: 'Sysinternals : état', sysinternals_install: 'Installer Sysinternals sur la clé', get_uv_status: 'uv (Windows-MCP) : état', uv_install: 'Installer uv sur la clé (Windows-MCP)', get_autoruns: 'Autoruns : tout ce qui démarre', get_unsigned_files: 'Sigcheck : fichiers non signés', find_file_locks: 'Handle : fichiers verrouillés',
  virustotal_check: 'VirusTotal : vérifier des fichiers', get_tcp_connections: 'TCPView : connexions par programme', get_unsigned_dlls: 'ListDLLs : DLL non signées', get_cpu_features: 'Coreinfo : virtualisation du processeur',
  find_alternate_streams: 'Streams : flux cachés', get_pending_file_moves: 'PendMoves : opérations au redémarrage', tcp_ping: 'PsPing : latence TCP', capture_process_dump: 'ProcDump : capturer un programme figé',
  get_apps_status: 'Logiciels courants : état', install_apps: 'Installer des logiciels', download_app_installers: 'Préparer les installeurs sur la clé',
  get_printers: 'Imprimantes', clear_print_queue: "Débloquer la file d'impression", get_update_history: 'Historique Windows Update', reset_windows_update: 'Réparer Windows Update', get_bitlocker_status: 'BitLocker',
  get_crash_dumps: 'Analyse des minidumps', get_crash_dumps_quick: 'Minidumps (lecture rapide)', enable_minidumps: 'Activer les vidages mémoire',
}
const DIAG = ['get_system_info', 'get_top_processes', 'get_startup_items', 'get_disk_info', 'get_cleanup_estimate', 'get_event_errors',
  'get_failed_services', 'get_boot_performance', 'get_updates_security', 'get_power_plan', 'get_network_info',
  'get_smart_details', 'get_memory_info', 'get_temperatures', 'get_battery', 'get_drivers', 'get_license_status', 'get_bsod_analysis', 'get_security_audit', 'get_crash_dumps_quick', 'get_wifi', 'get_firewall_status', 'get_update_history', 'get_bitlocker_status']
const DUR = [3.0, 4.2, 1.5, 3.7, 0.7, 0.7, 2.8, 0.5, 4.5, 0.5, 12.1, 1.8, 0.7, 2.5, 0.5, 5.4, 1.4, 0.5, 1.1, 0.3, 4.1, 2.2, 3.4, 0.9]

const state = { done: new Set(), dry: false, unlocked: false, model: 'claude-sonnet-5-5', hasKey: true, cpu: 12 }
const raw = data.raw
raw.get_installed_programs ||= { count: 0, programs: [] }
// Disques d'EXEMPLE (le runner Windows de la CI n'a que des disques virtuels,
// sans SMART) : ils montrent l'affichage d'un SSD NVMe et d'un HDD réels.
if (raw.get_smart_details && data.examples?.smart) raw.get_smart_details.disks.push(...data.examples.smart)
// Vidages d'EXEMPLE (aucun écran bleu sur le runner de la CI).
// Le 1er vidage est un EXEMPLE ; le 2e est un vrai minidump produit sur le
// runner Windows (vidage en direct), analysé par Mitsabo et par cdb.
if (data.examples?.crash) {
  raw.get_crash_dumps_quick = data.examples.crash
  raw.get_crash_dumps = data.examples.crash_deep || data.examples.crash
}

function summary() {
  const full = DIAG.every((t) => state.done.has(t))
  const alerts = full ? data.snapshot.alerts : []
  let score = 100
  alerts.forEach((a) => (score -= [2, 7, 20][a.level]))
  return { alerts, score: state.done.size ? Math.max(0, score) : null, metrics: full ? data.snapshot.metrics : {}, done: [...state.done] }
}

export const backend = {
  async Info() {
    return { version: '0.2.0', machine: data.snapshot.machine, dry_run: state.dry, windows: false, base_dir: 'E:\\mitsabo-pc', model: state.model, has_key: state.hasKey, env_key: false, unlocked: state.unlocked }
  },
  async Live() {
    state.cpu = Math.max(2, Math.min(95, state.cpu + (Math.random() - 0.5) * 9))
    const ram = 32 + Math.sin(Date.now() / 9000) * 2.5
    return { t: Date.now(), cpu: Math.round(state.cpu * 10) / 10, ram: Math.round(ram), ram_used_gb: Math.round(ram * 0.8) / 10, ram_total_gb: 8, disk_free_gb: 29.2, disk_total_gb: 149.9, uptime_h: 0.4 }
  },
  async Tools() {
    return Object.entries(LABELS).map(([name, label]) => ({ name, label, action: !name.startsWith('get_') }))
  },
  async DiagTools() {
    return DIAG.map((name) => ({ name, label: LABELS[name] }))
  },
  async Cached(name) {
    return state.done.has(name) ? raw[name] : null
  },
  async Summary() {
    return summary()
  },
  async RunTool(name, input) {
    await sleep(500 + Math.random() * 700)
    if (name === 'disk_benchmark' && data.extra?.disk_benchmark) return { tool: name, label: LABELS[name], status: 'ok', data: data.extra.disk_benchmark, duration: 25 }
    if (data.extra?.[name] && !raw[name]) raw[name] = data.extra[name]
    // Installation de démonstration : l'état suit les résultats réels du runner.
    if (name === 'install_apps' && raw.get_apps_status) {
      for (const r of raw.install_apps.results) {
        const a = raw.get_apps_status.apps.find((x) => x.id === r.id && input.apps.includes(x.id))
        if (a && r.version) Object.assign(a, { installed: true, version: r.version })
      }
      if (!state.dry) {
        state.done.add(name)
        return { tool: name, label: LABELS[name], status: 'ok', data: { ...raw.install_apps, results: raw.install_apps.results.filter((r) => input.apps.includes(r.id)) }, duration: 120 }
      }
    }
    if (raw[name]) {
      state.done.add(name)
      return { tool: name, label: LABELS[name], status: 'ok', data: raw[name], duration: 1.2 }
    }
    if (state.dry) return { tool: name, label: LABELS[name], status: 'simulé', data: { dry_run: true }, duration: 0 }
    return { tool: name, label: LABELS[name], status: 'ok', data: { ok: true, demo: true, input }, duration: 1.0 }
  },
  async RunDiagnostic() {
    ;(async () => {
      emit('diag:start', DIAG.length)
      for (let i = 0; i < DIAG.length; i++) {
        emit('diag:step', { index: i, tool: DIAG[i], label: LABELS[DIAG[i]] })
        await sleep(350 + Math.random() * 400)
        state.done.add(DIAG[i])
        emit('diag:progress', { index: i, result: { tool: DIAG[i], label: LABELS[DIAG[i]], status: 'ok', data: raw[DIAG[i]], duration: DUR[i] } })
      }
      emit('diag:done', summary())
    })()
  },
  async SysTools() {
    const desc = {
      procexp: 'Process Explorer : processus, DLL et handles en détail, vérification VirusTotal',
      procmon: "Process Monitor : toute l'activité fichiers, registre et processus en temps réel",
      tcpview: 'TCPView : connexions réseau en temps réel par programme',
      autoruns: 'Autoruns : tout ce qui démarre avec Windows (services, pilotes, tâches, extensions)',
      rammap: 'RAMMap : utilisation détaillée de la mémoire vive',
      diskmon: 'DiskMon : activité du disque en temps réel',
      ZoomIt: "ZoomIt : zoom et annotation de l'écran pour expliquer au client",
      vmmap: "VMMap : mémoire d'un processus en détail (fuites mémoire)",
      DiskView: "DiskView : carte graphique de l'occupation du disque",
      disk2vhd: "Disk2vhd : image VHDX d'un disque avant une intervention risquée",
      AccessEnum: 'AccessEnum : qui a accès à quels dossiers et clés de registre',
      ShareEnum: 'ShareEnum : partages réseau et leurs permissions',
      Winobj: 'WinObj : objets internes de Windows (usage avancé)',
      LoadOrd: 'LoadOrder : ordre de chargement des pilotes et services',
      Desktops: "Desktops : jusqu'à quatre bureaux virtuels",
      Bginfo: "BgInfo : informations du PC affichées sur le fond d'écran",
    }
    const ess = ['procexp', 'procmon', 'tcpview', 'autoruns', 'rammap', 'diskmon', 'ZoomIt']
    return Object.entries(desc).map(([name, description]) => ({ name, description, available: ess.includes(name), essential: ess.includes(name) }))
  },
  async LaunchSysinternals() {},
  async AgentBusy() {
    return false
  },
  async SaveReport() {
    await sleep(400)
    return 'E:\\mitsabo-pc\\rapports\\' + data.snapshot.machine + '\\2026-11-29_15-31-23.html'
  },
  async History() {
    return [data.snapshot]
  },
  async ReportFiles() {
    return ['E:\\mitsabo-pc\\rapports\\' + data.snapshot.machine + '\\2026-11-29_15-31-23.html']
  },
  async OpenPath() {},
  async NewIntervention() {
    state.done.clear()
  },
  async SetDryRun(on) {
    state.dry = on
  },
  async SetKey() {
    state.hasKey = true
    state.unlocked = true
  },
  async Unlock(pw) {
    if (!pw) throw new Error('mot de passe incorrect')
    state.unlocked = true
  },
  async SetModel(m) {
    state.model = m
  },
  async AgentSend(text) {
    if (!state.unlocked) throw new Error('clé API verrouillée')
    ;(async () => {
      await sleep(600)
      emit('agent:info', 'Skill chargé : pc-lent')
      emit('agent:text', "Je commence par l'état général de la machine et les processus.")
      for (const t of ['get_system_info', 'get_top_processes', 'get_startup_items']) {
        emit('agent:tool-start', { tool: t, label: LABELS[t], action: false, input: {} })
        await sleep(700)
        state.done.add(t)
        emit('agent:tool-end', { tool: t, label: LABELS[t], status: 'ok', data: raw[t], duration: 1.1 })
      }
      await sleep(500)
      emit('agent:text', "(Réponse de démonstration) RAM utilisée à 32 % sur 8 Go, aucun processus anormal : le plus actif est WindowsTerminal à 6 % CPU.\n\n3 programmes se lancent au démarrage. « AzureArcSetup » n'est pas nécessaire sur ce poste : je propose de le désactiver (réversible).")
      emit('agent:confirm', { id: 1, tool: 'disable_startup_item', label: LABELS.disable_startup_item, description: 'Désactive un programme au démarrage, comme le Gestionnaire des tâches (réversible).', input: { name: 'AzureArcSetup' }, long: false })
    })()
  },
  async AgentConfirm(id, ok) {
    ;(async () => {
      if (ok) {
        emit('agent:tool-start', { tool: 'disable_startup_item', label: LABELS.disable_startup_item, action: true, input: { name: 'AzureArcSetup' } })
        await sleep(800)
        emit('agent:tool-end', { tool: 'disable_startup_item', label: LABELS.disable_startup_item, status: state.dry ? 'simulé' : 'ok', data: { ok: true }, duration: 0.6 })
        emit('agent:text', '(Réponse de démonstration) « AzureArcSetup » est désactivé au démarrage. Effet à la prochaine ouverture de session.')
      } else {
        emit('agent:text', "(Réponse de démonstration) D'accord, je n'y touche pas.")
      }
      emit('agent:done', { in: 0, out: 0 })
    })()
  },
  async AgentStop() {},
  async AgentReport() {
    await sleep(800)
    return { summary: 'Synthèse de démonstration.', path: 'E:\\mitsabo-pc\\rapports\\demo.html' }
  },
}

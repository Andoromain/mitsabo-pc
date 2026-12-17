# Mitsabo PC

Dernière version : voir l'onglet [Releases](https://github.com/Andoromain/mitsabo-pc/releases) (zip de la clé `mitsabo-pc-<version>-usb.zip`).

Kit de maintenance Windows 10/11 portable sur clé USB, avec un agent IA (API Claude) qui diagnostique, propose et applique des corrections après validation du technicien.

## Contenu de la clé

```
USB/
├── START-GUI.bat           interface graphique (MitsaboPC.exe) en administrateur
├── START.bat               console, en administrateur
├── START-SIMULATION.bat    même chose, aucune action réellement exécutée
├── MitsaboPC.exe           interface graphique (Wails + Vue 3 + Vuetify)
├── mitsabo.exe             version console, aucune installation
├── config.json             modèle, max_tokens, clé API chiffrée
├── skills/                 procédures de diagnostic (SKILL.md)
├── tools/                  outils portables optionnels (Autoruns, CrystalDiskInfo…)
│   └── uv/                 uv portable pour Windows-MCP (uvx.exe, Python et cache)
├── rapports/NOM-PC/        rapports HTML + historique JSON par machine
└── logs/                   journal JSONL de chaque outil exécuté
```

## Premier lancement

1. Copier le contenu de `usb/` sur la clé.
2. Lancer `START.bat` → menu 6 « Configurer la clé API ». La clé est chiffrée dans `config.json` (AES-256-GCM, mot de passe dérivé par PBKDF2-SHA256, 300 000 itérations). Le mot de passe est demandé à chaque session agent.
   La variable d'environnement `ANTHROPIC_API_KEY` est prioritaire si elle existe.

## Interface graphique

`MitsaboPC.exe` (lancé par `START-GUI.bat`), option `--diag` pour lancer le diagnostic dès l'ouverture : tableau de bord avec jauges et courbe temps réel CPU/RAM, processus (tri, graphiques, arrêt), démarrage (activation/désactivation, durée des boots), stockage (volumes, santé SMART, nettoyage), sécurité et journaux, réseau, maintenance (SFC, DISM, chkdsk…), assistant IA avec validation des actions, rapports et évolution du PC.

Nécessite le runtime WebView2 (présent sur Windows 11 et sur Windows 10 à jour).

Développement de l'interface : `cd gui/frontend && npm install && npm run dev`. Dans un navigateur, un backend de démonstration (`src/mock.js`) fournit des données mesurées sur un vrai Windows. L'exécutable est compilé par GitHub Actions (job « Application graphique »).

## Modes

| Menu | Mode | IA |
|---|---|---|
| 1 | Diagnostic rapide : 11 contrôles, constats automatiques, rapport HTML | non |
| 2 | Agent : tu décris le symptôme, il charge le skill adapté, mesure, propose, agit après ton accord | oui |
| 3 | Outils manuels : lancer n'importe quel outil toi-même | non |
| 4 | Historique des interventions sur ce PC | non |

Ligne de commande : `mitsabo diag`, `mitsabo agent`, `mitsabo setkey`, `mitsabo tools`, option `-dry-run`.

Dans l'agent : `/rapport` (synthèse IA + rapport), `/quitter`, `/cout` (tokens consommés), Ctrl+C interrompt l'étape en cours.

## Sécurité

- Le modèle n'a **pas de shell libre** parmi ses outils intégrés : uniquement les 76 outils déclarés (46 lecture, 30 actions). Exception : `win_PowerShell` de Windows-MCP (voir plus bas), qui demande l'accord à chaque commande et se désactive par `exclude_tools`.
- Chaque action demande une confirmation o/n. Un refus est transmis au modèle comme définitif.
- Point de restauration créé automatiquement avant la première action (Windows en limite la création à un par 24 h : le point existant est alors signalé).
- Entrées validées en Go : PID ≥ 5 et nom correspondant au PID, processus et services système protégés (lsass, csrss, svchost, RpcSs, WinDefend…), GUID, lettre de lecteur, cibles de nettoyage en liste fermée.
- Désactivation au démarrage par la clé `StartupApproved` (comme le Gestionnaire des tâches) : réversible avec `enable_startup_item`.
- La corbeille n'est vidée que sur demande explicite.

## Outils

Lecture (46) : `get_system_info`, `get_top_processes`, `get_startup_items`, `get_disk_info`, `get_smart_details` (santé SMART façon CrystalDiskInfo, ATA et NVMe), `get_folder_sizes`, `get_cleanup_estimate`, `get_event_errors`, `get_failed_services`, `get_boot_performance`, `get_network_info`, `get_updates_security`, `get_pending_updates`, `get_power_plan`, `get_installed_programs`, `get_memory_info`, `get_temperatures`, `get_battery`, `battery_report`, `get_drivers`, `get_license_status` (lecture seule), `get_bsod_analysis`, `get_crash_dumps` et `get_crash_dumps_quick` (minidumps façon BlueScreenView + `!analyze -v`), `get_security_audit`, `get_wifi` (API WLAN native : signal, canal, voisins), `get_network_diagnostics`, `ping_test`, `get_network_connections`, `get_firewall_status`, `get_printers`, `get_update_history` (échecs expliqués : 0x80070002, 0x800f0922…), `get_bitlocker_status` (la clé n'est jamais affichée), `get_sysinternals_status`, `get_autoruns`, `get_unsigned_files` (Sigcheck), `find_file_locks` (Handle), `virustotal_check` (Sigcheck + VirusTotal, empreintes seulement), `get_tcp_connections` (Tcpvcon), `get_unsigned_dlls` (ListDLLs), `get_cpu_features` (Coreinfo), `find_alternate_streams` (Streams), `get_pending_file_moves` (PendMoves), `tcp_ping` (PsPing), `get_apps_status`, `get_uv_status`.

Actions (30) : `create_restore_point`, `kill_process`, `disable_startup_item`, `enable_startup_item`, `clean_temp` (temporaires, Windows Update, optimisation de distribution, miniatures, rapports d'erreurs, cache navigateurs, vidages mémoire, corbeille), `restart_service`, `set_power_plan`, `run_sfc`, `run_dism`, `flush_dns`, `reset_network`, `schedule_chkdsk`, `disk_benchmark` (vitesse façon CrystalDiskMark), `schedule_memory_test`, `defender_update`, `defender_scan`, `install_updates`, `activate_windows` (activation officielle avec la clé du client ou la clé OEM du BIOS), `enable_minidumps`, `speed_test` (débit Cloudflare, données plafonnées), `renew_ip`, `set_dns`, `restart_adapter`, `clear_print_queue`, `reset_windows_update` (caches renommés en .old, réversible), `sysinternals_install`, `uv_install` (uv pour Windows-MCP), `capture_process_dump` (ProcDump, analysé par cdb si présent), `install_apps` et `download_app_installers` (voir ci-dessous).

Skills : `pc-lent`, `disque-plein`, `demarrage-lent`, `ecran-bleu`, `disque-defaillant`, `logiciels-indesirables`, `internet-lent`, `imprimante`, `windows-update-bloque`, `surchauffe`, `batterie-portable`, `mise-en-service`, `audit-securite`, `fichier-verrouille`, `programme-fige`, `virtualisation`.

## Installation de logiciels

Menu 8 de la console, page « Logiciels » de l'interface, ou demande à l'agent : Google Chrome (MSI Entreprise), Mozilla Firefox (français), Opera, Microsoft Teams (nouveau Teams, tous les utilisateurs) et Citrix Workspace. Chaque installeur est téléchargé depuis le site officiel de l'éditeur, sa signature numérique est vérifiée (éditeur attendu), puis il est lancé en silencieux. Les installeurs sont gardés 30 jours dans `tools\installers` sur la clé : « Préparer sur la clé » les télécharge à l'avance pour les clients sans bonne connexion (Teams et Opera téléchargent quand même une partie pendant l'installation). Ajouter un logiciel : une entrée dans `internal/tools/tools_apps.go`.

## Sysinternals

La suite Microsoft Sysinternals n'est pas incluse dans le dépôt : le bouton « Installer sur la clé » (ou l'outil `sysinternals_install`) télécharge depuis download.sysinternals.com, dans `tools\sysinternals`, les 15 outils essentiels (Autoruns, Sigcheck, Handle, Process Explorer, Process Monitor, TCPView, RAMMap, DiskMon, ZoomIt, ListDLLs, ProcDump, Coreinfo, Streams, PendMoves, PsTools) ou, sur option, la suite complète (≈ 360 Mo, 445 Mo sur la clé ; versions ARM64 ignorées). L'agent utilise les versions ligne de commande (autorunsc, sigcheck, handle, tcpvcon, listdlls, coreinfo, streams, pendmoves, psping, procdump) ; la page Sysinternals ouvre aussi les outils graphiques (Process Explorer, Process Monitor, TCPView, Autoruns, RAMMap, DiskMon, ZoomIt, et avec la suite complète VMMap, DiskView, Disk2vhd, AccessEnum, ShareEnum, LoadOrder, WinObj, Desktops, BgInfo). Les outils sont lancés avec `-accepteula`, ce qui enregistre l'acceptation de la licence dans le registre de l'utilisateur sur le PC.

## Windows-MCP (voir et piloter l'écran)

Quand [Windows-MCP](https://github.com/CursorTouch/Windows-MCP) (licence MIT) est disponible, l'agent peut aussi voir l'écran et piloter Windows : capture d'écran, lecture des fenêtres, clics, saisie, raccourcis, lancement d'applications. Utile pour lire un message d'erreur affiché ou suivre l'interface d'un logiciel. Les outils intégrés restent prioritaires pour le diagnostic.

Mitsabo lance lui-même le serveur en local (`uvx windows-mcp==0.9.1 serve`, transport stdio) et transmet ses outils au modèle sous le préfixe `win_`. Rien ne passe par Internet à part l'API Claude : le serveur tourne sur le PC du client et s'arrête avec Mitsabo.

**Installation sur la clé** : rien à faire. Windows-MCP a besoin d'uv, qui n'est pas dans le zip (logiciel tiers non redistribué). Au premier lancement de l'agent avec Internet, si `tools\uv\uvx.exe` est absent et qu'aucun `uvx` n'est dans le PATH, Mitsabo télécharge uv 0.13.17 (version épinglée, ≈ 20 Mo) depuis sa release officielle sur GitHub (astral-sh/uv), vérifie son empreinte SHA-256 et l'extrait dans `tools\uv\`. Le bouton « Installer uv » de la page Réglages (ou l'outil `uv_install`) fait la même chose à l'avance. Ensuite uv télécharge Python 3.14 et Windows-MCP dans `tools\uv\` (≈ 200 Mo, une à trois minutes) ; les fois suivantes, tout est déjà sur la clé. Hors ligne (`offline: true`) rien n'est téléchargé : copier alors `uv.exe` et `uvx.exe` (`uv-x86_64-pc-windows-msvc.zip`) dans `tools\uv\` à la main. Si uv ne peut pas être installé, l'agent continue sans Windows-MCP.

**Accords** :
- Lecture de l'écran (`win_Screenshot`, `win_Snapshot`, `win_Scrape`, `win_Wait`…) : sans accord.
- Pilotage (`win_Click`, `win_Type`, `win_App`, `win_Shortcut`…) : un seul accord, au premier geste, valable pour toute l'intervention. Un refus ne vaut que pour ce geste.
- `win_PowerShell`, `win_Registry`, `win_FileSystem`, `win_Process` et tout outil sans indication de lecture seule : accord à chaque appel, avec la commande affichée. Point de restauration avant la première action (sauf `win_Process`).
- Mode simulation : les actions ne sont pas exécutées.

**Réglages** (`config.json`, tous facultatifs) :

```json
"windows_mcp": {
  "enabled": true,
  "version": "0.9.1",
  "exclude_tools": ["PowerShell", "Registry"],
  "confirm_each_ui": false,
  "offline": false,
  "start_timeout_s": 240,
  "env": { "WINDOWS_MCP_SCREENSHOT_SCALE": "0.75" }
}
```

`enabled: false` coupe Windows-MCP ; `exclude_tools` retire des outils ; `confirm_each_ui` demande l'accord à chaque clic ; `offline` interdit tout téléchargement (cache déjà rempli) ; `command` et `args` remplacent la commande de lancement. La télémétrie de Windows-MCP est coupée (`ANONYMIZED_TELEMETRY=false`), les captures sont limitées à 1560 px de côté pour que les coordonnées restent justes une fois l'image reçue par l'API. Seules les 3 dernières captures restent dans la conversation. Journal du serveur : `logs\windows-mcp_<date>.log`.

## Analyse des écrans bleus

Mitsabo lit lui-même les minidumps (`C:\Windows\Minidump`) : code d'arrêt expliqué en français, conseils, pilote probablement en cause (adresse fautive puis pile d'appels, comme BlueScreenView) et pilotes présents dans la pile.

Pour l'analyse exacte (module et version), placer le débogueur Microsoft sur la clé : installer « Debugging Tools for Windows » (Windows SDK, gratuit), puis copier `Windows Kits\10\Debuggers\x64` dans `tools\debuggers\x64`. Mitsabo lance alors `!analyze -v` ; les symboles Microsoft sont téléchargés une fois (Internet requis) et gardés dans `tools\symbols`.

## Ajouter un skill

Créer `skills/<nom>/SKILL.md`, même format que Claude Code :

```markdown
---
name: imprimante
description: Imprimante qui n'imprime plus, file d'attente bloquée.
---
# Procédure
1. get_failed_services …
2. Si le spouleur est arrêté : restart_service Spooler …
```

Seuls `name` et `description` sont envoyés au modèle au départ ; le corps est chargé à la demande (`load_skill`).

## Ajouter un outil

1. Écrire le script dans `internal/tools/scripts/mon_outil.ps1`. Il reçoit ses paramètres dans `$P` et renvoie un objet (`[ordered]@{…}`), converti en JSON automatiquement. Il est exécuté par Windows PowerShell 5.1.
2. L'enregistrer dans `internal/tools/tools.go` avec `register(&Tool{…})` : `Kind: Read` ou `Action`, schéma, validation.
3. Recompiler.

## Compilation

```bash
go test ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o usb/mitsabo.exe ./cmd/mitsabo
```

Aucune dépendance externe (Go 1.24+, bibliothèque standard uniquement).

## GitHub Actions

- **CI** (à chaque push sur `main`) : format, vet, tests, compilation de `mitsabo.exe` (artefact `mitsabo-pc-usb`), puis sur un runner Windows : vérification de la syntaxe des scripts PowerShell et exécution réelle du diagnostic rapide (artefact `rapport-windows-runner` avec le rapport HTML et le journal).
- **Release** : onglet *Actions → Release → Run workflow*, saisir la nouvelle version (ex. `v0.7`). Le workflow compile, crée le zip de la clé et publie la release avec `mitsabo.exe`, `mitsabo-pc-<version>-usb.zip` et `SHA256SUMS.txt`. Pousser un tag `v*` déclenche la même chose.

## Architecture

```
cmd/mitsabo        interface console (menu, confirmations)
gui                 interface graphique MitsaboPC.exe (Wails + Vue 3 + Vuetify)
internal/tools      outils + scripts PowerShell embarqués
internal/ps         exécution PowerShell / commandes natives (UTF-8, UTF-16 de sfc)
internal/session    exécution, confirmations, point de restauration, journal
internal/agent      boucle agent (API Messages, tool use, skills, cache de prompt)
internal/mcp        client MCP stdio minimal (initialize, tools/list, tools/call)
internal/winmcp     lancement de Windows-MCP, classement de ses outils (lecture, pilotage, sensibles)
internal/report     constats automatiques, rapport HTML, historique
internal/config     config.json, clé API chiffrée
```

La console (`consoleUI`, `cmd/mitsabo/main.go`) et l'interface graphique (`guiUI`, `gui/app.go`) sont deux implémentations de la même interface `agent.UI` (Assistant, ToolStart, ToolEnd, Confirm, Info). Elles réutilisent `tools`, `session`, `agent` et `report` sans modification.

## Limites connues

- Exe non signé : SmartScreen ou l'antivirus peuvent avertir au premier lancement.
- L'agent nécessite Internet sur le PC client ; sans connexion, utiliser le diagnostic rapide.
- Windows-MCP : le premier lancement télécharge Python et ses dépendances (Internet requis) ; sur une clé lente, le démarrage peut prendre plusieurs minutes.
- `get_boot_performance` et plusieurs mesures disque exigent les droits administrateur.
- La désactivation au démarrage agit sur la session de l'utilisateur qui a lancé Mitsabo PC (HKCU) : si l'élévation se fait avec un autre compte admin, les éléments HKCU concernent ce compte.

## Contribuer

Voir [CONTRIBUTING.md](CONTRIBUTING.md). Les failles de sécurité se signalent en privé : [SECURITY.md](SECURITY.md).

## Licence

[MIT](LICENSE) © 2026 Ando Romain RAZAFINANDRASANA.

Logiciel fourni sans garantie : il agit en administrateur sur des PC réels, à utiliser en connaissance de cause (mode simulation pour découvrir). Windows, Sysinternals, Teams, Chrome, Firefox, Opera, Citrix et les autres noms cités sont des marques de leurs propriétaires ; Mitsabo PC n'est affilié à aucun d'eux et ne redistribue pas leurs logiciels.

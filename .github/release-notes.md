Kit de maintenance Windows 10/11 portable sur clé USB : analyse, correction et installation, avec ou sans agent IA.

### Installation sur la clé
1. Télécharger **`mitsabo-pc-<version>-usb.zip`** (pas seulement les .exe) et extraire le dossier `mitsabo-pc\` sur la clé USB.
2. Chez le client, lancer **`START-GUI.bat`** (interface graphique) ou `START.bat` (console). Le .bat relance le programme en administrateur.
3. Pour l'agent IA : enregistrer la clé API Anthropic (page Réglages, ou menu 6 de la console), chiffrée par mot de passe.
4. Premier essai conseillé : `START-SIMULATION.bat` (les actions sont décrites, rien n'est modifié).

**Mise à jour d'une clé existante** : remplacer `MitsaboPC.exe`, `mitsabo.exe` et le dossier `skills\`. Garder `tools\` (Sysinternals, installeurs déjà téléchargés) et `rapports\` (historique des PC).

### Contenu
- **74 outils** : 45 en lecture, 29 actions. Chaque action demande une confirmation et crée un point de restauration automatique avant la première modification.
- **Interface graphique** : tableau de bord avec score de santé, processus et graphiques en temps réel, démarrage, santé des disques (SMART façon CrystalDiskInfo), stockage, matériel, écrans bleus, sécurité, réseau, Sysinternals, maintenance, logiciels, assistant IA, rapports.
- **Diagnostic complet sans IA** et rapport HTML à remettre au client ; historique par machine.
- **Écrans bleus** : lecture des minidumps (code d'arrêt expliqué, pilote en cause), analyse approfondie avec le débogueur Microsoft si présent.
- **Réseau** : test de débit, qualité du signal Wi-Fi, diagnostic DNS/passerelle, DNS, renouvellement IP.
- **Windows Update** : installation, historique avec les codes d'erreur expliqués, réparation (caches renommés, réversible).
- **Microsoft Sysinternals** (téléchargés depuis le site de Microsoft sur demande) : Autoruns, Sigcheck et VirusTotal, ListDLLs, Handle, Tcpvcon, PsPing, ProcDump, Coreinfo, Streams, PendMoves ; 16 outils graphiques à ouvrir en un clic.
- **Installation de logiciels** : Chrome, Firefox, Opera, Teams, Citrix Workspace, depuis le site officiel, signature vérifiée, en silencieux. Installeurs gardés sur la clé pour les PC suivants.
- **Imprimantes, BitLocker, batterie, températures, pilotes, licence Windows, Defender, benchmark disque, test mémoire.**
- **Agent IA (API Claude)** avec 16 skills : pc-lent, disque-plein, démarrage-lent, écran-bleu, disque-défaillant, logiciels-indésirables, internet-lent, imprimante, windows-update-bloqué, surchauffe, batterie-portable, mise-en-service, audit-sécurité, fichier-verrouillé, programme-figé, virtualisation.
- **Nouveau : Windows-MCP**, l'agent peut voir l'écran et piloter Windows (capture, lecture des fenêtres, clics, saisie, lancement d'applications) pour lire un message d'erreur ou suivre un logiciel. Lecture de l'écran sans accord, pilotage avec un seul accord par intervention, `win_PowerShell`, `win_Registry`, `win_FileSystem` et `win_Process` avec accord à chaque appel. Réglages dans `config.json` (`windows_mcp`), désactivable avec `"enabled": false`.

### À savoir
- **Exécutables non signés** : SmartScreen peut afficher un avertissement (« Informations complémentaires » → « Exécuter quand même »).
- **L'interface a besoin de WebView2**, présent sur Windows 11 et sur Windows 10 à jour.
- **Espace sur la clé** : Sysinternals essentiels ≈ 240 Mo (suite complète ≈ 445 Mo) ; installeurs des 5 logiciels ≈ 710 Mo.
- **Matériel** : santé SMART, Wi-Fi, batterie et températures ne s'affichent que sur un vrai PC, pas dans une machine virtuelle.
- **Windows-MCP a besoin de uv, non fourni dans le zip** : télécharger `uv-x86_64-pc-windows-msvc.zip` (https://github.com/astral-sh/uv/releases) et copier `uv.exe` et `uvx.exe` dans `tools\uv\` sur la clé. Au premier lancement de l'agent avec Internet, uv télécharge Python et Windows-MCP dans `tools\uv\` (≈ 200 Mo, une à trois minutes). Sans uv, l'agent fonctionne comme avant, avec ses outils intégrés.
- Empreintes SHA-256 dans `SHA256SUMS.txt`.

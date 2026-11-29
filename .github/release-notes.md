Kit de maintenance Windows 10/11 portable avec agent IA.

### Installation sur la clé
1. Télécharger `mitsabo-pc-<version>-usb.zip` et extraire le dossier `mitsabo-pc/` sur la clé USB.
2. Lancer `START-GUI.bat` pour l'interface graphique, ou `START.bat` pour la console (relance automatique en administrateur).
3. Menu 6 : enregistrer la clé API Anthropic (chiffrée par mot de passe).

### Contenu
- Interface graphique `MitsaboPC.exe` : jauges, graphiques temps réel, assistant IA
- Diagnostic rapide sans IA (11 contrôles) + rapport HTML
- Agent IA (API Claude) : 12 outils de lecture, 12 actions avec confirmation, point de restauration automatique
- Skills : `pc-lent`, `disque-plein`, `demarrage-lent`
- Historique par machine, journal JSONL

### À savoir
- Exécutable non signé : SmartScreen peut afficher un avertissement (« Informations complémentaires » → « Exécuter quand même »).
- Premier essai conseillé avec `START-SIMULATION.bat` sur un PC de test.
- Empreintes SHA-256 dans `SHA256SUMS.txt`.

---
name: logiciels-indesirables
description: Publicités, navigateur détourné, pages qui s'ouvrent seules, suspicion de virus ou de logiciel malveillant.
---
# Logiciels indésirables : procédure

## 1. Collecte
1. get_security_audit : tâches planifiées suspectes, fichier hosts, extensions de navigateur.
2. get_startup_items : programmes au démarrage inconnus.
3. get_installed_programs : programmes récents ou inconnus, barres d'outils, faux optimiseurs.
4. get_updates_security : état de Defender, signatures.
5. get_network_info : proxy activé, DNS inhabituels.

## 2. Interprétation
- Tâche lançant PowerShell avec -enc, mshta, wscript, ou un exécutable dans AppData/Temp : très suspect.
- Entrées hosts redirigeant des sites connus (banques, Google, Microsoft) : détournement.
- Proxy activé sans raison chez un particulier : suspect.
- Extensions inconnues ou en double : à faire vérifier par l'utilisateur.

## 3. Plan
1. defender_update puis defender_scan quick ; full si quelque chose est trouvé.
2. Désactiver au démarrage les éléments suspects (réversible).
3. Signaler les programmes à désinstaller ; la désinstallation se fait avec l'utilisateur.
4. Ne jamais supprimer de fichiers système ou de tâches Microsoft.

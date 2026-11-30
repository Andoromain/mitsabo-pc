---
name: fichier-verrouille
description: Fichier ou dossier impossible à supprimer, renommer ou déplacer (« utilisé par un autre programme »), clé USB impossible à éjecter.
---
# Fichier verrouillé : procédure

Nécessite la suite Sysinternals sur la clé (sinon sysinternals_install).

## 1. Collecte
1. find_file_locks avec le nom du fichier, ou la lettre du lecteur pour une clé USB (ex. E:\).

## 2. Interprétation
- Le résultat donne le programme et son PID. Cas fréquents : Word ou Excel encore ouvert en arrière-plan, l'Explorateur qui affiche le dossier, l'antivirus qui analyse, OneDrive qui synchronise, un lecteur vidéo.

## 3. Plan
1. Demander au technicien de fermer proprement le programme (enregistrer le travail de l'utilisateur).
2. Sinon kill_process sur le PID trouvé (perte des données non enregistrées de ce programme).
3. Explorateur (explorer.exe) : il redémarre seul ; préférer fermer la fenêtre du dossier.
4. Antivirus ou OneDrive : attendre la fin de l'analyse ou de la synchronisation plutôt que de les arrêter.

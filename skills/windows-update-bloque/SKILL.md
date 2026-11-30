---
name: windows-update-bloque
description: Mises à jour Windows qui échouent, restent bloquées à un pourcentage, se réinstallent en boucle, ou erreur 0x8…
---
# Windows Update bloqué : procédure

## 1. Collecte
1. get_update_history : échecs, codes d'erreur expliqués, mises à jour qui échouent à répétition.
2. get_updates_security : service Windows Update, redémarrage en attente, date de la dernière mise à jour.
3. get_disk_info : espace libre sur C: (au moins 20 Go pour une mise à jour de version).
4. get_pending_updates : ce qui reste à installer.
5. get_pending_file_moves (PendMoves) si un redémarrage reste « en attente » même après redémarrage : fichiers que Windows doit remplacer.

## 2. Interprétation
- Redémarrage en attente : redémarrer AVANT toute autre action.
- 0x80070070 ou peu d'espace : nettoyer d'abord (clean_temp avec wu_cache).
- 0x80073712, 0x800f081f, 0x800f0831 : magasin de composants abîmé → DISM puis SFC.
- 0x80070002, 0x80240034, 0x8024a105, mises à jour en boucle : réparer Windows Update.
- 0x8024402c : problème de connexion (proxy, DNS) → voir le skill internet-lent.
- 0xc1900101 : pilote incompatible lors d'une mise à niveau → mettre à jour pilotes (surtout stockage et graphique) et débrancher les périphériques USB.

## 3. Plan (dans l'ordre)
1. Redémarrer si un redémarrage est en attente.
2. clean_temp [wu_cache] si le disque est presque plein.
3. reset_windows_update.
4. run_dism puis run_sfc.
5. install_updates, ou relancer Windows Update manuellement.
6. Si l'échec persiste sur une seule mise à jour : noter le KB et le code pour une installation manuelle depuis le catalogue Microsoft Update.

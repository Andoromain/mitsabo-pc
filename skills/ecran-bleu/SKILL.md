---
name: ecran-bleu
description: Écrans bleus (BSOD), redémarrages brutaux, PC qui plante ou se fige.
---
# Écrans bleus : procédure

## 1. Collecte
1. get_bsod_analysis : codes d'arrêt sur 90 jours (journal d'événements).
2. get_crash_dumps : lecture des minidumps (pilote probable, pilotes dans la pile) et, si cdb.exe est disponible, « !analyze -v » (module et version exacts). C'est la source la plus précise : la privilégier.
3. get_event_errors (30 jours) : Kernel-Power 41, erreurs disque, WHEA.
4. get_drivers : périphériques en erreur, pilotes anciens.
5. get_memory_info : résultats d'un éventuel test mémoire.
6. get_smart_details : santé des disques.
7. get_temperatures : surchauffe.

## 2. Interprétation par code
- 0x1A MEMORY_MANAGEMENT, 0x50 PAGE_FAULT, 0x19/0xC2 BAD_POOL : RAM d'abord, puis pilote.
- 0x124 WHEA_UNCORRECTABLE_ERROR : matériel (CPU, RAM, surchauffe, overclocking).
- 0xD1 / 0x0A IRQL : pilote, souvent réseau, Wi-Fi ou graphique.
- 0x116 VIDEO_TDR_FAILURE : pilote ou carte graphique.
- 0x133 DPC_WATCHDOG : pilote de stockage, firmware SSD.
- 0x7A, 0xF4, 0x154 : disque ou câble ; corréler avec la santé SMART.
- Kernel-Power 41 sans code : coupure électrique, alimentation, bouton.

Pilote désigné : se fier d'abord à IMAGE_NAME de l'analyse cdb, sinon au pilote « probable ». Si seul ntoskrnl.exe apparaît, la cause est souvent matérielle (RAM, disque, surchauffe) : ne pas accuser Windows.

## 3. Plan
1. Disque en Prudence/Mauvais : sauvegarde d'abord.
2. Code lié à la RAM : schedule_memory_test, puis redémarrage.
3. Pilote en cause : indiquer lequel mettre à jour (site du fabricant du PC). Ne pas désinstaller de pilote.
4. Fichiers système : run_dism puis run_sfc.
5. Conserver les minidumps (ne pas utiliser clean_temp sur minidumps) tant que le problème n'est pas résolu.

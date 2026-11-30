---
name: programme-fige
description: Un programme se fige (« Ne répond pas »), devient très lent ou plante régulièrement (Word, Excel, navigateur, logiciel métier).
---
# Programme figé ou qui plante : procédure

## 1. Collecte
1. get_top_processes : le programme, son PID, son processeur et sa mémoire.
2. get_event_errors : erreurs « Application Error » (1000) et « Application Hang » (1002) avec le module en cause.
3. get_unsigned_dlls : un module tiers chargé dans le programme (compléments Office, extensions, antivirus).
4. Si le programme est figé MAINTENANT : capture_process_dump (pid + nom). Le vidage est analysé si le débogueur est sur la clé.
5. get_memory_info et get_disk_info : manque de RAM ou disque plein (cause fréquente de lenteur).

## 2. Interprétation
- Module en cause dans le journal ou l'analyse = un complément ou une DLL tierce : le désactiver (compléments Office, extensions du navigateur) ou mettre à jour le logiciel qui l'a installé.
- Module Microsoft (ntdll.dll, KERNELBASE.dll) sans autre indice : fichiers abîmés → réparer le programme (Office : réparation rapide puis en ligne), puis run_sfc.
- Mémoire du programme qui grossit sans arrêt : fuite mémoire (VMMap, page Sysinternals, pour le confirmer), mettre à jour le logiciel.
- Antivirus tiers présent dans la pile : exclusion ou désinstallation de l'antivirus tiers à envisager avec le client.

## 3. Plan
1. Mettre à jour le programme ; désactiver le complément en cause.
2. Office : démarrer en mode sans échec (winword /safe) pour confirmer un complément.
3. run_sfc si des modules Windows sont en cause.
4. Le vidage reste sur la clé (rapports\NOM-PC\dumps) : il peut contenir des données personnelles, le supprimer après l'intervention.

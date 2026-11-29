---
name: disque-defaillant
description: Disque qui fait du bruit, très lent, erreurs de lecture, fichiers corrompus, santé SMART en Prudence ou Mauvais.
---
# Disque défaillant : procédure

## 1. Collecte
1. get_smart_details : note, raisons, attributs, vie restante, température.
2. get_event_errors : erreurs disk 7/51/153, Ntfs 55.
3. get_disk_info : espace libre, type HDD/SSD.

## 2. Interprétation (règles CrystalDiskInfo)
- Mauvais : un attribut sous son seuil, ou alerte critique NVMe. Le disque peut lâcher à tout moment.
- Prudence : secteurs réalloués (05), en attente (C5) ou non corrigibles (C6) > 0, vie restante ≤ 10 %, erreurs NVMe.
- Erreurs CRC (C7) qui augmentent : souvent le câble SATA, pas le disque.
- Température > 55 °C pour un HDD, > 70 °C pour un NVMe : ventilation.

## 3. Plan
1. Prudence ou Mauvais : dire clairement au technicien de SAUVEGARDER EN PREMIER.
2. Ne pas lancer disk_benchmark ni schedule_chkdsk sur un disque Mauvais avant sauvegarde : ces opérations sollicitent le disque.
3. Recommander le remplacement (SSD) et le clonage ou la réinstallation.
4. Si seules des erreurs CRC : changer le câble SATA puis recontrôler.

---
name: surchauffe
description: PC qui chauffe, ventilateur très bruyant, PC qui s'éteint tout seul ou ralentit fortement après quelques minutes.
---
# Surchauffe : procédure

## 1. Collecte
1. get_temperatures : zones ACPI, disques, carte graphique NVIDIA.
2. get_top_processes : processus qui occupe le processeur en continu (cause logicielle de la chauffe).
3. get_event_errors : arrêts brutaux (Kernel-Power 41), WHEA.
4. get_bsod_analysis / get_crash_dumps_quick : 0x124 WHEA, 0x101 CLOCK_WATCHDOG.
5. get_power_plan : mode Performances inutile sur un portable.
6. get_smart_details : température des disques.

## 2. Interprétation
- Processeur > 90 °C en charge, ou > 60 °C au repos : refroidissement insuffisant (poussière, pâte thermique sèche, ventilateur défaillant).
- Un processus à 25 %+ en continu (minage, mise à jour bloquée, logiciel malveillant) : traiter la cause logicielle d'abord.
- Arrêts brutaux sans écran bleu sous charge : protection thermique ou alimentation.
- Disque > 55 °C (HDD) ou > 70 °C (NVMe) : ventilation du boîtier.

## 3. Plan
1. Arrêter ou désactiver au démarrage le programme qui charge le processeur.
2. Mode d'alimentation Équilibré.
3. Dire clairement au technicien qu'un nettoyage physique est nécessaire si la chauffe persiste au repos : dépoussiérage, pâte thermique, ventilateur. Aucun réglage logiciel ne remplace cela.
4. Portable : vérifier que les aérations ne sont pas obstruées (utilisation sur lit ou canapé).

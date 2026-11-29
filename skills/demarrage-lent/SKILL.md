---
name: demarrage-lent
description: Démarrage de Windows ou ouverture de session très longue, bureau qui met longtemps à être utilisable.
---
# Démarrage lent : procédure

## 1. Collecte
1. get_boot_performance : durée des derniers démarrages et coupables identifiés par Windows.
2. get_startup_items : programmes et tâches au démarrage.
3. get_disk_info : HDD ou SSD.
4. get_failed_services : services automatiques en échec (exit_code ≠ 0).
5. get_updates_security : mises à jour en attente de redémarrage.

## 2. Interprétation
- boot_time_s : < 30 s bon avec SSD, 30–60 s moyen, > 90 s anormal. Avec un HDD, 60–120 s est hélas courant : le SSD est la vraie solution.
- slow_boot_causes : un élément avec degradation_ms > 3000 et plusieurs occurrences est une vraie cause. Pilote (type pilote) : proposer de le mettre à jour, pas de le désactiver.
- Mise à jour en attente : les démarrages restent lents tant qu'elle n'est pas terminée. Redémarrer d'abord.
- Démarrage rapide actif : « éteindre » ne vide pas la session noyau ; conseiller « Redémarrer » pour les tests.

## 3. Corrections
1. Désactiver les programmes inutiles au démarrage, en priorité ceux cités dans slow_boot_causes.
2. Service en échec non essentiel : le signaler. Ne redémarrer un service (restart_service) que s'il est lié au symptôme.
3. Si mise à jour en attente : demander au technicien de redémarrer et de remesurer.

## 4. Vérification
Le vrai test est le prochain démarrage : demander au technicien de redémarrer puis relancer get_boot_performance (la nouvelle mesure apparaît une à deux minutes après l'ouverture de session).

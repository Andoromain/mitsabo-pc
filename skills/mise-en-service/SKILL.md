---
name: mise-en-service
description: Préparer un PC neuf, réinstallé ou d'occasion avant de le remettre au client (checklist complète).
---
# Mise en service d'un PC : checklist

Objectif : un PC à jour, sécurisé, activé, sans logiciels inutiles, avec un rapport à remettre au client.

## 1. État des lieux (lecture)
1. get_system_info, get_smart_details, get_memory_info, get_battery.
2. get_license_status : Windows activé ? clé OEM dans le BIOS ?
3. get_updates_security et get_pending_updates.
4. get_drivers : aucun périphérique en erreur.
5. get_startup_items, get_installed_programs : logiciels préinstallés inutiles.
6. get_bitlocker_status : chiffrement et clé de récupération.

## 2. Mise à niveau
1. install_updates (plusieurs passes si besoin, redémarrer entre les passes).
2. Pilotes manquants : indiquer lesquels installer depuis le site du fabricant.
3. activate_windows si non activé ET clé OEM présente ou fournie par le client (activation officielle uniquement).
4. defender_update.
5. install_apps pour les logiciels demandés par le client (Chrome, Firefox, Opera, Teams, Citrix Workspace), APRÈS les mises à jour Windows. Ne pas installer ce que le client n'a pas demandé. Si la connexion du client est mauvaise, les installeurs préparés sur la clé (download_app_installers) sont utilisés.

## 3. Optimisation
1. Désactiver au démarrage les logiciels inutiles (garder antivirus, pilotes audio/touchpad, synchronisation utile).
2. Mode d'alimentation adapté (Équilibré).
3. clean_temp.
4. create_restore_point « PC prêt ».

## 4. Contrôle final
1. Relancer le diagnostic complet : aucun constat critique.
2. Si BitLocker est actif : rappeler au client de conserver sa clé de récupération.
3. Générer le rapport pour le client.

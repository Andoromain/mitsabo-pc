---
name: disque-plein
description: Disque C: plein ou presque plein, message « espace disque insuffisant », mises à jour qui échouent faute de place.
---
# Disque plein : procédure

## 1. Collecte
1. get_disk_info : espace libre par volume, taille du disque, type.
2. get_cleanup_estimate : ce que le nettoyage peut récupérer.
3. get_installed_programs : gros logiciels (size_mb) ou jeux inutiles.

## 2. Interprétation
- Moins de 10 % ou moins de 15 Go libres sur C: : Windows ralentit et les mises à jour échouent.
- Cache Windows Update (wu_cache) souvent de plusieurs Go : sans risque à supprimer.
- La corbeille contient des fichiers de l'utilisateur : la mentionner, ne la vider qu'avec accord explicite.
- Si le disque fait 128 Go ou moins : nettoyer ne suffira pas longtemps, conseiller un disque plus grand ou déplacer les données (Documents, Téléchargements) vers un autre disque.

## 3. Corrections
1. clean_temp avec ["user_temp", "windows_temp", "wu_cache"].
2. Proposer de vider la corbeille seulement si elle est grosse, en le demandant au technicien.
3. Lister les plus gros programmes installés et laisser le technicien décider (pas de désinstallation automatique).
4. Indiquer les gains possibles hors outil : Nettoyage de disque > Nettoyer les fichiers système (anciennes installations Windows), Téléchargements de l'utilisateur, fichier d'hibernation (powercfg /h off) si le démarrage rapide n'est pas nécessaire.

## 4. Vérification
get_disk_info : comparer l'espace libre avant/après et donner le gain total.

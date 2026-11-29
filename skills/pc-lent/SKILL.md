---
name: pc-lent
description: PC lent en général (lenteurs, ventilateur, programmes qui rament, 100 % disque ou CPU). À utiliser en premier si le symptôme est vague.
---
# PC lent : procédure

## 1. Collecte (outils de lecture, dans cet ordre)
1. get_system_info : RAM totale, % utilisé, uptime.
2. get_top_processes : qui consomme CPU, RAM et disque maintenant.
3. get_disk_info : type de disque (HDD/SSD), santé, espace libre.
4. get_startup_items : nombre de programmes au démarrage.
5. get_updates_security : redémarrage en attente, antivirus multiples.
6. get_event_errors (7 jours) : erreurs disque, écrans bleus.
7. get_power_plan : mode Économie d'énergie actif sur un PC fixe ?

## 2. Seuils d'interprétation
- RAM : < 8 Go sous Windows 11 avec navigateur = limite matérielle. Utilisation > 85 % en continu = manque de RAM.
- Disque système : HDD mécanique = cause n°1 des lenteurs, le dire clairement et conseiller un SSD. Espace libre < 10 % ou < 15 Go = problème.
- Santé disque différente de « Healthy », erreurs de lecture, événements disk 7/51/153 = disque en fin de vie : SAUVEGARDE D'ABORD, aucune action lourde (pas de chkdsk sur un disque qui meurt sans sauvegarde).
- Uptime > 7 jours : un simple redémarrage règle souvent le problème (le démarrage rapide fait que « éteindre » ne remet pas à zéro).
- Démarrage : plus de 8 à 10 programmes activés = trop.
- Un processus à > 25 % CPU en continu ou > 1,5 Go RAM : l'identifier (chemin) avant toute action. Méfiance si le chemin est dans AppData\Local\Temp ou un nom imitant un processus système : possible logiciel malveillant, recommander une analyse antivirus hors ligne.
- Deux antivirus actifs en même temps = lenteurs importantes.
- MsMpEng (Defender) très actif : souvent une analyse en cours, temporaire.

## 3. Plan de correction (du plus léger au plus lourd)
1. Désactiver les programmes inutiles au démarrage (disable_startup_item) : garder antivirus, pilotes audio/touchpad, synchronisation utile.
2. Nettoyer les temporaires (clean_temp : user_temp, windows_temp ; wu_cache si > 1 Go).
3. Mode d'alimentation Équilibré ou Performances sur un PC fixe.
4. Si erreurs système ou plantages : run_dism puis run_sfc.
5. Si erreurs NTFS (événement 55) : schedule_chkdsk.
6. Conseiller un redémarrage à la fin.

## 4. Vérification
Relancer get_top_processes et get_system_info après les actions, comparer avec le début.

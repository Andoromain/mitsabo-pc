---
name: imprimante
description: Imprimante qui n'imprime plus, documents bloqués dans la file, imprimante hors ligne ou introuvable.
---
# Imprimante : procédure

## 1. Collecte
1. get_printers : imprimantes, imprimante par défaut, état, travaux en attente et en erreur, état du spouleur, fichiers dans la file.
2. get_failed_services : le spouleur (Spooler) doit tourner.
3. get_drivers : pilote d'imprimante en erreur.
4. get_network_info / ping_test vers l'adresse de l'imprimante si son port est une adresse IP (port « IP_192.168.x.x »).

## 2. Interprétation
- Travaux en erreur ou anciens travaux bloqués : la file est bloquée, c'est la cause la plus fréquente.
- Spouleur arrêté : rien ne s'imprime.
- État « Hors ligne » avec un port IP : l'imprimante a changé d'adresse ou n'est plus sur le réseau (ping).
- Mauvaise imprimante par défaut : l'utilisateur imprime sur une autre machine (PDF, OneNote, ancienne imprimante).
- Pilote en erreur : réinstaller le pilote depuis le site du fabricant de l'imprimante.

## 3. Plan
1. clear_print_queue (les documents en attente devront être relancés : prévenir le technicien).
2. restart_service Spooler si le spouleur était arrêté.
3. Imprimante réseau injoignable : vérifier qu'elle est allumée et sur le même Wi-Fi ; redémarrer la box et l'imprimante.
4. Conseiller une imprimante par défaut correcte et la désactivation de « Laisser Windows gérer mon imprimante par défaut ».

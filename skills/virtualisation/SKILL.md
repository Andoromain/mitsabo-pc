---
name: virtualisation
description: WSL, Hyper-V, Docker, VirtualBox/VMware ou un émulateur Android (BlueStacks, LDPlayer) refusent de démarrer, erreur de virtualisation.
---
# Virtualisation : procédure

## 1. Collecte
1. get_cpu_features (Coreinfo) : VT-x / AMD-V et SLAT pris en charge ? Hyperviseur déjà actif ?
2. get_system_info : édition de Windows (Hyper-V exige Pro ou supérieur), RAM.
3. get_event_errors : erreurs Hyper-V ou WSL.

## 2. Interprétation
- Virtualisation non détectée et pas d'hyperviseur : désactivée dans le BIOS/UEFI. Le technicien doit l'activer (Intel Virtualization Technology / VT-x, ou AMD SVM Mode). Aucun outil ne peut le faire depuis Windows.
- Hyperviseur actif (Hyper-V, WSL 2, Windows Sandbox ou sécurité basée sur la virtualisation) : certains anciens émulateurs ou VirtualBox anciens entrent en conflit. Mettre à jour l'émulateur (versions compatibles Hyper-V) plutôt que de désactiver la sécurité.
- Processeur sans SLAT : Hyper-V ne fonctionne pas, quel que soit le réglage.
- Windows Famille : pas de Hyper-V ; WSL 2 et Docker Desktop (WSL 2) fonctionnent quand même.

## 3. Plan
1. Indiquer au technicien l'option BIOS exacte à activer selon le processeur (Intel ou AMD).
2. Ne jamais désactiver l'intégrité de la mémoire ou la sécurité basée sur la virtualisation sans accord explicite du client : cela réduit la protection du PC.

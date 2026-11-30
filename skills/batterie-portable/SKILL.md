---
name: batterie-portable
description: Batterie de portable qui se vide vite, ne charge plus, autonomie très faible, charge bloquée à un pourcentage.
---
# Batterie de portable : procédure

## 1. Collecte
1. get_battery : santé (capacité réelle / capacité d'origine), cycles, charge, secteur.
2. battery_report : rapport détaillé de Windows (historique d'autonomie), enregistré sur la clé.
3. get_top_processes et get_startup_items : programmes qui tournent en permanence.
4. get_power_plan : mode d'alimentation.
5. get_temperatures : chauffe.

## 2. Interprétation
- Santé < 60 % : batterie usée, l'autonomie ne reviendra pas → remplacement.
- Santé < 40 % ou cycles > 800 : remplacement recommandé, risque de coupure brutale.
- Charge bloquée à 60 ou 80 % : souvent une option constructeur de préservation de la batterie (Lenovo Vantage, MyASUS, Dell Power Manager), pas une panne.
- Bonne santé mais autonomie faible : cause logicielle (processus actifs, luminosité, mode Performances).

## 3. Plan
1. Désactiver les programmes inutiles au démarrage.
2. Mode Équilibré ou Économie d'énergie sur batterie.
3. Remettre le rapport batterie au client si un remplacement est conseillé (référence de la batterie dans le rapport).

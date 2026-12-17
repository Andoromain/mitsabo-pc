# Contribuer

Les contributions sont bienvenues : nouveaux outils, skills, corrections, traductions, retours d'intervention réelle.

## Prérequis

- Go 1.22+ (module principal sans dépendance externe)
- Node 20+ pour l'interface (`gui/frontend`)
- Windows 10/11 pour tester réellement les outils ; sous Linux ou macOS : tests Go et interface en mode démonstration

```bash
go test ./...                          # tests (Linux/macOS/Windows)
GOOS=windows go vet ./...              # vérification du code Windows
cd gui/frontend && npm install && npm run dev   # interface en démonstration
```

La CI GitHub exécute réellement les outils sur un Windows (diagnostic, Sysinternals, installation de logiciels, vidage noyau) : toute nouvelle fonction doit y être ajoutée.

## Règles

**Outils**
- Un outil = une entrée déclarée (`internal/tools`) : nom, description claire pour l'agent, schéma des paramètres, validation.
- Lecture (`Read`) ou action (`Action`). Une action doit être **réversible** autant que possible (renommer plutôt que supprimer, désactiver plutôt que désinstaller) et sa description doit dire ce qu'elle modifie.
- Jamais de commande libre construite à partir d'un texte de l'agent. Seule exception : `win_PowerShell` de Windows-MCP, toujours soumis à l'accord du technicien à chaque commande (désactivable par `exclude_tools`).
- Les scripts PowerShell reçoivent leurs paramètres dans `$P`. **Ne jamais utiliser `$p`** : PowerShell ignore la casse et écraserait les paramètres (un test le vérifie).
- Messages et sorties en français.

**Interface (Vuetify)**
1. Composants Vuetify d'abord (`v-row`, `v-card`, `v-list`…), pas de `div` quand un composant existe.
2. Puis classes utilitaires et props Vuetify (`pa-4`, `d-flex`, `color`, `variant`…).
3. Classe CSS dans `<style scoped>` en dernier recours. **Jamais de `style="..."`.**

**Skills** : un dossier `skills/<nom>/SKILL.md` (procédure : collecte, interprétation, plan). Voir « Ajouter un skill » dans le README.

**Refusé** : outils de contournement de licence ou d'activation, collecte de données personnelles du client, redistribution de logiciels tiers.

## Proposer une modification

1. Fork, branche, commits clairs (en français).
2. `go test ./...` et `GOOS=windows go vet ./...` passent.
3. Pull request avec ce qui a été testé (et sur quelle version de Windows).

Une faille de sécurité ne se signale pas par une issue : voir [SECURITY.md](SECURITY.md).

# Sécurité

Mitsabo PC s'exécute en administrateur sur les PC des clients : une faille peut avoir des conséquences réelles. Merci de la signaler **en privé**.

## Signaler une faille

- Onglet **Security** du dépôt → **Report a vulnerability** (signalement privé GitHub).
- Ne pas ouvrir d'issue publique pour une faille tant qu'elle n'est pas corrigée.

Indiquer si possible : la version (`mitsabo.exe version` ou page Réglages), l'outil ou l'écran concerné, les étapes pour reproduire, l'impact.

Réponse visée sous 7 jours. La correction est publiée dans une nouvelle version, et l'auteur du signalement est remercié dans les notes de version s'il le souhaite.

## Ce qui est considéré comme une faille

- Exécution de commandes ou de code arbitraires via l'agent IA, un paramètre d'outil, un fichier de la clé ou une page web.
- Action modifiant le système sans confirmation, ou contournement des protections (processus et services système protégés, liste blanche des outils Sysinternals, vérification des signatures des installeurs).
- Fuite de la clé API (stockée chiffrée sur la clé) ou de données du PC client hors de la clé.
- Téléchargement accepté d'un fichier non signé par l'éditeur attendu.

## Principes du projet

- L'agent n'a **aucun accès libre** au système : uniquement les outils déclarés, avec paramètres validés.
- Toute action demande une confirmation et crée un point de restauration avant la première modification.
- Aucun outil tiers n'est redistribué : Sysinternals, débogueur Microsoft et installeurs viennent du site de l'éditeur, signature vérifiée.
- Pas d'outil de contournement de licence (activation officielle Microsoft uniquement).

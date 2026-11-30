---
name: audit-securite
description: Audit de sécurité approfondi avec Sysinternals (Autoruns, Sigcheck) quand on soupçonne un logiciel malveillant persistant ou avant de rendre un PC sensible.
---
# Audit de sécurité approfondi : procédure

Nécessite la suite Sysinternals sur la clé (get_sysinternals_status ; sinon sysinternals_install : outils essentiels, quelques dizaines de Mo).

## 1. Collecte
1. get_autoruns : tous les points de démarrage non-Microsoft avec signatures.
2. get_unsigned_files : pilotes non signés dans System32\drivers.
3. get_security_audit : tâches suspectes, hosts, extensions.
4. get_network_connections : programmes connectés à Internet.
5. get_firewall_status et get_updates_security : pare-feu et antivirus actifs.

## 2. Interprétation
- Élément de démarrage non signé ET dans AppData/Temp/ProgramData racine : très suspect.
- Élément « fichier introuvable » : orphelin, sans danger, peut être désactivé.
- Pilote non signé dans System32\drivers : anormal sur Windows 10/11 (rootkit ou très vieux pilote).
- Programme inconnu avec beaucoup de connexions sortantes : à identifier.
- Une signature non vérifiée ne prouve pas une infection : beaucoup de petits logiciels ne sont pas signés.

## 3. Plan
1. defender_update puis defender_scan (full si un élément très suspect est trouvé).
2. Désactiver au démarrage les éléments suspects (réversible) avec l'accord du technicien.
3. Ouvrir Autoruns ou Process Explorer (page Sysinternals) pour une vérification VirusTotal manuelle.
4. Ne jamais supprimer de pilote ou de fichier système : signaler au technicien.

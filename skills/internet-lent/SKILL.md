---
name: internet-lent
description: Internet lent, coupures, Wi-Fi qui décroche, pages qui ne chargent pas, visio qui saccade.
---
# Internet lent ou instable : procédure

## 1. Collecte
1. get_wifi : signal (% et dBm), bande, canal, norme, débit de liaison, réseaux voisins et conseils.
2. get_network_info : cartes actives, IP, passerelle, DNS, proxy.
3. ping_test (vers la box, 30 pings) : pertes et gigue sur le réseau local.
4. get_network_diagnostics : DNS comparés, ports, traceroute.
5. speed_test profil « leger » (demander d'abord : consomme jusqu'à 70 Mo de forfait).
6. get_tcp_connections (Tcpvcon, si Sysinternals est sur la clé) ou get_network_connections : programme qui sature la connexion (mises à jour, cloud, torrent).
7. tcp_ping (PsPing) vers 1.1.1.1:443 ou un site précis quand le ping classique est bloqué (réseaux d'entreprise, certains opérateurs) : latence réelle d'une connexion web.

## 2. Interprétation
- Pertes vers la box > 2 % ou gigue élevée : problème LOCAL (Wi-Fi, câble, box), pas l'opérateur.
- Signal < 40 % ou RSSI ≤ -75 dBm : trop loin de la box. -67 dBm est le minimum pour la visio.
- Débit de liaison Wi-Fi faible (< 50 Mbit/s) alors que le signal est bon : pilote ou vieille norme (802.11g/n en 2,4 GHz).
- 2,4 GHz avec 4 voisins ou plus sur des canaux qui se chevauchent : changer de canal (1, 6 ou 11) ou passer en 5 GHz.
- DNS actuel beaucoup plus lent que 1.1.1.1 / 8.8.8.8 ou en échec : changer de DNS (set_dns, réversible).
- Proxy activé chez un particulier : suspect (voir skill logiciels-indesirables).
- Débit Internet faible mais pas de pertes locales : comparer en câble ; si identique, c'est l'abonnement ou l'opérateur.

## 3. Plan (du plus léger au plus lourd)
1. flush_dns.
2. set_dns cloudflare si le DNS actuel est lent ou en échec.
3. restart_adapter (carte Wi-Fi) si la liaison est dégradée.
4. renew_ip si l'adresse IP est incohérente (169.254.x.x).
5. reset_network en dernier recours (redémarrage nécessaire).
6. Conseils physiques : emplacement de la box, canal, répéteur, câble Ethernet.

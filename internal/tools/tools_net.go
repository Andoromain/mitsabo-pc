package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/Andoromain/mitsabo-pc/internal/ps"
	"github.com/Andoromain/mitsabo-pc/internal/speedtest"
	"github.com/Andoromain/mitsabo-pc/internal/wifi"
)

var (
	reAdapter = regexp.MustCompile(`^[\p{L}\p{N} ()#_.\-]{1,80}$`)
	reHost    = regexp.MustCompile(`^[A-Za-z0-9.\-:]{1,253}$`)
)

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func init() {
	// ---------------- LECTURE ----------------
	register(&Tool{Name: "get_wifi", Label: "Wi-Fi : signal et réseaux voisins", Kind: Read, Timeout: 30 * time.Second,
		Description: "Connexion Wi-Fi (réseau, signal en % et en dBm, canal, bande 2,4/5/6 GHz, norme Wi-Fi, débit de liaison, sécurité) et réseaux voisins avec leur canal et leur puissance, encombrement des canaux et conseils (canal à choisir, passage en 5 GHz, signal faible).",
		Schema:      obj(map[string]any{"scan": map[string]any{"type": "boolean", "description": "Relancer une recherche des réseaux (4 s, défaut : oui)"}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			scan := true
			if v, ok := in["scan"].(bool); ok {
				scan = v
			}
			return jsonOf(wifi.Read(scan)), nil
		}})
	register(&Tool{Name: "get_network_diagnostics", Label: "Diagnostic réseau", Kind: Read, script: "network_diagnostics.ps1", Timeout: 4 * time.Minute,
		Description: "Diagnostic de la connexion : vitesse de résolution DNS (DNS actuel comparé à Cloudflare et Google), accès aux ports web et messagerie, pertes vers la box (10 pings), chemin jusqu'à Internet (traceroute avec latence par saut). 1 à 3 minutes."})
	register(&Tool{Name: "ping_test", Label: "Test de ping", Kind: Read, script: "ping_test.ps1", Timeout: 3 * time.Minute,
		Description: "Pings répétés vers une adresse (défaut : la box) : pertes en %, latence min/moyenne/max, gigue. Révèle un Wi-Fi ou un câble instable.",
		Schema:      obj(map[string]any{"target": str("Adresse ou nom à tester (défaut : la box)"), "count": integer("Nombre de pings (défaut 20, max 100)")}),
		validate: func(in map[string]any) error {
			if t := getString(in, "target"); t != "" && !reHost.MatchString(t) {
				return fmt.Errorf("adresse invalide")
			}
			return nil
		}})
	register(&Tool{Name: "get_network_connections", Label: "Connexions réseau actives", Kind: Read, script: "network_connections.ps1",
		Description: "Connexions Internet établies par programme (nombre, adresses distantes, chemin) et ports en écoute. Utile pour repérer un programme qui consomme la connexion ou un logiciel suspect."})
	register(&Tool{Name: "get_firewall_status", Label: "Pare-feu", Kind: Read, script: "firewall_status.ps1",
		Description: "État du pare-feu Windows par profil (domaine, privé, public), type de réseau actif, pare-feu tiers, nombre de règles entrantes autorisées."})

	// ---------------- ACTIONS ----------------
	register(&Tool{Name: "speed_test", NoRestore: true, Label: "Test de débit Internet", Kind: Action, Timeout: 2 * time.Minute,
		Description: "Mesure le débit descendant et montant, la latence et la gigue (serveurs Cloudflare). Profil « leger » : 70 Mo de données au maximum ; « complet » : 400 Mo au maximum. Consomme du forfait : préférer « leger » sur une connexion limitée.",
		Schema:      obj(map[string]any{"profile": map[string]any{"type": "string", "enum": []string{"leger", "complet"}}}),
		native: func(ctx context.Context, in map[string]any) (string, error) {
			r, err := (&speedtest.Client{}).Run(ctx, getString(in, "profile"))
			if err != nil {
				return result(false, "", err), nil
			}
			return jsonOf(r), nil
		}})
	register(&Tool{Name: "renew_ip", Label: "Renouveler l'adresse IP", Kind: Action, Timeout: 2 * time.Minute,
		Description: "Libère puis redemande une adresse IP à la box (ipconfig /release puis /renew). Coupe la connexion quelques secondes.",
		native: func(ctx context.Context, in map[string]any) (string, error) {
			o1, _ := ps.RunNative(ctx, time.Minute, "ipconfig.exe", "/release")
			o2, err := ps.RunNative(ctx, time.Minute, "ipconfig.exe", "/renew")
			return result(err == nil, ps.Tail(o1, 2)+"\n"+ps.Tail(o2, 6), err), nil
		}})
	register(&Tool{Name: "set_dns", Label: "Changer les serveurs DNS", Kind: Action,
		Description: "Change les DNS d'une carte réseau : cloudflare (1.1.1.1), google (8.8.8.8) ou auto (ceux de la box). Réversible avec auto. Utile si le DNS du fournisseur est lent ou en panne.",
		Schema: obj(map[string]any{
			"mode":    map[string]any{"type": "string", "enum": []string{"cloudflare", "google", "auto"}},
			"adapter": str("Nom de la carte (défaut : carte connectée à Internet)"),
		}, "mode"),
		script: "set_dns.ps1",
		validate: func(in map[string]any) error {
			switch getString(in, "mode") {
			case "cloudflare", "google", "auto":
			default:
				return fmt.Errorf("mode : cloudflare, google ou auto")
			}
			if a := getString(in, "adapter"); a != "" && !reAdapter.MatchString(a) {
				return fmt.Errorf("nom de carte invalide")
			}
			return nil
		}})
	register(&Tool{Name: "restart_adapter", Label: "Redémarrer une carte réseau", Kind: Action, script: "restart_adapter.ps1", Timeout: time.Minute,
		Description: "Désactive puis réactive une carte réseau (Wi-Fi ou Ethernet), comme débrancher/rebrancher. Coupe la connexion une dizaine de secondes.",
		Schema:      obj(map[string]any{"name": str("Nom de la carte, ex. Wi-Fi ou Ethernet (voir get_network_info)")}, "name"),
		validate: func(in map[string]any) error {
			if !reAdapter.MatchString(getString(in, "name")) {
				return fmt.Errorf("nom de carte invalide")
			}
			return nil
		}})

	DiagnosticSet = append(DiagnosticSet, "get_wifi", "get_firewall_status")
}

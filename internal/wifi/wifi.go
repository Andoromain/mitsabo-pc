// Package wifi lit l'état Wi-Fi avec l'API WLAN native de Windows
// (wlanapi.dll) : indépendant de la langue, contrairement à « netsh ».
// Les structures sont décodées depuis des octets par des fonctions testées.
package wifi

import (
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
	"unicode/utf16"
)

// Connection : connexion Wi-Fi en cours sur une carte.
type Connection struct {
	Adapter   string  `json:"adapter"`
	State     string  `json:"state"`
	Profile   string  `json:"profile"`
	SSID      string  `json:"ssid"`
	BSSID     string  `json:"bssid"`
	SignalPct int     `json:"signal_pct"`
	RSSI      *int    `json:"rssi_dbm"`
	Channel   int     `json:"channel"`
	Band      string  `json:"band"`
	Standard  string  `json:"standard"`
	RxMbps    float64 `json:"rx_mbps"`
	TxMbps    float64 `json:"tx_mbps"`
	Auth      string  `json:"security"`
	Cipher    string  `json:"cipher"`
}

// Network : réseau visible (point d'accès).
type Network struct {
	SSID      string `json:"ssid"`
	BSSID     string `json:"bssid"`
	RSSI      int    `json:"rssi_dbm"`
	Quality   int    `json:"quality_pct"`
	Channel   int    `json:"channel"`
	Band      string `json:"band"`
	Standard  string `json:"standard"`
	FreqMHz   int    `json:"freq_mhz"`
	Connected bool   `json:"connected"`
}

// Report : résultat complet.
type Report struct {
	Available    bool           `json:"available"`
	Reason       string         `json:"reason,omitempty"`
	Connections  []Connection   `json:"connections"`
	Networks     []Network      `json:"networks"`
	ChannelUsage map[string]int `json:"channel_usage"` // "2,4 GHz ch 6" -> nombre de réseaux
	Advice       []string       `json:"advice"`
}

var states = map[uint32]string{0: "non prête", 1: "connectée", 2: "connexion ad hoc", 3: "déconnexion", 4: "déconnectée", 5: "association", 6: "découverte", 7: "authentification"}

var phyNames = map[uint32]string{
	1: "FHSS", 2: "DSSS", 3: "IR", 4: "802.11a", 5: "802.11b", 6: "802.11g",
	7: "Wi-Fi 4 (802.11n)", 8: "Wi-Fi 5 (802.11ac)", 9: "802.11ad", 10: "Wi-Fi 6/6E (802.11ax)", 11: "Wi-Fi 7 (802.11be)",
}

var authNames = map[uint32]string{
	1: "Ouvert (aucune sécurité)", 2: "WEP partagé (obsolète)", 3: "WPA-Entreprise", 4: "WPA-Personnel (obsolète)", 5: "WPA (aucun)",
	6: "WPA2-Entreprise", 7: "WPA2-Personnel", 8: "WPA3-Entreprise 192 bits", 9: "WPA3-Personnel (SAE)", 10: "OWE", 11: "WPA3-Entreprise",
}

var cipherNames = map[uint32]string{0: "aucun", 1: "WEP40", 2: "TKIP (obsolète)", 4: "AES-CCMP", 5: "WEP104", 8: "AES-GCMP", 9: "AES-GCMP-256", 0x101: "WEP"}

func name(m map[uint32]string, v uint32) string {
	if s, ok := m[v]; ok {
		return s
	}
	return fmt.Sprintf("type %d", v)
}

func wstr(b []byte) string {
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		c := binary.LittleEndian.Uint16(b[i:])
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u))
}

func mac(b []byte) string {
	return fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", b[0], b[1], b[2], b[3], b[4], b[5])
}

func ssid(b []byte) string {
	n := int(binary.LittleEndian.Uint32(b))
	if n > 32 {
		n = 32
	}
	return strings.ToValidUTF8(string(b[4:4+n]), "?")
}

// FreqToChannel convertit une fréquence centrale (MHz) en canal et bande.
func FreqToChannel(mhz int) (int, string) {
	switch {
	case mhz == 2484:
		return 14, "2,4 GHz"
	case mhz >= 2412 && mhz < 2484:
		return (mhz - 2407) / 5, "2,4 GHz"
	case mhz >= 5150 && mhz <= 5895:
		return (mhz - 5000) / 5, "5 GHz"
	case mhz >= 5925 && mhz <= 7125:
		return (mhz - 5950) / 5, "6 GHz"
	}
	return 0, ""
}

// Offsets de WLAN_CONNECTION_ATTRIBUTES (wlanapi.h, x64).
const (
	connAttrSize  = 604
	offConnState  = 0
	offProfile    = 8
	offAssoc      = 520
	offSecurity   = 520 + 68
	bssEntrySize  = 360
	ifaceInfoSize = 532
)

// ParseConnection décode WLAN_CONNECTION_ATTRIBUTES.
func ParseConnection(b []byte) (Connection, error) {
	if len(b) < connAttrSize {
		return Connection{}, fmt.Errorf("structure de connexion trop courte (%d octets)", len(b))
	}
	le := binary.LittleEndian
	a := b[offAssoc:]
	s := b[offSecurity:]
	c := Connection{
		State:     name(states, le.Uint32(b[offConnState:])),
		Profile:   wstr(b[offProfile : offProfile+512]),
		SSID:      ssid(a[0:36]),
		BSSID:     mac(a[40:46]),
		Standard:  name(phyNames, le.Uint32(a[48:])),
		SignalPct: int(le.Uint32(a[56:])),
		RxMbps:    float64(le.Uint32(a[60:])) / 1000,
		TxMbps:    float64(le.Uint32(a[64:])) / 1000,
		Auth:      name(authNames, le.Uint32(s[8:])),
		Cipher:    name(cipherNames, le.Uint32(s[12:])),
	}
	if c.SignalPct > 100 {
		c.SignalPct = 100
	}
	return c, nil
}

// ParseBSSList décode WLAN_BSS_LIST.
func ParseBSSList(b []byte) ([]Network, error) {
	if len(b) < 8 {
		return nil, fmt.Errorf("liste de réseaux vide")
	}
	le := binary.LittleEndian
	n := int(le.Uint32(b[4:]))
	if n < 0 || 8+n*bssEntrySize > len(b) {
		return nil, fmt.Errorf("liste de réseaux incohérente (%d entrées pour %d octets)", n, len(b))
	}
	var out []Network
	for i := 0; i < n; i++ {
		e := b[8+i*bssEntrySize:]
		freq := int(le.Uint32(e[92:])) / 1000
		ch, band := FreqToChannel(freq)
		out = append(out, Network{
			SSID:     ssid(e[0:36]),
			BSSID:    mac(e[40:46]),
			Standard: name(phyNames, le.Uint32(e[52:])),
			RSSI:     int(int32(le.Uint32(e[56:]))),
			Quality:  int(le.Uint32(e[60:])),
			FreqMHz:  freq,
			Channel:  ch,
			Band:     band,
		})
	}
	return out, nil
}

// ParseInterfaceList décode WLAN_INTERFACE_INFO_LIST : GUID (16 octets) et description.
func ParseInterfaceList(b []byte) ([][16]byte, []string, []uint32) {
	if len(b) < 8 {
		return nil, nil, nil
	}
	le := binary.LittleEndian
	n := int(le.Uint32(b[0:]))
	var guids [][16]byte
	var names []string
	var st []uint32
	for i := 0; i < n && 8+(i+1)*ifaceInfoSize <= len(b); i++ {
		e := b[8+i*ifaceInfoSize:]
		var g [16]byte
		copy(g[:], e[0:16])
		guids = append(guids, g)
		names = append(names, wstr(e[16:16+512]))
		st = append(st, le.Uint32(e[528:]))
	}
	return guids, names, st
}

// Analyze complète le rapport : réseau connecté, encombrement, conseils.
func Analyze(r *Report) {
	r.ChannelUsage = map[string]int{}
	// Un même SSID peut avoir plusieurs points d'accès : on compte les BSSID.
	for i := range r.Networks {
		n := &r.Networks[i]
		if n.Channel > 0 {
			r.ChannelUsage[fmt.Sprintf("%s · canal %d", n.Band, n.Channel)]++
		}
		for _, c := range r.Connections {
			if strings.EqualFold(c.BSSID, n.BSSID) {
				n.Connected = true
			}
		}
	}
	sort.Slice(r.Networks, func(i, j int) bool { return r.Networks[i].RSSI > r.Networks[j].RSSI })
	for i := range r.Connections {
		c := &r.Connections[i]
		for _, n := range r.Networks {
			if n.Connected && strings.EqualFold(n.BSSID, c.BSSID) {
				c.Channel, c.Band = n.Channel, n.Band
				if c.RSSI == nil {
					v := n.RSSI
					c.RSSI = &v
				}
			}
		}
		if c.State != "connectée" {
			continue
		}
		switch {
		case c.SignalPct < 40 || (c.RSSI != nil && *c.RSSI <= -75):
			r.Advice = append(r.Advice, fmt.Sprintf("Signal faible (%d %%) : rapprocher le PC de la box, éviter murs et meubles métalliques, ou ajouter un répéteur / un système Wi-Fi maillé.", c.SignalPct))
		case c.SignalPct < 60 || (c.RSSI != nil && *c.RSSI <= -67):
			r.Advice = append(r.Advice, fmt.Sprintf("Signal moyen (%d %%) : suffisant pour naviguer, limite pour la visio et les gros téléchargements.", c.SignalPct))
		}
		if c.Band == "2,4 GHz" {
			// Canaux qui se chevauchent : ±4 autour du canal utilisé.
			over := 0
			for _, n := range r.Networks {
				if n.Band == "2,4 GHz" && !n.Connected && abs(n.Channel-c.Channel) <= 4 {
					over++
				}
			}
			if over >= 4 {
				best := bestChannel24(r.Networks)
				r.Advice = append(r.Advice, fmt.Sprintf("Canal %d encombré (%d réseaux voisins sur des canaux qui se chevauchent) : régler la box sur le canal %d, ou passer en 5 GHz.", c.Channel, over, best))
			}
			for _, n := range r.Networks {
				if n.SSID == c.SSID && n.Band == "5 GHz" {
					r.Advice = append(r.Advice, "La box émet aussi en 5 GHz : s'y connecter donne souvent un débit bien supérieur (portée plus courte).")
					break
				}
			}
		}
		if c.RxMbps > 0 && c.RxMbps < 50 {
			r.Advice = append(r.Advice, fmt.Sprintf("Débit de liaison faible (%.0f Mbit/s) : signal, ancienne norme Wi-Fi ou pilote à mettre à jour.", c.RxMbps))
		}
		if strings.Contains(c.Auth, "Ouvert") || strings.Contains(c.Auth, "WEP") || strings.Contains(c.Cipher, "TKIP") {
			r.Advice = append(r.Advice, "Sécurité Wi-Fi insuffisante ("+c.Auth+", "+c.Cipher+") : passer la box en WPA2 ou WPA3 avec AES.")
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// bestChannel24 propose le canal 1, 6 ou 11 le moins exposé aux voisins.
func bestChannel24(nets []Network) int {
	best, bestScore := 1, 1<<30
	for _, ch := range []int{1, 6, 11} {
		score := 0
		for _, n := range nets {
			if n.Band == "2,4 GHz" && abs(n.Channel-ch) <= 4 {
				score += n.RSSI + 100 // un voisin fort compte plus
			}
		}
		if score < bestScore {
			best, bestScore = ch, score
		}
	}
	return best
}

// Package smart décode les données SMART des disques (ATA/SATA et NVMe) et
// leur attribue une note de santé dans l'esprit de CrystalDiskInfo :
// Bon, Prudence, Mauvais.
package smart

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// Attribute est un attribut SMART ATA décodé.
type Attribute struct {
	ID        string `json:"id"` // hexadécimal, ex. "05"
	Name      string `json:"name"`
	Current   int    `json:"current"`
	Worst     int    `json:"worst"`
	Threshold int    `json:"threshold"`
	Raw       uint64 `json:"raw"`
	Status    string `json:"status"` // ok, prudence, mauvais
}

// NVMeHealth est le journal de santé NVMe (log page 02h).
type NVMeHealth struct {
	CriticalWarning     int     `json:"critical_warning"`
	TemperatureC        int     `json:"temperature_c"`
	AvailableSpare      int     `json:"available_spare_pct"`
	SpareThreshold      int     `json:"spare_threshold_pct"`
	PercentageUsed      int     `json:"percentage_used"`
	DataReadGB          float64 `json:"data_read_gb"`
	DataWrittenGB       float64 `json:"data_written_gb"`
	PowerCycles         uint64  `json:"power_cycles"`
	PowerOnHours        uint64  `json:"power_on_hours"`
	UnsafeShutdowns     uint64  `json:"unsafe_shutdowns"`
	MediaErrors         uint64  `json:"media_errors"`
	ErrorLogEntries     uint64  `json:"error_log_entries"`
	WarningTempMinutes  uint32  `json:"warning_temp_minutes"`
	CriticalTempMinutes uint32  `json:"critical_temp_minutes"`
}

// Report : santé d'un disque.
type Report struct {
	Health        string      `json:"health"` // Bon, Prudence, Mauvais, Inconnu
	Reasons       []string    `json:"reasons"`
	TemperatureC  *int        `json:"temperature_c"`
	PowerOnHours  *uint64     `json:"power_on_hours"`
	PowerCycles   *uint64     `json:"power_cycles"`
	LifeRemaining *int        `json:"life_remaining_pct"`
	HostWritesGB  *float64    `json:"host_writes_gb"`
	HostReadsGB   *float64    `json:"host_reads_gb"`
	Attributes    []Attribute `json:"attributes,omitempty"`
	NVMe          *NVMeHealth `json:"nvme,omitempty"`
	Source        string      `json:"source"`
}

var ataNames = map[byte]string{
	0x01: "Taux d'erreurs de lecture", 0x02: "Performance de débit", 0x03: "Temps de montée en régime",
	0x04: "Démarrages / arrêts", 0x05: "Secteurs réalloués", 0x07: "Erreurs de positionnement",
	0x08: "Performance de positionnement", 0x09: "Heures de fonctionnement", 0x0A: "Échecs de rotation",
	0x0B: "Échecs de recalibrage", 0x0C: "Cycles d'allumage", 0x0D: "Erreurs de lecture douces",
	0xA9: "Vie restante", 0xAA: "Blocs de réserve disponibles", 0xAB: "Échecs de programmation",
	0xAC: "Échecs d'effacement", 0xAD: "Usure moyenne", 0xAE: "Coupures de courant inattendues",
	0xAF: "Échecs de programmation (pire)", 0xB1: "Nivellement d'usure", 0xB3: "Blocs de réserve utilisés",
	0xB4: "Blocs de réserve restants", 0xB5: "Échecs de programmation", 0xB6: "Échecs d'effacement",
	0xB7: "Erreurs SATA (rétrogradations)", 0xB8: "Erreurs de bout en bout", 0xBB: "Erreurs non corrigibles signalées",
	0xBC: "Commandes expirées", 0xBD: "Écritures en hauteur anormale", 0xBE: "Température (flux d'air)",
	0xBF: "Erreurs dues aux chocs", 0xC0: "Arrêts d'urgence (rétraction)", 0xC1: "Cycles de chargement des têtes",
	0xC2: "Température", 0xC3: "Erreurs ECC corrigées", 0xC4: "Événements de réallocation",
	0xC5: "Secteurs en attente de réallocation", 0xC6: "Secteurs non corrigibles", 0xC7: "Erreurs CRC (câble SATA)",
	0xC8: "Erreurs d'écriture", 0xCA: "Usure (pourcentage de vie consommée)", 0xD2: "Erreurs RAIN corrigées",
	0xE7: "Vie restante du SSD", 0xE8: "Réserve disponible", 0xE9: "Indicateur d'usure du support",
	0xEA: "Données écrites (vendeur)", 0xF1: "Total des LBA écrits", 0xF2: "Total des LBA lus",
	0xF9: "Écritures NAND (Go)",
}

// Attributs critiques : une valeur brute > 0 met le disque en « Prudence »
// (règle par défaut de CrystalDiskInfo).
var cautionRaw = map[byte]string{
	0x05: "secteurs réalloués",
	0xC5: "secteurs en attente de réallocation",
	0xC6: "secteurs non corrigibles",
}

// ParseATA décode les 512 octets « vendor specific » des attributs et des seuils
// (WMI MSStorageDriver_FailurePredictData / FailurePredictThresholds).
func ParseATA(data, thresholds []byte) Report {
	r := Report{Health: "Inconnu", Source: "ATA SMART", Reasons: []string{}}
	if len(data) < 362 {
		r.Reasons = append(r.Reasons, "données SMART incomplètes")
		return r
	}
	th := map[byte]int{}
	for i := 0; i < 30 && len(thresholds) >= 2+12*(i+1); i++ {
		o := 2 + 12*i
		if id := thresholds[o]; id != 0 {
			th[id] = int(thresholds[o+1])
		}
	}
	bad, caution := false, false
	for i := 0; i < 30; i++ {
		o := 2 + 12*i
		id := data[o]
		if id == 0 {
			continue
		}
		raw := uint64(0)
		for b := 0; b < 6; b++ {
			raw |= uint64(data[o+5+b]) << (8 * b)
		}
		a := Attribute{ID: fmt.Sprintf("%02X", id), Name: ataNames[id], Current: int(data[o+3]), Worst: int(data[o+4]), Threshold: th[id], Raw: raw, Status: "ok"}
		if a.Name == "" {
			a.Name = "Attribut constructeur"
		}
		if a.Threshold > 0 && a.Current > 0 && a.Current <= a.Threshold {
			a.Status = "mauvais"
			bad = true
			r.Reasons = append(r.Reasons, fmt.Sprintf("%s sous le seuil (%d ≤ %d)", a.Name, a.Current, a.Threshold))
		} else if what, ok := cautionRaw[id]; ok && raw&0xFFFFFFFF > 0 {
			a.Status = "prudence"
			caution = true
			r.Reasons = append(r.Reasons, fmt.Sprintf("%d %s", raw&0xFFFFFFFF, what))
		}
		switch id {
		case 0x09:
			v := raw & 0xFFFFFFFF
			r.PowerOnHours = &v
		case 0x0C:
			v := raw & 0xFFFFFFFF
			r.PowerCycles = &v
		case 0xC2, 0xBE:
			if r.TemperatureC == nil || id == 0xC2 {
				t := int(raw & 0xFF)
				if t > 0 && t < 120 {
					r.TemperatureC = &t
				}
			}
		case 0xE7, 0xA9, 0xE9:
			if r.LifeRemaining == nil && a.Current <= 100 {
				l := a.Current
				r.LifeRemaining = &l
			}
		case 0xF1:
			gb := float64(raw) * 512 / 1e9
			r.HostWritesGB = &gb
		case 0xF2:
			gb := float64(raw) * 512 / 1e9
			r.HostReadsGB = &gb
		}
		r.Attributes = append(r.Attributes, a)
	}
	sort.Slice(r.Attributes, func(i, j int) bool { return r.Attributes[i].ID < r.Attributes[j].ID })
	switch {
	case len(r.Attributes) == 0:
		r.Health = "Inconnu"
	case bad:
		r.Health = "Mauvais"
	case caution:
		r.Health = "Prudence"
	default:
		r.Health = "Bon"
	}
	return r
}

func le128lo(b []byte) uint64 { return binary.LittleEndian.Uint64(b[:8]) }

// ParseNVMe décode le journal de santé NVMe (512 octets).
func ParseNVMe(b []byte) Report {
	r := Report{Health: "Inconnu", Source: "NVMe", Reasons: []string{}}
	if len(b) < 200 {
		r.Reasons = append(r.Reasons, "journal NVMe incomplet")
		return r
	}
	h := &NVMeHealth{
		CriticalWarning:     int(b[0]),
		TemperatureC:        int(binary.LittleEndian.Uint16(b[1:3])) - 273,
		AvailableSpare:      int(b[3]),
		SpareThreshold:      int(b[4]),
		PercentageUsed:      int(b[5]),
		DataReadGB:          float64(le128lo(b[32:])) * 512000 / 1e9,
		DataWrittenGB:       float64(le128lo(b[48:])) * 512000 / 1e9,
		PowerCycles:         le128lo(b[112:]),
		PowerOnHours:        le128lo(b[128:]),
		UnsafeShutdowns:     le128lo(b[144:]),
		MediaErrors:         le128lo(b[160:]),
		ErrorLogEntries:     le128lo(b[176:]),
		WarningTempMinutes:  binary.LittleEndian.Uint32(b[192:196]),
		CriticalTempMinutes: binary.LittleEndian.Uint32(b[196:200]),
	}
	r.NVMe = h
	t := h.TemperatureC
	if t > 0 && t < 150 {
		r.TemperatureC = &t
	}
	r.PowerOnHours, r.PowerCycles = &h.PowerOnHours, &h.PowerCycles
	life := 100 - h.PercentageUsed
	if life < 0 {
		life = 0
	}
	r.LifeRemaining = &life
	r.HostWritesGB, r.HostReadsGB = &h.DataWrittenGB, &h.DataReadGB

	warn := map[int]string{0: "réserve sous le seuil", 1: "température hors limites", 2: "fiabilité dégradée", 3: "support en lecture seule", 4: "mémoire de secours défaillante"}
	bad, caution := false, false
	for bit := 0; bit < 5; bit++ {
		if h.CriticalWarning&(1<<bit) != 0 {
			bad = true
			r.Reasons = append(r.Reasons, "alerte critique : "+warn[bit])
		}
	}
	if h.SpareThreshold > 0 && h.AvailableSpare < h.SpareThreshold {
		bad = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("réserve disponible %d %% < seuil %d %%", h.AvailableSpare, h.SpareThreshold))
	}
	if life <= 10 {
		caution = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("vie restante %d %%", life))
	}
	if h.MediaErrors > 0 {
		caution = true
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d erreurs d'intégrité des données", h.MediaErrors))
	}
	switch {
	case bad:
		r.Health = "Mauvais"
	case caution:
		r.Health = "Prudence"
	default:
		r.Health = "Bon"
	}
	return r
}

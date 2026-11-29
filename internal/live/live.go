// Package live fournit des mesures instantanées peu coûteuses (CPU, RAM,
// disque système) pour les graphiques temps réel de l'interface graphique.
package live

import (
	"sync"
	"time"
)

// Sample est une mesure instantanée.
type Sample struct {
	Time        int64   `json:"t"` // millisecondes Unix
	CPU         float64 `json:"cpu"`
	RAMPct      float64 `json:"ram"`
	RAMUsedGB   float64 `json:"ram_used_gb"`
	RAMTotalGB  float64 `json:"ram_total_gb"`
	DiskFreeGB  float64 `json:"disk_free_gb"`
	DiskTotalGB float64 `json:"disk_total_gb"`
	UptimeH     float64 `json:"uptime_h"`
}

// Sampler calcule l'utilisation CPU entre deux appels successifs.
type Sampler struct {
	mu                  sync.Mutex
	lastIdle, lastTotal uint64
	initialized         bool
}

// Read renvoie une mesure. Le premier appel renvoie un CPU à 0.
func (s *Sampler) Read() Sample {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := Sample{Time: time.Now().UnixMilli()}
	if idle, total, ok := cpuTimes(); ok {
		if s.initialized && total > s.lastTotal {
			busy := float64((total-s.lastTotal)-(idle-s.lastIdle)) / float64(total-s.lastTotal) * 100
			if busy < 0 {
				busy = 0
			}
			out.CPU = round1(busy)
		}
		s.lastIdle, s.lastTotal, s.initialized = idle, total, true
	}
	if load, total, avail, ok := memory(); ok {
		out.RAMPct = float64(load)
		out.RAMTotalGB = round1(float64(total) / (1 << 30))
		out.RAMUsedGB = round1(float64(total-avail) / (1 << 30))
	}
	if free, total, ok := systemDisk(); ok {
		out.DiskFreeGB = round1(float64(free) / (1 << 30))
		out.DiskTotalGB = round1(float64(total) / (1 << 30))
	}
	out.UptimeH = round1(uptimeHours())
	return out
}

func round1(f float64) float64 { return float64(int64(f*10+0.5)) / 10 }

package live

import (
	"testing"
	"time"
)

func TestSampler(t *testing.T) {
	var s Sampler
	s.Read()
	time.Sleep(200 * time.Millisecond)
	x := s.Read()
	if x.RAMTotalGB <= 0 || x.RAMPct <= 0 || x.DiskTotalGB <= 0 || x.CPU < 0 || x.CPU > 100 {
		t.Fatalf("%+v", x)
	}
}

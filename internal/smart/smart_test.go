package smart

import (
	"encoding/binary"
	"testing"
)

func ataSample(attrs [][3]uint64, th map[byte]byte) ([]byte, []byte) {
	d := make([]byte, 512)
	t := make([]byte, 512)
	for i, a := range attrs {
		o := 2 + 12*i
		d[o] = byte(a[0])
		d[o+3] = byte(a[1])
		d[o+4] = byte(a[1])
		for b := 0; b < 6; b++ {
			d[o+5+b] = byte(a[2] >> (8 * b))
		}
		t[o] = byte(a[0])
		t[o+1] = th[byte(a[0])]
	}
	return d, t
}

func TestATAGood(t *testing.T) {
	d, th := ataSample([][3]uint64{{0x05, 100, 0}, {0x09, 98, 12345}, {0x0C, 99, 870}, {0xC2, 64, 0x0012001F}, {0xE7, 97, 0}}, map[byte]byte{0x05: 10})
	r := ParseATA(d, th)
	if r.Health != "Bon" || *r.PowerOnHours != 12345 || *r.PowerCycles != 870 || *r.TemperatureC != 31 || *r.LifeRemaining != 97 {
		t.Fatalf("%+v", r)
	}
	if r.Attributes[0].Name != "Secteurs réalloués" {
		t.Fatal(r.Attributes[0])
	}
}

func TestATACautionAndBad(t *testing.T) {
	d, th := ataSample([][3]uint64{{0x05, 100, 8}, {0xC5, 100, 2}}, nil)
	if r := ParseATA(d, th); r.Health != "Prudence" || len(r.Reasons) != 2 {
		t.Fatalf("%+v", r)
	}
	d, th = ataSample([][3]uint64{{0x05, 5, 3000}}, map[byte]byte{0x05: 10})
	if r := ParseATA(d, th); r.Health != "Mauvais" {
		t.Fatalf("%+v", r)
	}
}

func TestNVMe(t *testing.T) {
	b := make([]byte, 512)
	binary.LittleEndian.PutUint16(b[1:], 273+38)
	b[3], b[4], b[5] = 100, 10, 7
	binary.LittleEndian.PutUint64(b[48:], 40_000_000) // 20,48 To écrits
	binary.LittleEndian.PutUint64(b[112:], 1520)
	binary.LittleEndian.PutUint64(b[128:], 8760)
	r := ParseNVMe(b)
	if r.Health != "Bon" || *r.TemperatureC != 38 || *r.LifeRemaining != 93 || *r.PowerOnHours != 8760 || int(*r.HostWritesGB) != 20480 {
		t.Fatalf("%+v %+v", r, r.NVMe)
	}
	b[0] = 0x04
	if r := ParseNVMe(b); r.Health != "Mauvais" {
		t.Fatalf("%+v", r)
	}
	b[0] = 0
	b[5] = 95
	if r := ParseNVMe(b); r.Health != "Prudence" {
		t.Fatalf("%+v", r)
	}
}

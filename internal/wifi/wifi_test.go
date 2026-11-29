package wifi

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

func putSSID(b []byte, s string) {
	binary.LittleEndian.PutUint32(b, uint32(len(s)))
	copy(b[4:], s)
}

func connBytes(ssidName string, quality, rxKbps, phy, auth, cipher uint32, bssid []byte) []byte {
	b := make([]byte, connAttrSize)
	le := binary.LittleEndian
	le.PutUint32(b[0:], 1)
	for i, c := range utf16.Encode([]rune("Maison")) {
		le.PutUint16(b[offProfile+2*i:], c)
	}
	a := b[offAssoc:]
	putSSID(a[0:], ssidName)
	copy(a[40:46], bssid)
	le.PutUint32(a[48:], phy)
	le.PutUint32(a[56:], quality)
	le.PutUint32(a[60:], rxKbps)
	le.PutUint32(a[64:], rxKbps/2)
	s := b[offSecurity:]
	le.PutUint32(s[8:], auth)
	le.PutUint32(s[12:], cipher)
	return b
}

func bssBytes(entries []Network, bssids [][]byte) []byte {
	b := make([]byte, 8+len(entries)*bssEntrySize)
	le := binary.LittleEndian
	le.PutUint32(b[0:], uint32(len(b)))
	le.PutUint32(b[4:], uint32(len(entries)))
	for i, n := range entries {
		e := b[8+i*bssEntrySize:]
		putSSID(e[0:], n.SSID)
		copy(e[40:46], bssids[i])
		le.PutUint32(e[52:], 7)
		le.PutUint32(e[56:], uint32(int32(n.RSSI)))
		le.PutUint32(e[60:], uint32(n.Quality))
		le.PutUint32(e[92:], uint32(n.FreqMHz*1000))
	}
	return b
}

func TestParseAndAnalyze(t *testing.T) {
	me := []byte{0xAA, 0xBB, 0xCC, 0x00, 0x11, 0x22}
	c, err := ParseConnection(connBytes("Box-Ando", 35, 72000, 7, 7, 4, me))
	if err != nil {
		t.Fatal(err)
	}
	if c.SSID != "Box-Ando" || c.Profile != "Maison" || c.SignalPct != 35 || c.RxMbps != 72 || c.Standard != "Wi-Fi 4 (802.11n)" || c.Auth != "WPA2-Personnel" || c.Cipher != "AES-CCMP" || c.State != "connectée" || c.BSSID != "AA:BB:CC:00:11:22" {
		t.Fatalf("%+v", c)
	}
	nets := []Network{
		{SSID: "Box-Ando", RSSI: -78, Quality: 35, FreqMHz: 2437},
		{SSID: "Voisin1", RSSI: -60, FreqMHz: 2437}, {SSID: "Voisin2", RSSI: -65, FreqMHz: 2442},
		{SSID: "Voisin3", RSSI: -70, FreqMHz: 2432}, {SSID: "Voisin4", RSSI: -72, FreqMHz: 2452},
		{SSID: "Voisin5", RSSI: -85, FreqMHz: 2462}, {SSID: "Box-Ando", RSSI: -82, FreqMHz: 5180},
	}
	ids := [][]byte{me, {1, 0, 0, 0, 0, 1}, {1, 0, 0, 0, 0, 2}, {1, 0, 0, 0, 0, 3}, {1, 0, 0, 0, 0, 4}, {1, 0, 0, 0, 0, 5}, {1, 0, 0, 0, 0, 6}}
	parsed, err := ParseBSSList(bssBytes(nets, ids))
	if err != nil || len(parsed) != 7 {
		t.Fatalf("%v %d", err, len(parsed))
	}
	if parsed[0].Channel != 6 || parsed[0].Band != "2,4 GHz" || parsed[6].Channel != 36 || parsed[6].Band != "5 GHz" || parsed[1].RSSI != -60 {
		t.Fatalf("%+v", parsed)
	}
	r := Report{Available: true, Connections: []Connection{c}, Networks: parsed}
	Analyze(&r)
	all := strings.Join(r.Advice, "\n")
	for _, w := range []string{"Signal faible (35 %)", "Canal 6 encombré", "canal 1", "5 GHz"} {
		if !strings.Contains(all, w) {
			t.Errorf("conseil manquant %q :\n%s", w, all)
		}
	}
	if r.Connections[0].Channel != 6 || *r.Connections[0].RSSI != -78 || !r.Networks[len(r.Networks)-1].Connected && !anyConnected(r.Networks) {
		t.Fatalf("%+v", r.Connections[0])
	}
	if r.Networks[0].RSSI != -60 {
		t.Fatal("tri par signal attendu")
	}
}

func anyConnected(n []Network) bool {
	for _, x := range n {
		if x.Connected {
			return true
		}
	}
	return false
}

func TestFreq(t *testing.T) {
	for _, c := range []struct {
		f, ch int
		b     string
	}{{2412, 1, "2,4 GHz"}, {2484, 14, "2,4 GHz"}, {5500, 100, "5 GHz"}, {5955, 1, "6 GHz"}, {900, 0, ""}} {
		ch, b := FreqToChannel(c.f)
		if ch != c.ch || b != c.b {
			t.Fatalf("%d -> %d %s", c.f, ch, b)
		}
	}
}

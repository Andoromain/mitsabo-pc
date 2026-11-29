package crashdump

import (
	"encoding/binary"
	"strings"
	"testing"
	"unicode/utf16"
)

type drv struct {
	name string
	base uint64
	size uint32
}

// buildMinidump fabrique un minidump synthétique au format décrit dans le paquet.
func buildMinidump(code uint32, params [4]uint64, exc uint64, drivers []drv, stack []uint64, entrySize int) []byte {
	le := binary.LittleEndian
	b := make([]byte, 0x10000)
	copy(b[0:], "PAGEDU64")
	le.PutUint32(b[offMinor:], 19045)
	le.PutUint32(b[offProcessors:], 8)
	le.PutUint32(b[offBugCheck:], code)
	for i, p := range params {
		le.PutUint64(b[offParams+8*i:], p)
	}
	le.PutUint64(b[offExceptAddr:], exc)
	le.PutUint32(b[offDumpType:], 4)
	le.PutUint64(b[offSystemTime:], 133460000000000000) // 2023-12
	t := hdrSize
	listOff := 0x3000
	poolOff := 0x8000
	stackOff := 0xC000
	le.PutUint32(b[t+0x28:], uint32(stackOff))
	le.PutUint32(b[t+0x2C:], uint32(8*len(stack)))
	le.PutUint32(b[t+0x30:], uint32(listOff))
	le.PutUint32(b[t+0x34:], uint32(len(drivers)))
	le.PutUint32(b[t+0x38:], uint32(poolOff))
	pool := poolOff
	for i, d := range drivers {
		e := listOff + i*entrySize
		le.PutUint32(b[e:], uint32(pool))
		le.PutUint64(b[e+8+0x30:], d.base)
		le.PutUint32(b[e+8+0x40:], d.size)
		u := utf16.Encode([]rune(`\SystemRoot\System32\drivers\` + d.name))
		le.PutUint32(b[pool:], uint32(len(u)))
		for k, c := range u {
			le.PutUint16(b[pool+4+2*k:], c)
		}
		pool += 4 + 2*len(u) + 2
	}
	le.PutUint32(b[t+0x3C:], uint32(pool-poolOff))
	for i, v := range stack {
		le.PutUint64(b[stackOff+8*i:], v)
	}
	return b
}

var drivers = []drv{
	{"ntoskrnl.exe", 0xFFFFF80000000000, 0x1000000},
	{"hal.dll", 0xFFFFF80001000000, 0x100000},
	{"tcpip.sys", 0xFFFFF80010000000, 0x300000},
	{"rtwlane.sys", 0xFFFFF80020000000, 0x500000},
	{"nvlddmkm.sys", 0xFFFFF80030000000, 0x2000000},
}

func TestCulpritFromParam(t *testing.T) {
	for _, size := range []int{0xA0, 0xA8, 0xB0, 0xC8} {
		b := buildMinidump(0xD1, [4]uint64{0x10, 2, 0, 0xFFFFF80020001234}, 0, drivers,
			[]uint64{0xFFFFF80000001000, 0x42, 0xFFFFF80010000500, 0xFFFFF80020000100}, size)
		d, err := Parse(b)
		if err != nil {
			t.Fatal(err)
		}
		if d.Code != "0x000000D1" || d.Name != "DRIVER_IRQL_NOT_LESS_OR_EQUAL" || d.Culprit != "rtwlane.sys" || d.DriverCount != 5 {
			t.Fatalf("taille %#x : %+v", size, d)
		}
		if strings.Join(d.StackDrivers, ",") != "ntoskrnl.exe,tcpip.sys,rtwlane.sys" {
			t.Fatalf("pile : %v", d.StackDrivers)
		}
		if !strings.HasPrefix(d.Date, "2023-") || d.OSBuild != "19045" {
			t.Fatalf("%+v", d)
		}
	}
}

func TestCulpritFromStack(t *testing.T) {
	b := buildMinidump(0x9F, [4]uint64{3, 0xFFFFE0001234, 0, 0}, 0, drivers,
		[]uint64{0xFFFFF80000002000, 0xFFFFF80001000010, 0xFFFFF80030000999}, 0xA8)
	d, _ := Parse(b)
	if d.Culprit != "nvlddmkm.sys" || !strings.Contains(d.CulpritHow, "pile") {
		t.Fatalf("%+v", d)
	}
}

func TestOnlyKernel(t *testing.T) {
	b := buildMinidump(0x1A, [4]uint64{0x41790, 0, 0, 0}, 0, drivers, []uint64{0xFFFFF80000002000}, 0xA8)
	d, _ := Parse(b)
	if d.Culprit != "ntoskrnl.exe" || !strings.Contains(d.CulpritHow, "matérielle") || d.Suspect != "RAM" {
		t.Fatalf("%+v", d)
	}
}

func TestCorruptedListGivesNoCulprit(t *testing.T) {
	b := buildMinidump(0xD1, [4]uint64{0, 0, 0, 0xFFFFF80020001234}, 0, drivers, nil, 0xA8)
	binary.LittleEndian.PutUint32(b[hdrSize+0x34:], 999) // nombre de pilotes faux
	d, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if d.Culprit != "" || len(d.Notes) == 0 {
		t.Fatalf("aucun coupable attendu sur une liste incohérente : %+v", d)
	}
}

func TestRejectsOtherFiles(t *testing.T) {
	if _, err := Parse(make([]byte, 0x3000)); err == nil {
		t.Fatal("fichier vide accepté")
	}
	if _, err := Parse([]byte("MDMP")); err == nil {
		t.Fatal("fichier court accepté")
	}
}

func TestLiveDumpHeaderOnly(t *testing.T) {
	b := buildMinidump(0x161, [4]uint64{}, 0, drivers, nil, 0xA8)
	binary.LittleEndian.PutUint32(b[offDumpType:], 2)
	d, _ := Parse(b)
	if d.Name != "LIVE_SYSTEM_DUMP" || d.Type != "noyau" || d.Culprit != "" {
		t.Fatalf("%+v", d)
	}
}

func TestParseAnalyze(t *testing.T) {
	out := `*******************************************************************************
*                        Bugcheck Analysis                                    *
DRIVER_IRQL_NOT_LESS_OR_EQUAL (d1)
BUGCHECK_CODE:  d1
BUGCHECK_P1: 10
PROCESS_NAME:  System
STACK_TEXT:  
ffffa98a` + "`" + `1e4f6f48 fffff802` + "`" + `27a0bfa9     : 00000000` + "`" + `0000000a 00000000` + "`" + `00000010 : nt!KeBugCheckEx
ffffa98a` + "`" + `1e4f6f50 fffff802` + "`" + `27a07c5e     : 00000000` + "`" + `00000000 00000000` + "`" + `00000000 : rtwlane+0x1234

SYMBOL_NAME:  rtwlane+1234
MODULE_NAME: rtwlane
IMAGE_NAME:  rtwlane.sys
IMAGE_VERSION:  6001.15.137.0
FAILURE_BUCKET_ID:  AV_rtwlane!unknown_function
`
	d := ParseAnalyze(out)
	if d.Module != "rtwlane" || d.Image != "rtwlane.sys" || d.Version != "6001.15.137.0" || d.Bucket != "AV_rtwlane!unknown_function" || d.Code != "d1" || d.Process != "System" {
		t.Fatalf("%+v", d)
	}
	if len(d.Stack) != 2 || d.Stack[1] != "rtwlane+0x1234" {
		t.Fatalf("pile : %q", d.Stack)
	}
}

// Package crashdump lit les fichiers de vidage mémoire du noyau Windows
// (minidumps « PAGEDU64 ») pour retrouver le code d'arrêt, ses paramètres et
// le pilote probablement en cause, à la manière de BlueScreenView.
//
// Format : en-tête DUMP_HEADER64 (0x2000 octets), puis pour un minidump
// (DumpType 4) l'en-tête TRIAGE_DUMP64 dont les offsets sont comptés depuis
// le début du fichier. Toute structure incohérente est ignorée plutôt que
// d'afficher un résultat faux.
package crashdump

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf16"
)

// Driver : pilote chargé au moment du plantage.
type Driver struct {
	Name string `json:"name"`
	Base uint64 `json:"-"`
	Size uint32 `json:"-"`
}

// Dump : résultat de la lecture d'un vidage.
type Dump struct {
	File         string   `json:"file"`
	Date         string   `json:"date"`
	SizeKB       int64    `json:"size_kb"`
	Type         string   `json:"type"`
	Code         string   `json:"code"` // 0x000000D1
	Name         string   `json:"name"`
	Meaning      string   `json:"meaning"`
	Advice       string   `json:"advice"`
	Suspect      string   `json:"suspect"`
	Params       []string `json:"params"`
	Processors   int      `json:"processors"`
	OSBuild      string   `json:"os_build,omitempty"`
	Culprit      string   `json:"culprit,omitempty"`     // pilote probablement en cause
	CulpritHow   string   `json:"culprit_how,omitempty"` // adresse fautive / pile d'appels
	StackDrivers []string `json:"stack_drivers,omitempty"`
	DriverCount  int      `json:"driver_count"`
	Notes        []string `json:"notes,omitempty"`
}

const (
	hdrSize             = 0x2000
	offBugCheck         = 0x38
	offParams           = 0x40
	offProcessors       = 0x34
	offMinor            = 0x0C
	offExceptAddr       = 0xF00 + 0x10
	offDumpType         = 0xF98
	offSystemTime       = 0xFA8
	triageDriverListOff = 0x30
)

// IsCore indique si un module fait partie du noyau Windows (pas un pilote tiers).
func IsCore(name string) bool { return coreModules[strings.ToLower(name)] }

// Modules du noyau ignorés pour désigner un coupable.
var coreModules = map[string]bool{
	"ntoskrnl.exe": true, "ntkrnlmp.exe": true, "ntkrnlpa.exe": true, "ntkrpamp.exe": true,
	"hal.dll": true, "halmacpi.dll": true, "halacpi.dll": true, "kdcom.dll": true, "kdstub.dll": true,
	"pshed.dll": true, "werkernel.sys": true, "bootvid.dll": true, "clfs.sys": true, "ci.dll": true,
}

var dumpTypes = map[uint32]string{1: "complet", 2: "noyau", 4: "minidump", 5: "bitmap", 6: "noyau (bitmap)"}

// ParseFile lit un fichier de vidage.
func ParseFile(path string) (*Dump, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	// Un minidump fait quelques centaines de Ko ; on lit au plus 16 Mo
	// (suffisant pour l'en-tête des vidages complets).
	n := st.Size()
	if n > 16<<20 {
		n = 16 << 20
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(f, buf); err != nil {
		return nil, err
	}
	d, err := Parse(buf)
	if err != nil {
		return nil, err
	}
	d.File = path
	d.SizeKB = st.Size() / 1024
	if d.Date == "" {
		d.Date = st.ModTime().Format("2006-01-02T15:04:05")
	}
	return d, nil
}

// Parse décode un vidage en mémoire.
func Parse(b []byte) (*Dump, error) {
	if len(b) < hdrSize {
		return nil, errors.New("fichier trop court pour un vidage Windows")
	}
	if string(b[0:4]) != "PAGE" {
		return nil, errors.New("signature PAGE absente : pas un vidage noyau Windows")
	}
	if string(b[4:8]) != "DU64" {
		if string(b[4:8]) == "DUMP" {
			return nil, errors.New("vidage 32 bits non pris en charge")
		}
		return nil, errors.New("signature DU64 absente")
	}
	le := binary.LittleEndian
	code := le.Uint32(b[offBugCheck:])
	desc := Describe(code)
	d := &Dump{
		Code: fmt.Sprintf("0x%08X", code), Name: desc.Name, Meaning: desc.Meaning, Advice: desc.Advice, Suspect: desc.Suspect,
		Processors: int(le.Uint32(b[offProcessors:])),
	}
	params := make([]uint64, 4)
	for i := range params {
		params[i] = le.Uint64(b[offParams+8*i:])
		d.Params = append(d.Params, fmt.Sprintf("0x%016X", params[i]))
	}
	if minor := le.Uint32(b[offMinor:]); minor > 0 && minor < 100000 {
		d.OSBuild = fmt.Sprint(minor)
	}
	dt := le.Uint32(b[offDumpType:])
	d.Type = dumpTypes[dt]
	if d.Type == "" {
		d.Type = fmt.Sprintf("type %d", dt)
	}
	if ft := le.Uint64(b[offSystemTime:]); ft > 116444736000000000 {
		t := time.Unix(0, int64(ft-116444736000000000)*100)
		if t.Year() > 2000 && t.Year() < 2100 {
			d.Date = t.Local().Format("2006-01-02T15:04:05")
		}
	}
	if dt != 4 {
		d.Notes = append(d.Notes, "Vidage "+d.Type+" : seule l'en-tête est lue (pilote en cause : utiliser l'analyse approfondie).")
		return d, nil
	}

	drivers, err := triageDrivers(b)
	if err != nil {
		d.Notes = append(d.Notes, "Liste des pilotes illisible : "+err.Error())
		return d, nil
	}
	d.DriverCount = len(drivers)

	find := func(addr uint64) *Driver {
		for i := range drivers {
			if addr >= drivers[i].Base && addr < drivers[i].Base+uint64(drivers[i].Size) {
				return &drivers[i]
			}
		}
		return nil
	}
	// 1) Adresse fautive donnée par le code d'arrêt ou par l'exception.
	var candidates []struct {
		addr uint64
		how  string
	}
	if desc.AddrParam > 0 {
		candidates = append(candidates, struct {
			addr uint64
			how  string
		}{params[desc.AddrParam-1], fmt.Sprintf("adresse du paramètre %d", desc.AddrParam)})
	}
	candidates = append(candidates, struct {
		addr uint64
		how  string
	}{le.Uint64(b[offExceptAddr:]), "adresse de l'exception"})
	for _, c := range candidates {
		if drv := find(c.addr); drv != nil {
			if !coreModules[strings.ToLower(drv.Name)] {
				d.Culprit, d.CulpritHow = drv.Name, c.how
				break
			}
		}
	}
	// 2) Pilotes présents dans la pile d'appels (ordre d'apparition).
	stack := triageStack(b)
	seen := map[string]bool{}
	for i := 0; i+8 <= len(stack); i += 8 {
		if drv := find(le.Uint64(stack[i:])); drv != nil && !seen[drv.Name] {
			seen[drv.Name] = true
			d.StackDrivers = append(d.StackDrivers, drv.Name)
		}
	}
	if d.Culprit == "" {
		for _, n := range d.StackDrivers {
			if !coreModules[strings.ToLower(n)] {
				d.Culprit, d.CulpritHow = n, "premier pilote non Windows dans la pile d'appels"
				break
			}
		}
	}
	if d.Culprit == "" && len(d.StackDrivers) > 0 {
		d.Culprit, d.CulpritHow = d.StackDrivers[0], "seul le noyau apparaît dans la pile : cause souvent matérielle (RAM, disque) ou pilote non identifiable"
	}
	return d, nil
}

// triageDrivers lit la liste des pilotes d'un minidump. La taille d'une entrée
// varie selon la version de Windows : elle est déduite en vérifiant la
// cohérence de toutes les entrées.
func triageDrivers(b []byte) ([]Driver, error) {
	le := binary.LittleEndian
	t := hdrSize
	if len(b) < t+0x50 {
		return nil, errors.New("en-tête de minidump absente")
	}
	listOff := int(le.Uint32(b[t+triageDriverListOff:]))
	count := int(le.Uint32(b[t+triageDriverListOff+4:]))
	poolOff := int(le.Uint32(b[t+0x38:]))
	poolSize := int(le.Uint32(b[t+0x3C:]))
	if count <= 0 || count > 2000 || listOff <= t || listOff >= len(b) || poolOff <= 0 || poolOff+poolSize > len(b) {
		return nil, fmt.Errorf("offsets incohérents (liste %#x, %d pilotes)", listOff, count)
	}
	readName := func(off int) (string, bool) {
		if off < poolOff || off+4 > poolOff+poolSize {
			return "", false
		}
		n := int(le.Uint32(b[off:]))
		if n <= 0 || n > 260 || off+4+2*n > len(b) {
			return "", false
		}
		u := make([]uint16, n)
		for i := range u {
			u[i] = le.Uint16(b[off+4+2*i:])
		}
		s := string(utf16.Decode(u))
		s = strings.TrimRight(s, "\x00")
		if s == "" {
			return "", false
		}
		if i := strings.LastIndexAny(s, `\/`); i >= 0 {
			s = s[i+1:]
		}
		return s, true
	}
	for size := 0x80; size <= 0x140; size += 8 {
		if listOff+size*count > len(b) {
			break
		}
		var out []Driver
		ok := true
		for i := 0; i < count && ok; i++ {
			e := listOff + i*size
			name, valid := readName(int(le.Uint32(b[e:])))
			base := le.Uint64(b[e+8+0x30:])
			sz := le.Uint32(b[e+8+0x40:])
			if !valid || base < 0xFFFF800000000000 || sz == 0 || sz > 512<<20 {
				ok = false
				break
			}
			out = append(out, Driver{Name: name, Base: base, Size: sz})
		}
		if ok && len(out) == count {
			sort.Slice(out, func(i, j int) bool { return out[i].Base < out[j].Base })
			for i := 1; i < len(out); i++ {
				if out[i].Base < out[i-1].Base+uint64(out[i-1].Size) {
					ok = false // chevauchement : mauvaise taille d'entrée
					break
				}
			}
			if ok {
				return out, nil
			}
		}
	}
	return nil, errors.New("structure des entrées non reconnue")
}

// triageStack renvoie la zone de pile d'appels sauvegardée dans le minidump.
func triageStack(b []byte) []byte {
	le := binary.LittleEndian
	t := hdrSize
	off := int(le.Uint32(b[t+0x28:]))
	size := int(le.Uint32(b[t+0x2C:]))
	if off <= t || size <= 0 || size > 1<<20 || off+size > len(b) {
		return nil
	}
	return b[off : off+size]
}

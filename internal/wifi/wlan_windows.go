//go:build windows

package wifi

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	wlanapi               = syscall.NewLazyDLL("wlanapi.dll")
	procOpenHandle        = wlanapi.NewProc("WlanOpenHandle")
	procCloseHandle       = wlanapi.NewProc("WlanCloseHandle")
	procEnumInterfaces    = wlanapi.NewProc("WlanEnumInterfaces")
	procQueryInterface    = wlanapi.NewProc("WlanQueryInterface")
	procScan              = wlanapi.NewProc("WlanScan")
	procGetNetworkBssList = wlanapi.NewProc("WlanGetNetworkBssList")
	procFreeMemory        = wlanapi.NewProc("WlanFreeMemory")
)

const (
	opCurrentConnection = 7
	opRSSI              = 0x10000102
	bssTypeAny          = 3
)

// copyAndFree copie n octets depuis une mémoire allouée par l'API puis la libère.
func copyAndFree(p *byte, n int) []byte {
	if p == nil || n <= 0 {
		return nil
	}
	out := make([]byte, n)
	copy(out, unsafe.Slice(p, n))
	procFreeMemory.Call(uintptr(unsafe.Pointer(p)))
	return out
}

// Read interroge toutes les cartes Wi-Fi. scan : relancer une recherche des réseaux (≈ 4 s).
func Read(scan bool) Report {
	r := Report{Connections: []Connection{}, Networks: []Network{}}
	if err := wlanapi.Load(); err != nil {
		r.Reason = "Service Wi-Fi absent sur ce PC (pas de carte Wi-Fi ou Windows Server)."
		return r
	}
	var ver uint32
	var h syscall.Handle
	if ret, _, _ := procOpenHandle.Call(2, 0, uintptr(unsafe.Pointer(&ver)), uintptr(unsafe.Pointer(&h))); ret != 0 {
		r.Reason = fmt.Sprintf("Service WLAN indisponible (erreur %d) : pas de carte Wi-Fi ou service « Configuration automatique WLAN » arrêté.", ret)
		return r
	}
	defer procCloseHandle.Call(uintptr(h), 0)

	var list *byte
	if ret, _, _ := procEnumInterfaces.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&list))); ret != 0 || list == nil {
		r.Reason = fmt.Sprintf("Aucune carte Wi-Fi (erreur %d).", ret)
		return r
	}
	n := int(binary.LittleEndian.Uint32(unsafe.Slice(list, 4)))
	raw := copyAndFree(list, 8+n*ifaceInfoSize)
	guids, names, st := ParseInterfaceList(raw)
	if len(guids) == 0 {
		r.Reason = "Aucune carte Wi-Fi détectée."
		return r
	}
	r.Available = true
	if scan {
		for i := range guids {
			procScan.Call(uintptr(h), uintptr(unsafe.Pointer(&guids[i][0])), 0, 0, 0)
		}
		time.Sleep(4 * time.Second)
	}
	for i := range guids {
		g := &guids[i][0]
		c := Connection{Adapter: names[i], State: name(states, st[i])}
		var size uint32
		var data *byte
		if ret, _, _ := procQueryInterface.Call(uintptr(h), uintptr(unsafe.Pointer(g)), opCurrentConnection, 0,
			uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&data)), 0); ret == 0 && data != nil {
			if conn, err := ParseConnection(copyAndFree(data, int(size))); err == nil {
				conn.Adapter = names[i]
				c = conn
			}
		}
		size, data = 0, nil
		if ret, _, _ := procQueryInterface.Call(uintptr(h), uintptr(unsafe.Pointer(g)), opRSSI, 0,
			uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&data)), 0); ret == 0 && data != nil && size >= 4 {
			b := copyAndFree(data, int(size))
			v := int(int32(binary.LittleEndian.Uint32(b)))
			if v < 0 && v > -120 {
				c.RSSI = &v
			}
		}
		r.Connections = append(r.Connections, c)

		var bss *byte
		if ret, _, _ := procGetNetworkBssList.Call(uintptr(h), uintptr(unsafe.Pointer(g)), 0, bssTypeAny, 0, 0,
			uintptr(unsafe.Pointer(&bss))); ret == 0 && bss != nil {
			total := int(binary.LittleEndian.Uint32(unsafe.Slice(bss, 4)))
			if nets, err := ParseBSSList(copyAndFree(bss, total)); err == nil {
				r.Networks = append(r.Networks, nets...)
			}
		}
	}
	Analyze(&r)
	return r
}

//go:build windows

package smart

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"unsafe"
)

const (
	ioctlStorageQueryProperty     = 0x2D1400
	storageDeviceProtocolSpecific = 50 // StorageDeviceProtocolSpecificProperty
	protocolTypeNvme              = 3
	nvmeDataTypeLogPage           = 2
	nvmeLogPageHealthInfo         = 2
	protocolSpecificDataSize      = 40
	nvmeLogSize                   = 512
)

var procDeviceIoControl = syscall.NewLazyDLL("kernel32.dll").NewProc("DeviceIoControl")

// ReadNVMe lit le journal de santé NVMe du disque physique n (\\.\PhysicalDriveN).
// Nécessite les droits administrateur.
func ReadNVMe(n int) ([]byte, error) {
	path, _ := syscall.UTF16PtrFromString(fmt.Sprintf(`\\.\PhysicalDrive%d`, n))
	h, err := syscall.CreateFile(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return nil, fmt.Errorf("ouverture du disque %d : %w", n, err)
	}
	defer syscall.CloseHandle(h)

	buf := make([]byte, 8+protocolSpecificDataSize+nvmeLogSize)
	le := binary.LittleEndian
	le.PutUint32(buf[0:], storageDeviceProtocolSpecific) // PropertyId
	le.PutUint32(buf[4:], 0)                             // PropertyStandardQuery
	p := buf[8:]
	le.PutUint32(p[0:], protocolTypeNvme)
	le.PutUint32(p[4:], nvmeDataTypeLogPage)
	le.PutUint32(p[8:], nvmeLogPageHealthInfo)
	le.PutUint32(p[12:], 0)
	le.PutUint32(p[16:], protocolSpecificDataSize) // ProtocolDataOffset
	le.PutUint32(p[20:], nvmeLogSize)              // ProtocolDataLength

	var returned uint32
	r, _, e := procDeviceIoControl.Call(uintptr(h), ioctlStorageQueryProperty,
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)),
		uintptr(unsafe.Pointer(&returned)), 0)
	if r == 0 {
		return nil, fmt.Errorf("requête NVMe refusée : %v", e)
	}
	// Sortie : STORAGE_PROTOCOL_DATA_DESCRIPTOR (Version, Size, ProtocolSpecificData).
	off := 8 + int(le.Uint32(buf[8+16:]))
	length := int(le.Uint32(buf[8+20:]))
	if length == 0 || off+length > len(buf) {
		return nil, fmt.Errorf("réponse NVMe vide")
	}
	return buf[off : off+length], nil
}

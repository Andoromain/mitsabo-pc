//go:build !windows

package smart

import "errors"

// ReadNVMe n'est disponible que sous Windows.
func ReadNVMe(n int) ([]byte, error) { return nil, errors.New("disponible sous Windows uniquement") }

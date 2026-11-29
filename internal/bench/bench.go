// Package bench mesure la vitesse d'un disque (façon CrystalDiskMark, en plus
// simple) : lecture/écriture séquentielles en blocs de 1 Mo et aléatoires en
// blocs de 4 Ko, file d'attente 1, sans le cache de Windows.
package bench

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"
	"unsafe"
)

const align = 4096

// Result : résultats en Mo/s (et IOPS pour l'aléatoire).
type Result struct {
	Path          string  `json:"path"`
	SizeMB        int     `json:"size_mb"`
	SeqReadMBs    float64 `json:"seq_read_mbs"`
	SeqWriteMBs   float64 `json:"seq_write_mbs"`
	RandReadMBs   float64 `json:"rand4k_read_mbs"`
	RandWriteMBs  float64 `json:"rand4k_write_mbs"`
	RandReadIOPS  float64 `json:"rand4k_read_iops"`
	RandWriteIOPS float64 `json:"rand4k_write_iops"`
	Unbuffered    bool    `json:"unbuffered"`
	DurationS     float64 `json:"duration_s"`
}

// alignedBuf renvoie un tampon aligné sur 4 Ko (exigé par FILE_FLAG_NO_BUFFERING).
func alignedBuf(n int) []byte {
	b := make([]byte, n+align)
	off := int(uintptr(unsafe.Pointer(&b[0])) & (align - 1))
	if off != 0 {
		off = align - off
	}
	return b[off : off+n]
}

// Run lance le test dans dir avec un fichier de sizeMB Mo, supprimé à la fin.
func Run(ctx context.Context, dir string, sizeMB int) (*Result, error) {
	if sizeMB < 64 {
		sizeMB = 64
	}
	if free, ok := freeBytes(dir); ok && free < uint64(sizeMB)*3<<20 {
		return nil, fmt.Errorf("espace libre insuffisant pour un test de %d Mo", sizeMB)
	}
	path := filepath.Join(dir, fmt.Sprintf("mitsabo-bench-%d.tmp", time.Now().UnixNano()))
	defer os.Remove(path)
	start := time.Now()
	res := &Result{Path: path, SizeMB: sizeMB}

	block := alignedBuf(1 << 20)
	rand.Read(block)
	total := int64(sizeMB) << 20

	// Écriture séquentielle.
	f, unbuf, err := openDirect(path, true)
	if err != nil {
		return nil, err
	}
	res.Unbuffered = unbuf
	t := time.Now()
	for off := int64(0); off < total; off += int64(len(block)) {
		if ctx.Err() != nil {
			f.Close()
			return nil, ctx.Err()
		}
		if _, err := f.WriteAt(block, off); err != nil {
			f.Close()
			return nil, fmt.Errorf("écriture : %w", err)
		}
	}
	_ = f.Sync()
	res.SeqWriteMBs = round(float64(sizeMB) / time.Since(t).Seconds())
	f.Close()

	// Lecture séquentielle.
	f, _, err = openDirect(path, false)
	if err != nil {
		return nil, err
	}
	t = time.Now()
	for off := int64(0); off < total; off += int64(len(block)) {
		if ctx.Err() != nil {
			f.Close()
			return nil, ctx.Err()
		}
		if _, err := f.ReadAt(block, off); err != nil {
			f.Close()
			return nil, fmt.Errorf("lecture : %w", err)
		}
	}
	res.SeqReadMBs = round(float64(sizeMB) / time.Since(t).Seconds())

	// Aléatoire 4 Ko (lecture puis écriture), 4 secondes chacun.
	small := alignedBuf(align)
	n := total / align
	ops, el := randomIO(ctx, f, small, n, false)
	res.RandReadIOPS, res.RandReadMBs = round(ops/el), round(ops*align/el/1e6)
	f.Close()

	f, _, err = openDirect(path, true)
	if err != nil {
		return nil, err
	}
	ops, el = randomIO(ctx, f, small, n, true)
	res.RandWriteIOPS, res.RandWriteMBs = round(ops/el), round(ops*align/el/1e6)
	f.Close()

	res.DurationS = round(time.Since(start).Seconds())
	if ctx.Err() != nil {
		return nil, errors.New("test interrompu")
	}
	return res, nil
}

func randomIO(ctx context.Context, f *os.File, buf []byte, blocks int64, write bool) (float64, float64) {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	deadline := time.Now().Add(4 * time.Second)
	t := time.Now()
	var ops float64
	for time.Now().Before(deadline) && ctx.Err() == nil {
		off := r.Int63n(blocks) * align
		var err error
		if write {
			_, err = f.WriteAt(buf, off)
		} else {
			_, err = f.ReadAt(buf, off)
		}
		if err != nil {
			break
		}
		ops++
	}
	return ops, time.Since(t).Seconds()
}

func round(f float64) float64 { return float64(int64(f*10+0.5)) / 10 }

// Package foldersize trouve les dossiers qui occupent le plus de place.
package foldersize

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Folder : taille cumulée d'un dossier.
type Folder struct {
	Path   string  `json:"path"`
	SizeGB float64 `json:"size_gb"`
	Bytes  int64   `json:"bytes"`
	Files  int     `json:"files"`
	Depth  int     `json:"depth"`
}

// Result : dossiers de premier niveau et plus gros dossiers jusqu'à 3 niveaux.
type Result struct {
	Root     string   `json:"root"`
	TotalGB  float64  `json:"total_gb"`
	Files    int      `json:"files"`
	TopLevel []Folder `json:"top_level"`
	Largest  []Folder `json:"largest"`
	Partial  bool     `json:"partial"` // temps maximal atteint
	Seconds  float64  `json:"duration_s"`
	Skipped  int      `json:"skipped"` // dossiers inaccessibles
}

// Scan parcourt root pendant au plus maxDur.
func Scan(ctx context.Context, root string, maxDur time.Duration) (*Result, error) {
	root = filepath.Clean(root)
	if _, err := os.Stat(root); err != nil {
		return nil, err
	}
	start := time.Now()
	type acc struct {
		size  int64
		files int
	}
	dirs := map[string]*acc{}
	res := &Result{Root: root}
	var total int64
	sep := string(filepath.Separator)
	rootPrefix := strings.TrimSuffix(root, sep) + sep

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			res.Skipped++
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if ctx.Err() != nil || time.Since(start) > maxDur {
			res.Partial = true
			return fs.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		sz := info.Size()
		total += sz
		res.Files++
		rel := strings.TrimPrefix(filepath.Dir(p), rootPrefix)
		if filepath.Dir(p) == root {
			return nil
		}
		parts := strings.Split(rel, sep)
		for i := 1; i <= len(parts) && i <= 3; i++ {
			k := strings.Join(parts[:i], sep)
			a := dirs[k]
			if a == nil {
				a = &acc{}
				dirs[k] = a
			}
			a.size += sz
			a.files++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for k, a := range dirs {
		f := Folder{Path: filepath.Join(root, k), SizeGB: gb(a.size), Bytes: a.size, Files: a.files, Depth: strings.Count(k, sep) + 1}
		if f.Depth == 1 {
			res.TopLevel = append(res.TopLevel, f)
		}
		if f.Depth >= 2 {
			res.Largest = append(res.Largest, f)
		}
	}
	sort.Slice(res.TopLevel, func(i, j int) bool { return res.TopLevel[i].Bytes > res.TopLevel[j].Bytes })
	sort.Slice(res.Largest, func(i, j int) bool { return res.Largest[i].Bytes > res.Largest[j].Bytes })
	if len(res.TopLevel) > 20 {
		res.TopLevel = res.TopLevel[:20]
	}
	if len(res.Largest) > 25 {
		res.Largest = res.Largest[:25]
	}
	res.TotalGB = gb(total)
	res.Seconds = float64(int(time.Since(start).Seconds()*10)) / 10
	return res, nil
}

func gb(b int64) float64 { return float64(int64(float64(b)/1e9*100+0.5)) / 100 }

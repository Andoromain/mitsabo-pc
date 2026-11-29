package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// OMap est un objet JSON qui garde l'ordre des clés (pour l'affichage).
type OMap struct {
	Keys []string
	Vals map[string]any
}

// ParseOrdered décode du JSON en conservant l'ordre des clés.
// Objets -> *OMap, tableaux -> []any, nombres -> json.Number.
func ParseOrdered(data string) (any, error) {
	dec := json.NewDecoder(bytes.NewReader([]byte(data)))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func parseValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			m := &OMap{Vals: map[string]any{}}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				k, ok := kt.(string)
				if !ok {
					return nil, fmt.Errorf("clé invalide")
				}
				v, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				if _, dup := m.Vals[k]; !dup {
					m.Keys = append(m.Keys, k)
				}
				m.Vals[k] = v
			}
			if _, err := dec.Token(); err != nil && err != io.EOF {
				return nil, err
			}
			return m, nil
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			if _, err := dec.Token(); err != nil && err != io.EOF {
				return nil, err
			}
			return arr, nil
		}
	}
	return tok, nil
}

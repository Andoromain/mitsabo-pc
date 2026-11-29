//go:build !windows

package wifi

// Read n'est disponible que sous Windows.
func Read(scan bool) Report {
	return Report{Reason: "Disponible sous Windows uniquement.", Connections: []Connection{}, Networks: []Network{}}
}

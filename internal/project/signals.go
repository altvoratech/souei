package project

import "slices"

// Versions up to 0.1.0 saved the signals in Portuguese.
var formerSignals = map[string]string{
	"parse parcial":         "partial parse",
	"entrada":               "entry point",
	"manifesto inválido":    "invalid manifest",
	"configuração inválida": "invalid config",
	"acima de 4 MiB":        "over 4 MiB",
	"destino fora do mapa":  "target outside the map",
}

// RenameSignals gives signals saved by a former version their current names. It
// reports whether there were any; if so, the result is a new slice.
func RenameSignals(signals []string) ([]string, bool) {
	renamed := false
	for i, s := range signals {
		if current := formerSignals[s]; current != "" {
			if !renamed {
				signals, renamed = slices.Clone(signals), true
			}
			signals[i] = current
		}
	}
	if renamed {
		slices.Sort(signals)
	}
	return signals, renamed
}

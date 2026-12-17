package server

import (
	"os"
	"strings"
)

// AdoptOldSettings lets settings written before the rename keep working.
// Montessori was called FamilyTV, so an .env or service file may still say
// FAMILYTV_PORT and so on. Each old setting is copied to its new
// MONTESSORI_ name unless the new name is already set.
func AdoptOldSettings() {
	for _, kv := range os.Environ() {
		name, value, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(name, "FAMILYTV_") {
			continue
		}
		newName := "MONTESSORI_" + strings.TrimPrefix(name, "FAMILYTV_")
		if _, set := os.LookupEnv(newName); !set {
			_ = os.Setenv(newName, value)
		}
	}
}

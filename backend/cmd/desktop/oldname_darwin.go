package main

import (
	"os"
	"path/filepath"
)

// removeOldEntries takes away the launch agent and Applications shortcut that
// a FamilyTV copy added before the rename to Montessori.
func removeOldEntries() {
	_ = os.Remove(filepath.Join(filepath.Dir(agentPath()), "com.familytv.computer.plist"))
	_ = os.RemoveAll(filepath.Join(filepath.Dir(shortcutPath()), "FamilyTV.app"))
}

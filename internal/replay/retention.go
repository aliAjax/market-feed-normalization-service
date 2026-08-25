package replay

import (
	"os"
	"time"
)

func RemoveExpired(dir string, olderThan time.Duration) error {
	entries, e := os.ReadDir(dir)
	if e != nil {
		return e
	}
	cut := time.Now().Add(-olderThan)
	for _, v := range entries {
		if v.IsDir() {
			continue
		}
		info, e := v.Info()
		if e == nil && info.ModTime().Before(cut) {
			_ = os.Remove(dir + "/" + v.Name())
		}
	}
	return nil
}

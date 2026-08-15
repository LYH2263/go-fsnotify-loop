
package watch

import (
	"path/filepath"
	"strings"
)

func ShouldNotify(watchDir, eventPath, logPath string) bool {
	eventPath = filepath.Clean(eventPath)
	logPath = filepath.Clean(logPath)
	watchDir = filepath.Clean(watchDir)
	if eventPath == logPath {
		return false
	}
	sep := string(filepath.Separator)
	return eventPath == watchDir || strings.HasPrefix(eventPath, watchDir+sep)
}

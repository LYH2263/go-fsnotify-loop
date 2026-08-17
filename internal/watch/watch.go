
package watch

import (
	"path/filepath"
	"strings"
)

// ShouldNotify reports whether an fs event path should wake handlers.
// Writes to logPath — the watcher's own output file — are ignored so that
// logging inside the watched directory does not feed back as an event and
// create a self-triggering loop.
func ShouldNotify(watchDir, eventPath, logPath string) bool {
	eventPath = filepath.Clean(eventPath)
	watchDir = filepath.Clean(watchDir)

	// Ignore the watcher's own log writes.
	if logPath != "" && eventPath == filepath.Clean(logPath) {
		return false
	}

	return strings.HasPrefix(eventPath, watchDir)
}

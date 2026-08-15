
package watch

import "strings"

// ShouldNotify reports whether an fs event path should wake handlers.
func ShouldNotify(watchDir, eventPath, logPath string) bool {
	// BUG: does not ignore writes to logPath inside watchDir
	return strings.HasPrefix(eventPath, watchDir)
}

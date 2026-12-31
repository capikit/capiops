//go:build trial

package official

import "github.com/capikit/capiops/internal/update"

// This is only in a program built to try official modules before they are
// published: no release has this file. The two come from the linker, and
// `make try-modules` builds it.
var trialKey, trialAddress string

func init() { update.Key, update.Download = trialKey, trialAddress }

// Package dec128state defines reserved Jokruger states used by decimal adapters.
package dec128state

import "github.com/jokruger/dec128/state"

// Jokruger reserves these codes in its binary format. Its current scale errors
// have different codes and sentinels.
const (
	// LegacyPrecisionOutOfRange represents the historical precision range error.
	LegacyPrecisionOutOfRange state.State = 10
	// LegacyRescaleToLessPrecision represents the historical rescale error.
	LegacyRescaleToLessPrecision state.State = 11
)

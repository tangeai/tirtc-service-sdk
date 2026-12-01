//go:build tirtc_clib

package tirtcx

import "testing"

func TestAudioRedundancyThreshold(t *testing.T) {
	for input, want := range map[int]int{15: 15, 101: 100, -1: 0, int(^uint(0) >> 1): 100} {
		if got := SetAudioRedundancyLossThreshold(input); got != want {
			t.Errorf("SetAudioRedundancyLossThreshold(%d) = %d, want %d", input, got, want)
		}
	}
}

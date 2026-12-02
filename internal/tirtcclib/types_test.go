package tirtcclib

import "testing"

func TestOptionValuesMatchTiRTC263Header(t *testing.T) {
	tests := map[string]struct {
		got  Option
		want Option
	}{
		"connect cache":      {TiRtcOptConnectCache, 9},
		"app ID":             {TiRtcOptAppID, 10},
		"client ID":          {TiRtcOptClientID, 11},
		"TGTRP poll timeout": {TiRtcOptTGTRPPollTimeout, 12},
		"SDK task priority":  {TiRtcOptSDKTaskPriority, 13},
		"legacy cache alias": {TiRtcOptConnectCacheSize, TiRtcOptConnectCache},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("option value = %d, want %d", tt.got, tt.want)
			}
		})
	}
}

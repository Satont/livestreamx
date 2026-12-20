package ome_api

import "testing"

func TestParseVariant(t *testing.T) {
	tests := []struct {
		name        string
		streamName  string
		channelName string
		wantLabel   string
		wantPrimary bool
		wantOK      bool
	}{
		{
			name:        "primary stream",
			streamName:  "Satont",
			channelName: "Satont",
			wantLabel:   "Source",
			wantPrimary: true,
			wantOK:      true,
		},
		{
			name:        "720p variant",
			streamName:  "Satont_720p",
			channelName: "Satont",
			wantLabel:   "720p",
			wantPrimary: false,
			wantOK:      true,
		},
		{
			name:        "channel with underscore primary",
			streamName:  "mixdurka_2",
			channelName: "mixdurka_2",
			wantLabel:   "Source",
			wantPrimary: true,
			wantOK:      true,
		},
		{
			name:        "channel with underscore variant",
			streamName:  "mixdurka_2_720p60",
			channelName: "mixdurka_2",
			wantLabel:   "720p60",
			wantPrimary: false,
			wantOK:      true,
		},
		{
			name:        "other channel rejected",
			streamName:  "OtherUser_720p",
			channelName: "Satont",
			wantOK:      false,
		},
		{
			name:        "empty variant suffix rejected",
			streamName:  "Satont_",
			channelName: "Satont",
			wantOK:      false,
		},
		{
			name:        "invalid chars rejected",
			streamName:  "Satont_720p/evil",
			channelName: "Satont",
			wantOK:      false,
		},
		{
			name:        "too long variant rejected",
			streamName:  "Satont_12345678901234567",
			channelName: "Satont",
			wantOK:      false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotLabel, gotPrimary, gotOK := ParseVariant(tc.streamName, tc.channelName)
			if gotOK != tc.wantOK || gotLabel != tc.wantLabel || gotPrimary != tc.wantPrimary {
				t.Fatalf(
					"ParseVariant(%q, %q) = (%q, %v, %v), want (%q, %v, %v)",
					tc.streamName, tc.channelName,
					gotLabel, gotPrimary, gotOK,
					tc.wantLabel, tc.wantPrimary, tc.wantOK,
				)
			}
		})
	}
}

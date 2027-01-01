package model

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHourlyReportsAverageUserPlayCount(t *testing.T) {
	for _, tc := range []struct {
		name, input, want string
	}{
		{"fraction", `{"avg_user_play_count":1.25}`, `{"avg_user_play_count":1.25}`},
		{"zero", `{"avg_user_play_count":0}`, `{"avg_user_play_count":0}`},
		{"null", `{"avg_user_play_count":null}`, `{}`},
		{"omitted", `{}`, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var row HourlyReportsGetListStruct
			decoder := json.NewDecoder(strings.NewReader(tc.input))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&row); err != nil {
				t.Fatal(err)
			}
			got, err := json.Marshal(row)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

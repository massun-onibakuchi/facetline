package settings

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestRejectedBandChangeLeavesSettingsIntact(t *testing.T) {
	key, _ := Lookup("match_bands")
	for _, tc := range []struct {
		name, value string
	}{
		{"unsorted", `[{"after_s":10,"difference":200},{"after_s":0,"difference":100}]`},
		{"unknown field", `[{"after_s":0,"difference":1,"unexpected":1}]`},
		{"trailing delimiter", `[{"after_s":0,"difference":1}]]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Default()
			before := s.Value(key)
			if err := s.Set(key, json.RawMessage(tc.value)); err == nil {
				t.Fatal("invalid bands were accepted")
			}
			if after := s.Value(key); !bytes.Equal(before, after) {
				t.Errorf("rejected change mutated bands: got %s, want %s", after, before)
			}
		})
	}
}

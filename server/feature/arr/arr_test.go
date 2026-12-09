package arr

import (
	"testing"

	"github.com/sbondCo/Watcharr/config/cfgmodel"
)

// Requesters need selectAllSeasons to preselect seasons, so it must be in
// the public response.
func TestNewSonarrSettingsPublicResponse_SelectAllSeasons(t *testing.T) {
	for _, on := range []bool{true, false} {
		cfg := cfgmodel.SonarrSettings{
			ArrSettings:      cfgmodel.ArrSettings{Name: "sonarr", Host: "http://sonarr", Key: "secret"},
			SelectAllSeasons: on,
		}
		r := NewSonarrSettingsPublicResponse(&cfg)
		if r.SelectAllSeasons != on {
			t.Errorf("SelectAllSeasons = %v, want %v", r.SelectAllSeasons, on)
		}
	}
}

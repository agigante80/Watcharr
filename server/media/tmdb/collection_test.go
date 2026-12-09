package tmdb

import (
	"slices"
	"testing"
)

func TestCollectionDetailsAsMedia_SortsByReleaseDate(t *testing.T) {
	c := CollectionDetails{
		ID:   119,
		Name: "The Lord of the Rings Collection",
		Parts: []MovieSimilarResult{
			{ID: 3, ReleaseDate: "2003-12-01"},
			{ID: 9, ReleaseDate: ""}, // Not announced yet.
			{ID: 1, ReleaseDate: "2001-12-18"},
			{ID: 2, ReleaseDate: "2002-12-18"},
		},
	}
	m := c.AsMedia()
	if m.ID != 119 || m.Name != "The Lord of the Rings Collection" {
		t.Errorf("unexpected collection id/name: %d %q", m.ID, m.Name)
	}
	var ids []int
	for _, p := range m.Parts {
		ids = append(ids, p.IDs.TMDB)
	}
	want := []int{1, 2, 3, 9}
	if !slices.Equal(ids, want) {
		t.Errorf("parts order = %v, want %v", ids, want)
	}
}
